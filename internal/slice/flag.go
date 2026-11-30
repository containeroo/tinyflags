package slice

import (
	"github.com/containeroo/tinyflags/internal/builder"
	"github.com/containeroo/tinyflags/internal/utils"
)

// SliceFlag is the user‐facing builder for slice flags.
type SliceFlag[T any] struct {
	builder.StaticFlag[[]T, *SliceFlag[T]]                // Embedded fluent static-flag metadata.
	val                                    *SliceValue[T] // Mutable slice value backing the flag.
}

// Delimiter sets the delimiter used to split input values and enables splitting.
func (f *SliceFlag[T]) Delimiter(sep string) *SliceFlag[T] {
	f.val.input.Delimiter = sep
	f.val.input.NoSplit = false
	return f
}

// NoSplit passes each flag input to the parser without delimiter splitting.
// Whitespace and empty-value options still apply. Repeated flags append values.
// Calling Delimiter afterwards enables splitting again.
func (f *SliceFlag[T]) NoSplit() *SliceFlag[T] {
	f.val.input.NoSplit = true
	return f
}

// TrimSpace trims leading and trailing whitespace from each parsed item.
func (f *SliceFlag[T]) TrimSpace() *SliceFlag[T] {
	f.val.setTrimSpace(true)
	return f
}

// PreserveSpace preserves leading and trailing whitespace in each parsed item.
func (f *SliceFlag[T]) PreserveSpace() *SliceFlag[T] {
	f.val.setTrimSpace(false)
	return f
}

// Choices restricts allowed slice elements.
func (f *SliceFlag[T]) Choices(allowed ...T) *SliceFlag[T] {
	f.val.setValidate(utils.AllowOnly(f.val.hooks.Format, allowed))
	f.Allowed(utils.FormatList(f.val.hooks.Format, allowed)...)

	return f
}

// Validate lets you plug in arbitrary per‐element checks.
func (f *SliceFlag[T]) Validate(fn func(T) error) *SliceFlag[T] {
	f.val.setValidate(fn)
	return f
}

// Finalize sets a custom finalizer function for each element.
func (f *SliceFlag[T]) Finalize(fn func(T) T) *SliceFlag[T] {
	f.val.setFinalize(fn)
	return f
}

// ValidateAll validates the complete slice after all elements have been parsed.
// Passing nil removes the hook.
func (f *SliceFlag[T]) ValidateAll(fn func([]T) error) *SliceFlag[T] {
	f.val.collection.Validate = fn
	return f
}

// FinalizeAll transforms the complete slice once after collection validation.
// Passing nil removes the hook.
func (f *SliceFlag[T]) FinalizeAll(fn func([]T) ([]T, error)) *SliceFlag[T] {
	f.val.collection.Finalize = fn
	return f
}

// FinalizeDefaultValue runs element finalization and collection hooks on unset defaults.
func (f *SliceFlag[T]) FinalizeDefaultValue() *SliceFlag[T] {
	f.val.setFinalizeDefaultValue()
	return f
}

// AllowEmpty permits empty items in the slice (e.g., "a,,b").
func (f *SliceFlag[T]) AllowEmpty() *SliceFlag[T] {
	f.val.setAllowEmpty(true)
	return f
}

// Default returns the default value.
func (f *SliceFlag[T]) Default() []T {
	return f.val.def
}

// Changed returns true if the value was changed.
func (f *SliceFlag[T]) Changed() bool {
	return f.val.changed
}
