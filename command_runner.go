package tinyflags

import (
	"context"
	"fmt"
	"reflect"
)

// Runner represents a parsed command that can execute with cancellation support.
type Runner interface {
	Run(context.Context) error
}

// commandBuilder creates the selected runner after parsing.
type commandBuilder func() (Runner, error)

// BuildCommand registers a zero-argument builder that returns the runnable for this command.
func (c *Command) BuildCommand(builder any) *Command {
	c.setBuilder(wrapCommandBuilder(builder))
	return c
}

// Run registers one handler function plus deferred flag-backed arguments for this command.
func (c *Command) Run(handler any, bindings ...any) *Command {
	c.setBuilder(wrapCommandRunner(handler, bindings...))
	return c
}

// ParseRunner parses args and builds the runner for the selected command.
func (c *Command) ParseRunner(args []string) (Runner, error) {
	if err := c.Parse(args); err != nil {
		return nil, err
	}

	selected := c.SelectedCommand()
	if selected == nil {
		return nil, fmt.Errorf("tinyflags: no command selected")
	}
	if selected.builder == nil {
		return nil, fmt.Errorf("tinyflags: no command runner registered for command %q", selected.FullName())
	}

	runner, err := selected.builder()
	if err != nil {
		return nil, err
	}
	if runner == nil || isNilBuilderResult(reflect.ValueOf(runner)) {
		return nil, fmt.Errorf("tinyflags: command builder returned a nil Runner")
	}
	return runner, nil
}

// setBuilder stores the internal runner builder shared by all registration styles.
func (c *Command) setBuilder(builder commandBuilder) {
	c.builder = builder
}

var (
	runnerType  = reflect.TypeFor[Runner]()
	contextType = reflect.TypeFor[context.Context]()
	errorType   = reflect.TypeFor[error]()
)

// wrapCommandBuilder validates one builder function and adapts it to the internal runner shape.
func wrapCommandBuilder(builder any) commandBuilder {
	if builder == nil {
		panic("tinyflags: command builder cannot be nil")
	}

	value := reflect.ValueOf(builder)
	typ := value.Type()
	if typ.Kind() != reflect.Func {
		panic(fmt.Sprintf("tinyflags: command builder must be a function, got %T", builder))
	}
	if value.IsNil() {
		panic("tinyflags: command builder cannot be nil")
	}
	if typ.NumIn() != 0 {
		panic("tinyflags: command builder must not accept arguments")
	}
	if typ.NumOut() < 1 || typ.NumOut() > 2 {
		panic("tinyflags: command builder must return Runner or (Runner, error)")
	}
	if !typ.Out(0).Implements(runnerType) {
		panic(fmt.Sprintf("tinyflags: command builder must return a Runner, got %s", typ.Out(0)))
	}
	if typ.NumOut() == 2 && !typ.Out(1).Implements(errorType) {
		panic(fmt.Sprintf("tinyflags: command builder second return must be an error, got %s", typ.Out(1)))
	}

	return func() (Runner, error) {
		results := value.Call(nil)
		if len(results) == 2 && !results[1].IsZero() {
			return nil, results[1].Interface().(error)
		}
		if results[0].Kind() == reflect.Interface && results[0].IsNil() {
			return nil, fmt.Errorf("tinyflags: command builder returned a nil Runner")
		}

		runner, ok := results[0].Interface().(Runner)
		if !ok {
			return nil, fmt.Errorf("tinyflags: command builder returned %T, which does not implement Runner", results[0].Interface())
		}
		return runner, nil
	}
}

// wrapCommandRunner validates one handler plus bound arguments and adapts them to a runnable builder.
func wrapCommandRunner(handler any, bindings ...any) commandBuilder {
	value := reflect.ValueOf(handler)
	if !value.IsValid() || (value.Kind() == reflect.Func && value.IsNil()) {
		panic("tinyflags: command handler cannot be nil")
	}

	spec := parseRunHandler(value.Type())
	return func() (Runner, error) {
		args, err := resolveRunBindings(spec, bindings)
		if err != nil {
			return nil, err
		}
		return commandHandlerRunner{
			handler: value,
			args:    args,
			spec:    spec,
		}, nil
	}
}

// runHandlerSpec describes the callable shape accepted by Command.Run.
type runHandlerSpec struct {
	paramTypes    []reflect.Type // Concrete types required for bound handler arguments.
	paramCount    int            // Number of non-context parameters the handler accepts.
	injectContext bool           // Whether Run must pass a context as the first argument.
	returnsError  bool           // Whether the handler returns an error.
}

// parseRunHandler validates one registered command handler signature.
func parseRunHandler(handlerType reflect.Type) runHandlerSpec {
	if handlerType == nil || handlerType.Kind() != reflect.Func {
		panic("tinyflags: command handler must be a function")
	}

	spec := runHandlerSpec{}
	firstArg := 0
	if handlerType.NumIn() > 0 && handlerType.In(0).Implements(contextType) {
		spec.injectContext = true
		firstArg = 1
	}
	spec.paramCount = handlerType.NumIn() - firstArg
	for i := firstArg; i < handlerType.NumIn(); i++ {
		spec.paramTypes = append(spec.paramTypes, handlerType.In(i))
	}

	if handlerType.NumOut() > 1 {
		panic("tinyflags: command handler must return no values or one error")
	}
	if handlerType.NumOut() == 1 {
		if !handlerType.Out(0).Implements(errorType) {
			panic(fmt.Sprintf("tinyflags: command handler return type must be error, got %s", handlerType.Out(0)))
		}
		spec.returnsError = true
	}

	return spec
}

// commandHandlerRunner adapts one reflected handler to the Runner interface.
type commandHandlerRunner struct {
	handler reflect.Value   // Reflected command handler to invoke.
	args    []reflect.Value // Parsed and frozen handler arguments.
	spec    runHandlerSpec  // Signature behavior determined at registration time.
}

// Run executes one registered command handler with its parsed argument values.
func (r commandHandlerRunner) Run(ctx context.Context) error {
	callArgs := make([]reflect.Value, 0, len(r.args)+1)
	if r.spec.injectContext {
		value := reflect.ValueOf(ctx)
		if !value.IsValid() || !value.Type().AssignableTo(r.handler.Type().In(0)) {
			return fmt.Errorf("tinyflags: context %T cannot satisfy %s", ctx, r.handler.Type().In(0))
		}
		callArgs = append(callArgs, value)
	}
	callArgs = append(callArgs, r.args...)

	call := r.handler.Call
	if r.handler.Type().IsVariadic() {
		call = r.handler.CallSlice
	}
	results := call(callArgs)
	if !r.spec.returnsError || len(results) == 0 || results[0].IsZero() {
		return nil
	}
	return results[0].Interface().(error)
}

// resolveRunBindings freezes one handler invocation's bound arguments after parsing.
func resolveRunBindings(spec runHandlerSpec, bindings []any) ([]reflect.Value, error) {
	if len(bindings) != spec.paramCount {
		return nil, fmt.Errorf("tinyflags: command handler expects %d bound arguments, got %d", spec.paramCount, len(bindings))
	}

	args := make([]reflect.Value, 0, len(bindings))
	for i, binding := range bindings {
		value, err := resolveRunBinding(binding, spec.paramTypes[i])
		if err != nil {
			return nil, fmt.Errorf("tinyflags: binding %d: %w", i+1, err)
		}
		args = append(args, value)
	}
	return args, nil
}

// resolveRunBinding converts one registered binding into the concrete parameter value a handler needs.
func resolveRunBinding(binding any, paramType reflect.Type) (reflect.Value, error) {
	if binding == nil {
		return reflect.Value{}, fmt.Errorf("nil binding is not supported for %s", paramType)
	}

	value := reflect.ValueOf(binding)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Value{}, fmt.Errorf("nil pointer binding cannot satisfy %s", paramType)
		}
		value = value.Elem()
	}

	if value.Type().AssignableTo(paramType) {
		return freezeRunBindingValue(value), nil
	}
	if value.CanConvert(paramType) {
		return freezeRunBindingValue(value.Convert(paramType)), nil
	}

	return reflect.Value{}, fmt.Errorf("cannot use %s as %s", value.Type(), paramType)
}

// freezeRunBindingValue copies the binding and its top-level slice or map, leaving nested references shared.
func freezeRunBindingValue(value reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.Slice:
		if !value.IsNil() {
			clone := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
			reflect.Copy(clone, value)
			return clone
		}
	case reflect.Map:
		if !value.IsNil() {
			clone := reflect.MakeMapWithSize(value.Type(), value.Len())
			entries := value.MapRange()
			for entries.Next() {
				clone.SetMapIndex(entries.Key(), entries.Value())
			}
			return clone
		}
	}
	frozen := reflect.New(value.Type()).Elem()
	frozen.Set(value)
	return frozen
}

// isNilBuilderResult reports whether a reflect value contains a nil value for nilable kinds.
func isNilBuilderResult(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// RunFunc registers a handler without reflection. Its runner expires on the next parse of the command tree.
func (c *Command) RunFunc(fn func(context.Context) error) *Command {
	if fn == nil {
		panic("tinyflags: command handler cannot be nil")
	}
	root := c.root()
	c.setBuilder(func() (Runner, error) {
		generation := root.generation
		return runnerFunc(func(ctx context.Context) error {
			if generation != root.generation {
				return fmt.Errorf("tinyflags: RunFunc runner expired after another parse")
			}
			return fn(ctx)
		}), nil
	})
	return c
}

// runnerFunc adapts a context-aware function to Runner.
type runnerFunc func(context.Context) error

// Run passes the caller's context to the handler.
func (fn runnerFunc) Run(ctx context.Context) error { return fn(ctx) }

// Build registers a typed factory called after a successful parse.
func (c *Command) Build(fn func() (Runner, error)) *Command {
	if fn == nil {
		panic("tinyflags: command builder cannot be nil")
	}
	c.setBuilder(fn)
	return c
}
