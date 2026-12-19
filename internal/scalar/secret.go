package scalar

import (
	"errors"

	"github.com/containeroo/tinyflags/internal/builder"
	"github.com/containeroo/tinyflags/internal/core"
)

// SecretFlag provides scalar flag behavior with string-based secret hooks.
type SecretFlag[T any] struct {
	builder.StaticFlag[T, *SecretFlag[T]]                                // Common fluent flag metadata.
	val                                   *ScalarValue[T]                // Backing typed value.
	reveal                                func(T) string                 // Extracts the underlying string for hooks.
	wrap                                  func(string) T                 // Wraps a string as a secret.
	baseWrap                              func(string) T                 // Original constructor.
	mask                                  func(T, func(string) string) T // Applies a custom representation.
}

// RegisterSecret registers a secret flag with safe reporting and string-based hooks.
func RegisterSecret[T any](reg core.Registry, ptr *T, name, usage string, def T, wrap func(string) T, reveal func(T) string, mask func(T, func(string) string) T, redacted string) *SecretFlag[T] {
	flag := &SecretFlag[T]{reveal: reveal, wrap: wrap, baseWrap: wrap, mask: mask}
	val := NewScalarValue(ptr, def, func(raw string) (T, error) { return flag.wrap(raw), nil }, func(T) string { return redacted })
	bf := &core.BaseFlag{Name: name, Usage: usage, Value: val, Sensitive: true}
	reg.RegisterFlag(name, bf)

	flag.val = val
	flag.StaticFlag = builder.NewStaticFlag(reg, bf, ptr, flag)
	return flag
}

// Validate installs a string validator and suppresses potentially sensitive errors.
func (f *SecretFlag[T]) Validate(fn func(string) error) *SecretFlag[T] {
	if fn == nil {
		f.val.setValidate(nil)
		return f
	}
	f.val.setValidate(func(value T) error {
		if fn(f.reveal(value)) != nil {
			return errors.New("secret validation failed")
		}
		return nil
	})
	return f
}

// Finalize installs a string finalizer that wraps the result as a secret.
func (f *SecretFlag[T]) Finalize(fn func(string) string) *SecretFlag[T] {
	if fn == nil {
		f.val.setFinalize(nil)
		return f
	}
	f.val.setFinalize(func(value T) T { return f.wrap(fn(f.reveal(value))) })
	return f
}

// FinalizeDefaultValue enables finalization of unset defaults.
func (f *SecretFlag[T]) FinalizeDefaultValue() *SecretFlag[T] {
	f.val.setFinalizeDefaultValue()
	return f
}

// Default returns the wrapped default value.
func (f *SecretFlag[T]) Default() T { return f.val.def }

// Changed reports whether the flag was explicitly set.
func (f *SecretFlag[T]) Changed() bool { return f.val.changed }

// StringMaskFn sets the representation of parsed and default secrets; nil restores redaction.
func (f *SecretFlag[T]) StringMaskFn(fn func(string) string) *SecretFlag[T] {
	f.wrap = func(raw string) T { return f.mask(f.baseWrap(raw), fn) }
	f.val.def = f.mask(f.val.def, fn)
	*f.val.ptr = f.mask(*f.val.ptr, fn)
	return f
}
