package tinyflags

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
)

type numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

// Positive returns a validator that requires a numeric value greater than zero.
func Positive[T numeric]() func(T) error {
	return func(value T) error {
		var zero T
		if isNaN(value) || value <= zero {
			return errors.New("must be greater than zero")
		}
		return nil
	}
}

// NonNegative returns a validator that requires a numeric value greater than or equal to zero.
func NonNegative[T numeric]() func(T) error {
	return func(value T) error {
		var zero T
		if isNaN(value) || value < zero {
			return errors.New("must not be negative")
		}
		return nil
	}
}

// AtLeast returns a validator that requires a value greater than or equal to min.
func AtLeast[T ordered](min T) func(T) error {
	if isNaN(min) {
		panic("tinyflags: AtLeast minimum must be an ordered value")
	}

	return func(value T) error {
		if isNaN(value) || value < min {
			return fmt.Errorf("must be at least %v", min)
		}
		return nil
	}
}

// AtMost returns a validator that requires a value less than or equal to max.
func AtMost[T ordered](max T) func(T) error {
	if isNaN(max) {
		panic("tinyflags: AtMost maximum must be an ordered value")
	}

	return func(value T) error {
		if isNaN(value) || value > max {
			return fmt.Errorf("must be at most %v", max)
		}
		return nil
	}
}

// Between returns a validator that requires a value to be within the inclusive min/max range.
// It panics if min is greater than max or either bound is not ordered.
func Between[T ordered](min, max T) func(T) error {
	if isNaN(min) || isNaN(max) || min > max {
		panic("tinyflags: Between minimum must be less than or equal to maximum")
	}

	return func(value T) error {
		if isNaN(value) || value < min || value > max {
			return fmt.Errorf("must be between %v and %v (inclusive)", min, max)
		}
		return nil
	}
}

// isNaN reports whether value is a floating-point NaN.
func isNaN[T ordered](value T) bool {
	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Float32 && rv.Kind() != reflect.Float64 {
		return false
	}

	return math.IsNaN(rv.Float())
}

// NotBlank returns a validator that rejects empty or whitespace-only strings.
func NotBlank() func(string) error {
	return func(value string) error {
		if strings.TrimSpace(value) == "" {
			return errors.New("must not be blank")
		}
		return nil
	}
}

// MinLength returns a validator that requires at least min bytes and panics if min is negative.
func MinLength(min int) func(string) error {
	if min < 0 {
		panic("tinyflags: MinLength minimum must not be negative")
	}

	return func(value string) error {
		if len(value) < min {
			return fmt.Errorf("must be at least %d bytes", min)
		}
		return nil
	}
}

// MaxLength returns a validator that requires at most max bytes and panics if max is negative.
func MaxLength(max int) func(string) error {
	if max < 0 {
		panic("tinyflags: MaxLength maximum must not be negative")
	}

	return func(value string) error {
		if len(value) > max {
			return fmt.Errorf("must be at most %d bytes", max)
		}
		return nil
	}
}

// ExactLength returns a validator that requires exactly n bytes and panics if n is negative.
func ExactLength(n int) func(string) error {
	if n < 0 {
		panic("tinyflags: ExactLength length must not be negative")
	}

	return func(value string) error {
		if len(value) != n {
			return fmt.Errorf("must be exactly %d bytes", n)
		}
		return nil
	}
}

// LengthBetween returns a validator for an inclusive byte-length range and panics if the bounds are invalid.
func LengthBetween(min, max int) func(string) error {
	if min < 0 || max < 0 {
		panic("tinyflags: LengthBetween bounds must not be negative")
	}
	if min > max {
		panic("tinyflags: LengthBetween minimum must be less than or equal to maximum")
	}

	return func(value string) error {
		if len(value) < min || len(value) > max {
			return fmt.Errorf("must be between %d and %d bytes (inclusive)", min, max)
		}
		return nil
	}
}

// Optional returns a validator that skips validation for the zero value of T.
func Optional[T comparable](validator func(T) error) func(T) error {
	return func(value T) error {
		var zero T
		if value == zero {
			return nil
		}

		return validator(value)
	}
}

// Unique returns a validator that rejects duplicate elements using Go equality.
// Elements must be comparable at runtime; interface values containing non-comparable values are unsupported.
func Unique[T comparable]() func([]T) error {
	return func(values []T) error {
		seen := make(map[T]int, len(values))
		for i, value := range values {
			if first, exists := seen[value]; exists {
				return fmt.Errorf("duplicate elements at positions %d and %d", first+1, i+1)
			}
			seen[value] = i
		}
		return nil
	}
}

// MinItems returns a validator that requires at least min elements and panics if min is negative.
func MinItems[T any](min int) func([]T) error {
	if min < 0 {
		panic("tinyflags: MinItems minimum must not be negative")
	}

	return func(values []T) error {
		if len(values) < min {
			return fmt.Errorf("item count must be at least %d", min)
		}
		return nil
	}
}

// MaxItems returns a validator that requires at most max elements and panics if max is negative.
func MaxItems[T any](max int) func([]T) error {
	if max < 0 {
		panic("tinyflags: MaxItems maximum must not be negative")
	}

	return func(values []T) error {
		if len(values) > max {
			return fmt.Errorf("item count must be at most %d", max)
		}
		return nil
	}
}

// ExactItems returns a validator that requires exactly n elements and panics if n is negative.
func ExactItems[T any](n int) func([]T) error {
	if n < 0 {
		panic("tinyflags: ExactItems count must not be negative")
	}

	return func(values []T) error {
		if len(values) != n {
			return fmt.Errorf("item count must be exactly %d", n)
		}
		return nil
	}
}

// ItemsBetween returns a validator for an inclusive item-count range and panics if the bounds are invalid.
func ItemsBetween[T any](min, max int) func([]T) error {
	if min < 0 || max < 0 {
		panic("tinyflags: ItemsBetween bounds must not be negative")
	}
	if min > max {
		panic("tinyflags: ItemsBetween minimum must be less than or equal to maximum")
	}

	return func(values []T) error {
		if len(values) < min || len(values) > max {
			return fmt.Errorf("item count must be between %d and %d (inclusive)", min, max)
		}
		return nil
	}
}

// AllOf returns a validator that runs validators in order and returns the first error unchanged.
// An empty list accepts all values; a nil validator panics at construction time.
func AllOf[T any](validators ...func(T) error) func(T) error {
	for _, validator := range validators {
		if validator == nil {
			panic("tinyflags: AllOf validator must not be nil")
		}
	}
	validators = slices.Clone(validators)

	return func(value T) error {
		for _, validator := range validators {
			if err := validator(value); err != nil {
				return err
			}
		}
		return nil
	}
}
