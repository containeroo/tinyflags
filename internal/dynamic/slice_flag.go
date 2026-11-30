package dynamic

import (
	"fmt"

	"github.com/containeroo/tinyflags/internal/builder"
	"github.com/containeroo/tinyflags/internal/utils"
)

// SliceFlag represents a dynamic slice flag with per-ID values.
type SliceFlag[T any] struct {
	*builder.DynamicFlag[T]                       // Embedded flag metadata
	item                    *DynamicSliceValue[T] // Underlying slice value store
}

// Delimiter sets the string delimiter for parsing slice values and enables splitting.
func (f *SliceFlag[T]) Delimiter(sep string) *SliceFlag[T] {
	f.item.setDelimiter(sep)
	return f
}

// NoSplit passes each flag input to the parser without delimiter splitting.
// Whitespace and empty-value options still apply. Repeated flags append values.
// Calling Delimiter afterwards enables splitting again.
func (f *SliceFlag[T]) NoSplit() *SliceFlag[T] {
	f.item.input.NoSplit = true
	return f
}

// TrimSpace trims leading and trailing whitespace from each parsed item.
func (f *SliceFlag[T]) TrimSpace() *SliceFlag[T] {
	f.item.setTrimSpace(true)
	return f
}

// PreserveSpace preserves leading and trailing whitespace in each parsed item.
func (f *SliceFlag[T]) PreserveSpace() *SliceFlag[T] {
	f.item.setTrimSpace(false)
	return f
}

// Choices restricts allowed slice values to the given list.
func (f *SliceFlag[T]) Choices(allowed ...T) *SliceFlag[T] {
	f.item.setValidate(utils.AllowOnly(f.item.hooks.Format, allowed))
	f.Allowed(utils.FormatList(f.item.hooks.Format, allowed)...)
	return f
}

// Validate sets a custom validation function for each element.
func (f *SliceFlag[T]) Validate(fn func(T) error) *SliceFlag[T] {
	f.item.setValidate(fn)
	return f
}

// Finalize sets a custom finalizer function for each element.
func (f *SliceFlag[T]) Finalize(fn func(T) T) *SliceFlag[T] {
	f.item.setFinalize(fn)
	return f
}

// ValidateAll validates the complete slice for each explicitly supplied instance.
// Passing nil removes the hook.
func (f *SliceFlag[T]) ValidateAll(fn func([]T) error) *SliceFlag[T] {
	f.item.collection.Validate = fn
	return f
}

// FinalizeAll transforms the complete slice for each explicitly supplied instance.
// Passing nil removes the hook.
func (f *SliceFlag[T]) FinalizeAll(fn func([]T) ([]T, error)) *SliceFlag[T] {
	f.item.collection.Finalize = fn
	return f
}

// ValidateAllWithID validates the complete slice with its instance ID.
// It runs after ValidateAll; passing nil removes the hook.
func (f *SliceFlag[T]) ValidateAllWithID(fn func(string, []T) error) *SliceFlag[T] {
	f.item.validateAllID = fn
	return f
}

// FinalizeAllWithID transforms the complete slice with its instance ID.
// It runs after FinalizeAll; passing nil removes the hook.
func (f *SliceFlag[T]) FinalizeAllWithID(fn func(string, []T) ([]T, error)) *SliceFlag[T] {
	f.item.finalizeAllID = fn
	return f
}

// FinalizeDefaultValue runs element finalization and non-ID collection hooks on the shared default.
func (f *SliceFlag[T]) FinalizeDefaultValue() *SliceFlag[T] {
	f.item.setFinalizeDefaultValue()
	return f
}

// FinalizeWithID sets a finalizer that receives the instance ID.
func (f *SliceFlag[T]) FinalizeWithID(fn func(string, T) T) *SliceFlag[T] {
	f.item.setFinalizeWithID(fn)
	return f
}

// Default returns the default value.
func (f *SliceFlag[T]) Default() []T {
	return f.item.def
}

// Changed returns true if the value was changed.
func (f *SliceFlag[T]) Changed() bool {
	return f.item.changed
}

// Has reports whether a value is set for the given ID.
func (f *SliceFlag[T]) Has(id string) bool {
	_, ok := f.item.values[id]
	return ok
}

// Get returns the slice for a given ID and whether it exists.
func (f *SliceFlag[T]) Get(id string) ([]T, bool) {
	val, ok := f.item.values[id]
	if !ok {
		return f.item.def, false
	}
	return val, true
}

// MustGet returns the value or panics if it is not set.
func (f *SliceFlag[T]) MustGet(id string) []T {
	val, ok := f.Get(id)
	if !ok {
		panic(fmt.Sprintf("missing required value for %s (%s)", f.item.field, id))
	}
	return val
}

// Values returns all parsed values keyed by ID.
func (f *SliceFlag[T]) Values() map[string][]T {
	return f.item.values
}

// ValuesAny returns all values as a map of any.
func (f *SliceFlag[T]) ValuesAny() map[string]any {
	out := make(map[string]any, len(f.item.values))
	for k, v := range f.item.values {
		out[k] = v
	}
	return out
}

// AllowEmpty permits empty items in the slice (e.g., "a,,b").
func (f *SliceFlag[T]) AllowEmpty() *SliceFlag[T] {
	f.item.setAllowEmpty(true)
	return f
}
