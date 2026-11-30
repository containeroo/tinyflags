package dynamic

import (
	"fmt"
	"maps"
	"slices"

	"github.com/containeroo/tinyflags/internal/core"
	"github.com/containeroo/tinyflags/internal/utils"
)

// DynamicSliceValue holds parsed slice values per ID with parsing, formatting, and validation.
type DynamicSliceValue[T any] struct {
	parse         func(string) ([]T, error)      // Expands one input chunk into elements
	field         string                         // Flag field name
	def           []T                            // Default slice value
	baseDef       []T                            // Original default slice value
	changed       bool                           // Whether the value was changed
	input         core.SliceInputConfig          // Shared slice-input behavior
	hooks         core.ValueHooks[T]             // Shared parse/format/validate/finalize behavior
	finalizeID    func(string, T) T              // Optional finalizer function with ID
	collection    core.SliceHooks[T]             // Complete-slice validation and finalization hooks.
	validateAllID func(string, []T) error        // Optional collection validator with ID.
	finalizeAllID func(string, []T) ([]T, error) // Optional collection finalizer with ID.
	values        map[string][]T                 // Parsed values per ID
}

// NewDynamicSliceValue creates a new dynamic slice value.
func NewDynamicSliceValue[T any](
	field string,
	def []T,
	parse func(string) (T, error),
	format func(T) string,
	delimiter string,
	trimSpace bool,
) *DynamicSliceValue[T] {
	return &DynamicSliceValue[T]{
		parse: func(raw string) ([]T, error) {
			val, err := parse(raw)
			if err != nil {
				return nil, err
			}
			return []T{val}, nil
		},
		field:   field,
		def:     append([]T(nil), def...),
		baseDef: append([]T(nil), def...),
		input:   core.SliceInputConfig{Delimiter: delimiter, TrimSpace: trimSpace},
		hooks:   core.NewValueHooks(parse, format),
		values:  make(map[string][]T),
	}
}

// Set parses and stores one or more values for a given ID.
func (d *DynamicSliceValue[T]) Set(id, raw string) error {
	chunks, err := d.input.Split(raw)
	if err != nil {
		return err
	}

	for _, chunk := range chunks {
		chunk = d.input.Normalize(chunk)
		if chunk == "" && !d.input.AllowEmpty {
			return fmt.Errorf("invalid value %q: empty values are not allowed", chunk)
		}

		vals, err := d.parse(chunk)
		if err != nil {
			return fmt.Errorf("invalid value %q: %w", chunk, err)
		}
		for _, val := range vals {
			val, err = utils.ApplyValueHooks(val, d.hooks.Validate, d.hooks.Finalize)
			if err != nil {
				return fmt.Errorf("invalid value %q: %w", chunk, err)
			}
			if d.finalizeID != nil {
				val = d.finalizeID(id, val)
			}
			d.values[id] = append(d.values[id], val)
		}
		// An empty expansion is an explicit value, so it must not use defaults.
		if _, ok := d.values[id]; !ok {
			d.values[id] = []T{}
		}
	}
	d.changed = true
	return nil
}

// setValidate sets a validation function for individual elements.
func (d *DynamicSliceValue[T]) setValidate(fn func(T) error) {
	d.hooks.SetValidate(fn)
}

// setFinalize sets a per-item finalizer function.
func (d *DynamicSliceValue[T]) setFinalize(fn func(T) T) {
	d.hooks.SetFinalize(fn)
}

// setFinalizeDefaultValue enables running the finalizer on defaults when unset.
func (d *DynamicSliceValue[T]) setFinalizeDefaultValue() {
	d.hooks.EnableFinalizeDefault()
}

// setFinalizeWithID sets a per-item finalizer with access to the ID.
func (d *DynamicSliceValue[T]) setFinalizeWithID(fn func(string, T) T) {
	d.finalizeID = fn
}

// setDelimiter sets the delimiter used to split input values.
func (d *DynamicSliceValue[T]) setDelimiter(sep string) {
	d.input.Delimiter = sep
	d.input.NoSplit = false
}

// setTrimSpace toggles trimming leading and trailing space from each item.
func (d *DynamicSliceValue[T]) setTrimSpace(trim bool) {
	d.input.TrimSpace = trim
}

// setAllowEmpty toggles acceptance of empty items.
func (d *DynamicSliceValue[T]) setAllowEmpty(allow bool) {
	d.input.AllowEmpty = allow
}

// FieldName returns the field name of the flag.
func (d *DynamicSliceValue[T]) FieldName() string {
	return d.field
}

// ApplyDefaultFinalize applies the default-only finalizer for unset IDs.
func (d *DynamicSliceValue[T]) ApplyDefaultFinalize() {
	d.hooks.ApplyDefaultSlice(d.def, false)
}

// FinalizeCollections applies collection hooks to explicit instances and eligible defaults.
func (d *DynamicSliceValue[T]) FinalizeCollections(group string) error {
	if d.hooks.FinalizeDefault {
		values, err := core.ApplySliceHooks(d.def, d.collection)
		if err != nil {
			return fmt.Errorf("invalid default for --%s.ID.%s: %w", group, d.field, err)
		}
		d.def = values
	}

	if d.collection.Validate == nil && d.collection.Finalize == nil && d.validateAllID == nil && d.finalizeAllID == nil {
		return nil
	}

	for _, id := range slices.Sorted(maps.Keys(d.values)) {
		values, err := core.ApplySliceHooks(d.values[id], d.collection, d.collectionForID(id))
		if err != nil {
			return fmt.Errorf("invalid value for flag --%s.%s.%s: %w", group, id, d.field, err)
		}
		d.values[id] = values
	}

	return nil
}

// collectionForID adapts instance-aware callbacks to the shared collection lifecycle.
func (d *DynamicSliceValue[T]) collectionForID(id string) core.SliceHooks[T] {
	hooks := core.SliceHooks[T]{}
	if d.validateAllID != nil {
		hooks.Validate = func(values []T) error {
			return d.validateAllID(id, values)
		}
	}
	if d.finalizeAllID != nil {
		hooks.Finalize = func(values []T) ([]T, error) {
			return d.finalizeAllID(id, values)
		}
	}
	return hooks
}

// GetAny returns the slice as any for a given ID, falling back to default.
func (d *DynamicSliceValue[T]) GetAny(id string) (any, bool) {
	val, ok := d.values[id]
	if ok {
		return val, true
	}
	return d.def, false
}

// ValuesAny returns all values as a map of any.
func (d *DynamicSliceValue[T]) ValuesAny() map[string]any {
	out := make(map[string]any, len(d.values))
	for k, v := range d.values {
		out[k] = v
	}
	return out
}

// ResetParseState clears all parsed IDs and restores the original defaults.
func (d *DynamicSliceValue[T]) ResetParseState() {
	clear(d.values)
	utils.ResetSliceState(&d.def, d.baseDef, &d.changed, &d.hooks.DefaultFinalized)
}
