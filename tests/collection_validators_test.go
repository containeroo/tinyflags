package tinyflags_test

import (
	"errors"
	"math"
	"net"
	"strings"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnique(t *testing.T) {
	t.Parallel()

	t.Run("strings", func(t *testing.T) {
		t.Parallel()

		validate := tinyflags.Unique[string]()
		assert.NoError(t, validate(nil))
		assert.NoError(t, validate([]string{}))
		assert.NoError(t, validate([]string{"a"}))
		assert.NoError(t, validate([]string{"a", "A"}))
		assert.EqualError(t, validate([]string{"secret", "other", "secret"}), "duplicate elements at positions 1 and 3")
		assert.EqualError(t, validate([]string{"", ""}), "duplicate elements at positions 1 and 2")
		assert.NoError(t, validate([]string{"secret", "other"}))
	})

	t.Run("named types", func(t *testing.T) {
		t.Parallel()

		type port int
		validate := tinyflags.Unique[port]()
		assert.NoError(t, validate([]port{80, 443}))
		assert.EqualError(t, validate([]port{80, 443, 443}), "duplicate elements at positions 2 and 3")
	})

	t.Run("Go equality", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, tinyflags.Unique[float64]()([]float64{math.NaN(), math.NaN()}))
		assert.Error(t, tinyflags.Unique[float64]()([]float64{0, math.Copysign(0, -1)}))
		a, b := 1, 1
		assert.NoError(t, tinyflags.Unique[*int]()([]*int{&a, &b}))
		assert.Error(t, tinyflags.Unique[*int]()([]*int{&a, &a}))
	})
}

func TestMinItems(t *testing.T) {
	t.Parallel()

	validate := tinyflags.MinItems[int](2)
	assert.EqualError(t, validate(nil), "item count must be at least 2")
	assert.EqualError(t, validate([]int{1}), "item count must be at least 2")
	assert.NoError(t, validate([]int{1, 2}))
	assert.NoError(t, validate([]int{1, 2, 3}))
	assert.NoError(t, tinyflags.MinItems[int](0)(nil))
	assert.Panics(t, func() { tinyflags.MinItems[int](-1) })
}

func TestMaxItems(t *testing.T) {
	t.Parallel()

	validate := tinyflags.MaxItems[string](2)
	assert.NoError(t, validate(nil))
	assert.NoError(t, validate([]string{}))
	assert.NoError(t, validate([]string{"a", "b"}))
	assert.EqualError(t, validate([]string{"a", "b", "c"}), "item count must be at most 2")
	assert.NoError(t, tinyflags.MaxItems[string](0)(nil))
	assert.Error(t, tinyflags.MaxItems[string](0)([]string{"a"}))
	assert.Panics(t, func() { tinyflags.MaxItems[string](-1) })
}

func TestExactItems(t *testing.T) {
	t.Parallel()

	validate := tinyflags.ExactItems[net.IP](1)
	assert.EqualError(t, validate(nil), "item count must be exactly 1")
	assert.NoError(t, validate([]net.IP{net.IPv4(127, 0, 0, 1)}))
	assert.Error(t, validate([]net.IP{nil, nil}))
	assert.NoError(t, tinyflags.ExactItems[int](0)([]int{}))
	assert.Error(t, tinyflags.ExactItems[int](0)([]int{1}))
	assert.Panics(t, func() { tinyflags.ExactItems[int](-1) })
}

func TestItemsBetween(t *testing.T) {
	t.Parallel()

	validate := tinyflags.ItemsBetween[int](1, 3)
	assert.EqualError(t, validate(nil), "item count must be between 1 and 3 (inclusive)")
	assert.NoError(t, validate([]int{1}))
	assert.NoError(t, validate([]int{1, 2}))
	assert.NoError(t, validate([]int{1, 2, 3}))
	assert.EqualError(t, validate([]int{1, 2, 3, 4}), "item count must be between 1 and 3 (inclusive)")
	assert.NoError(t, tinyflags.ItemsBetween[int](0, 0)(nil))
	assert.NoError(t, tinyflags.ItemsBetween[int](2, 2)([]int{1, 2}))

	t.Run("invalid bounds", func(t *testing.T) {
		t.Parallel()

		assert.Panics(t, func() { tinyflags.ItemsBetween[int](-1, 3) })
		assert.Panics(t, func() { tinyflags.ItemsBetween[int](0, -1) })
		assert.Panics(t, func() { tinyflags.ItemsBetween[int](3, 1) })
	})
}

func TestAllOf(t *testing.T) {
	t.Parallel()

	t.Run("order and first error", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("validation failed")
		var calls []int
		validate := tinyflags.AllOf(
			func(value int) error { calls = append(calls, value); return nil },
			func(value int) error { calls = append(calls, value+1); return failure },
			func(value int) error { calls = append(calls, value+2); return nil },
		)
		require.ErrorIs(t, validate(1), failure)
		assert.Equal(t, []int{1, 2}, calls)
	})

	t.Run("scalar validators", func(t *testing.T) {
		t.Parallel()

		validate := tinyflags.AllOf(tinyflags.NotBlank(), tinyflags.MinLength(3))
		assert.NoError(t, validate("abc"))
		assert.EqualError(t, validate(" "), "must not be blank")
		assert.EqualError(t, validate("ab"), "must be at least 3 bytes")
	})

	t.Run("empty and nil validators", func(t *testing.T) {
		t.Parallel()

		assert.NoError(t, tinyflags.AllOf[int]()(0))
		assert.Panics(t, func() { tinyflags.AllOf[int](nil) })
	})

	t.Run("copies validator list", func(t *testing.T) {
		t.Parallel()

		validators := []func(int) error{tinyflags.AtLeast(1)}
		validate := tinyflags.AllOf(validators...)
		validators[0] = tinyflags.AtLeast(10)
		assert.NoError(t, validate(1))
	})
}

func TestCollectionValidatorIntegration(t *testing.T) {
	t.Parallel()

	t.Run("static slice accumulates normalized values", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		flag := fs.StringSlice("names", nil, "Names").
			Finalize(strings.ToLower).
			ValidateAll(tinyflags.AllOf(tinyflags.Unique[string](), tinyflags.ItemsBetween[string](2, 3)))

		err := fs.Parse([]string{"--names=A,b", "--names=a"})
		require.ErrorContains(t, err, "--names")
		assert.ErrorContains(t, err, "duplicate elements at positions 1 and 3")
		assert.ErrorContains(t, fs.Parse([]string{"--names=a"}), "item count must be between 2 and 3 (inclusive)")
		require.NoError(t, fs.Parse([]string{"--names=A,b"}))
		assert.Equal(t, []string{"a", "b"}, *flag.Value())
	})

	t.Run("environment and CLI precedence", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.SetGetEnvFn(func(key string) string {
			if key == "TEST_UNIQUE_PORTS" {
				return "80,80"
			}
			return ""
		})
		fs.IntSlice("ports", nil, "Ports").Env("TEST_UNIQUE_PORTS").ValidateAll(tinyflags.Unique[int]())
		assert.ErrorContains(t, fs.Parse(nil), "duplicate elements")
		assert.NoError(t, fs.Parse([]string{"--ports=80,443"}))
	})

	t.Run("dynamic instances are independent", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.DynamicGroup("http").IntSlice("ports", nil, "Ports").
			ValidateAll(tinyflags.AllOf(tinyflags.Unique[int](), tinyflags.ExactItems[int](2)))

		require.NoError(t, fs.Parse([]string{"--http.a.ports=80,443", "--http.b.ports=80,443"}))
		err := fs.Parse([]string{"--http.a.ports=80", "--http.a.ports=80"})
		require.ErrorContains(t, err, "--http.a.ports")
		assert.ErrorContains(t, err, "duplicate elements")
		assert.ErrorContains(t, fs.Parse([]string{"--http.b.ports=80"}), "item count must be exactly 2")
	})

	t.Run("positional arguments", func(t *testing.T) {
		t.Parallel()

		cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
		cmd.SetPositionalFinalize(strings.ToLower)
		cmd.SetPositionalValidateAll(tinyflags.AllOf(tinyflags.MinItems[string](1), tinyflags.Unique[string]()))

		assert.ErrorContains(t, cmd.Parse(nil), "item count must be at least 1")
		assert.ErrorContains(t, cmd.Parse([]string{"A", "a"}), "duplicate elements")
		require.NoError(t, cmd.Parse([]string{"A", "b"}))
		assert.Equal(t, []string{"a", "b"}, cmd.Args())
	})

	t.Run("default validation remains opt-in", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		flag := fs.IntSlice("ports", []int{80, 80}, "Ports").ValidateAll(tinyflags.Unique[int]())
		require.NoError(t, fs.Parse(nil))
		flag.FinalizeDefaultValue()
		assert.ErrorContains(t, fs.Parse(nil), "duplicate elements")
	})
}
