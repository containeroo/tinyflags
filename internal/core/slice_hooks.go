package core

import "slices"

// SliceHooks holds validation and finalization callbacks for a complete slice.
type SliceHooks[T any] struct {
	// Validate checks the accumulated elements without changing the stored slice.
	Validate func([]T) error
	// Finalize replaces the accumulated elements or returns an error.
	Finalize func([]T) ([]T, error)
}

// ApplySliceHooks runs all collection validators before any collection finalizers.
// Each callback receives a shallow copy; a failed hook leaves the original slice intact.
func ApplySliceHooks[T any](values []T, hooks ...SliceHooks[T]) ([]T, error) {
	for _, hook := range hooks {
		if hook.Validate != nil {
			if err := hook.Validate(slices.Clone(values)); err != nil {
				return nil, err
			}
		}
	}

	for _, hook := range hooks {
		if hook.Finalize == nil {
			continue
		}

		result, err := hook.Finalize(slices.Clone(values))
		if err != nil {
			return nil, err
		}
		values = slices.Clone(result)
	}

	return values, nil
}
