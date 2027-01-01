package argparse

import (
	"errors"
	"fmt"
	"strings"

	"github.com/containeroo/tinyflags/internal/core"
)

// Config supplies the callbacks and behavior needed by the argument parser.
type Config struct {
	ContinueOnError   bool                                                    // Continue parsing and join errors instead of stopping at the first error.
	LookupStaticFlag  func(string) *core.BaseFlag                             // Resolves a long static flag name.
	LookupShortFlag   func(string) *core.BaseFlag                             // Resolves a short static flag name.
	LookupDynamicFlag func(string, string) (core.DynamicValue, string, error) // Resolves a dynamic flag and its ID.
	HandleUnknownFlag func(string) error                                      // Handles an unknown flag when one is encountered.
	RecordOrigin      func(name, key string)                                  // Records the source key that set a flag.
	RecordDashDash    func(index int)                                         // Records the positional index where the literal tail starts.
}

// parser tracks the next token and the destination for parsed values.
type parser struct {
	config Config   // Callbacks for the owning flag set.
	args   []string // Original arguments.
	index  int      // Next unconsumed token.
}

// Parse applies flags and returns the positional arguments in input order.
func Parse(config Config, args []string) ([]string, error) {
	p := parser{config: config, args: args}
	var out []string
	var errs []error
	for p.index < len(args) {
		arg := args[p.index]
		p.index++
		var err error
		switch {
		case arg == "--":
			if config.RecordDashDash != nil {
				config.RecordDashDash(len(out))
			}
			return append(out, args[p.index:]...), errors.Join(errs...)
		case strings.HasPrefix(arg, "--"):
			err = p.parseLong(arg)
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			err = p.parseShort(arg[1:])
		default:
			out = append(out, arg)
		}
		if err == nil {
			continue
		}
		if !config.ContinueOnError {
			return out, err
		}
		errs = append(errs, err)
	}
	return out, errors.Join(errs...)
}

// unknown passes an unregistered option to the application when configured.
func (p *parser) unknown(name string) error {
	if p.config.HandleUnknownFlag != nil {
		return p.config.HandleUnknownFlag(name)
	}
	return fmt.Errorf("unknown flag %s", name)
}

// parseLong resolves the flag before consuming a separate value.
func (p *parser) parseLong(arg string) error {
	name, val, inline := SplitLong(arg)
	if _, _, _, dynamic := SplitDynamic(name); dynamic {
		return p.parseDynamic(name, val, inline, arg)
	}
	flag := p.config.LookupStaticFlag(name)
	if flag == nil {
		return p.unknown("--" + name)
	}
	return p.setStatic(flag, "--"+name, val, inline)
}

// parseDynamic records the instance key only after a successful assignment.
func (p *parser) parseDynamic(name, val string, inline bool, raw string) error {
	item, id, err := p.config.LookupDynamicFlag(name, raw)
	if err != nil {
		return err
	}
	if !inline {
		val, err = p.value(item, "--"+name)
		if err != nil {
			return err
		}
	}
	if err := trySetDynamic(item, id, val, name); err != nil {
		return err
	}
	recordOrigin(p, name, "--"+name)
	return nil
}

// parseShort processes a group until an option takes the remaining text as its value.
func (p *parser) parseShort(group string) error {
	for len(group) > 0 {
		short := group[:1]
		flag := p.config.LookupShortFlag(short)
		option, rest := SplitShort(group, flag)
		group = rest
		if flag == nil {
			if err := p.unknown("-" + short); err != nil {
				return err
			}
			continue
		}
		if err := p.setStatic(flag, "-"+short, option[1:], len(option) > 1); err != nil {
			return err
		}
	}
	return nil
}

// setStatic applies a counter, an inline value or a separate argument.
func (p *parser) setStatic(flag *core.BaseFlag, key, val string, inline bool) error {
	if counter, ok := flag.Value.(core.Incrementable); ok {
		if err := counter.Increment(); err != nil {
			return err
		}
		recordOrigin(p, flag.Name, key)
		return nil
	}
	if !inline {
		var err error
		val, err = p.value(flag.Value, key)
		if err != nil {
			return err
		}
	}
	if err := flag.Value.Set(val); err != nil {
		return fmt.Errorf("invalid value for flag %s: %w", key, err)
	}
	recordOrigin(p, flag.Name, key)
	return nil
}

// value supplies implicit true for ordinary booleans or consumes the next argument.
func (p *parser) value(target any, key string) (string, error) {
	if b, ok := target.(core.StrictBool); ok && !b.IsStrictBool() {
		return "true", nil
	}
	val, ok := ValueAt(p.args, p.index)
	if !ok {
		return "", fmt.Errorf("missing value for flag %s", key)
	}
	p.index++
	return val, nil
}

// trySetDynamic assigns val to one dynamic value and decorates validation errors.
func trySetDynamic(item core.DynamicValue, id, val, label string) error {
	if err := item.Set(id, val); err != nil {
		return fmt.Errorf("invalid value for flag --%s: %w", label, err)
	}
	return nil
}

// recordOrigin reports a successful flag assignment to the owning parser.
func recordOrigin(p *parser, name, key string) {
	if p.config.RecordOrigin != nil {
		p.config.RecordOrigin(name, key)
	}
}
