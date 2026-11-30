package tinyflags_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSliceCollectionHooks(t *testing.T) {
	t.Parallel()

	t.Run("accumulates occurrences before running hooks", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		var calls []string
		flag := fs.StringSlice("name", nil, "Names").
			Finalize(strings.ToUpper).
			ValidateAll(func(values []string) error {
				calls = append(calls, "validate")
				assert.Equal(t, []string{"BOB", "ALICE", "BOB"}, values)
				values[0] = "ignored"
				return nil
			}).
			FinalizeAll(func(values []string) ([]string, error) {
				calls = append(calls, "finalize")
				slices.Sort(values)
				return slices.Compact(values), nil
			})
		fs.Validate(func() error {
			calls = append(calls, "cross-flag")
			assert.Equal(t, []string{"ALICE", "BOB"}, *flag.Value())
			return nil
		})

		require.NoError(t, fs.Parse([]string{"--name=bob,alice", "--name=bob"}))
		assert.Equal(t, []string{"validate", "finalize", "cross-flag"}, calls)
		assert.Equal(t, []string{"ALICE", "BOB"}, fs.Overrides()["name"].Value)
	})

	t.Run("explicit empty value preserves provenance", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		flag := fs.StringSlice("groups", []string{"admins"}, "Groups").AllowEmpty().
			FinalizeAll(func(values []string) ([]string, error) {
				if len(values) == 1 && values[0] == "" {
					return nil, nil
				}
				return values, nil
			}).Required()

		require.NoError(t, fs.Parse([]string{"--groups="}))
		assert.Nil(t, *flag.Value())
		assert.True(t, flag.Changed())
		assert.Equal(t, []string(nil), fs.Overrides()["groups"].Value)
		assert.Equal(t, tinyflags.ValueOrigin{Source: tinyflags.ValueSourceFlag, Key: "--groups"}, fs.Origin("groups"))
	})

	t.Run("environment values and CLI precedence", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.SetGetEnvFn(func(key string) string {
			if key == "TEST_COLLECTION_NAMES" {
				return "b,a,b"
			}
			return ""
		})
		calls := 0
		flag := fs.StringSlice("name", nil, "Names").Env("TEST_COLLECTION_NAMES").
			FinalizeAll(func(values []string) ([]string, error) {
				calls++
				slices.Sort(values)
				return slices.Compact(values), nil
			})

		require.NoError(t, fs.Parse(nil))
		assert.Equal(t, []string{"a", "b"}, *flag.Value())
		assert.Equal(t, tinyflags.ValueSourceEnvironment, fs.Origin("name").Source)

		require.NoError(t, fs.Parse([]string{"--name=d,c"}))
		assert.Equal(t, []string{"c", "d"}, *flag.Value())
		assert.Equal(t, tinyflags.ValueSourceFlag, fs.Origin("name").Source)
		assert.Equal(t, 2, calls)
	})

	t.Run("defaults only run when enabled and reset between parses", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		calls := 0
		flag := fs.IntSlice("ports", []int{1}, "Ports").
			Finalize(func(value int) int { return value + 1 }).
			FinalizeAll(func(values []int) ([]int, error) {
				calls++
				return append(values, 3), nil
			})

		require.NoError(t, fs.Parse(nil))
		assert.Equal(t, []int{1}, *flag.Value())
		assert.Zero(t, calls)

		flag.FinalizeDefaultValue()
		require.NoError(t, fs.Parse(nil))
		assert.Equal(t, []int{2, 3}, *flag.Value())
		assert.False(t, flag.Changed())
		assert.Empty(t, fs.Overrides())

		require.NoError(t, fs.Parse(nil))
		assert.Equal(t, []int{2, 3}, *flag.Value())
		assert.Equal(t, 2, calls)
	})

	t.Run("validator failure skips finalizer", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		failure := errors.New("invalid collection")
		flag := fs.IntSlice("ports", nil, "Ports").
			ValidateAll(func(values []int) error {
				values[0] = 99
				return failure
			}).
			FinalizeAll(func(values []int) ([]int, error) {
				t.Fatal("finalizer must not run")
				return values, nil
			})

		err := fs.Parse([]string{"--ports=1,2"})
		require.ErrorIs(t, err, failure)
		assert.ErrorContains(t, err, "--ports")
		assert.Equal(t, []int{1, 2}, *flag.Value())
	})

	t.Run("finalizer failure does not publish changes", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		failure := errors.New("cannot finalize")
		flag := fs.IntSlice("ports", nil, "Ports").
			FinalizeAll(func(values []int) ([]int, error) {
				values[0] = 99
				return nil, failure
			})

		require.ErrorIs(t, fs.Parse([]string{"--ports=1,2"}), failure)
		assert.Equal(t, []int{1, 2}, *flag.Value())
	})

	t.Run("NotEmpty checks finalized slice", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.StringSlice("groups", nil, "Groups").AllowEmpty().
			FinalizeAll(func([]string) ([]string, error) { return nil, nil }).NotEmpty()

		require.ErrorContains(t, fs.Parse([]string{"--groups="}), "--groups must not be empty")
	})

	t.Run("help and version skip collection hooks", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.Version("test")
		fs.StringSlice("names", nil, "Names").
			FinalizeAll(func(values []string) ([]string, error) {
				t.Fatal("collection hook must not run")
				return values, nil
			}).FinalizeDefaultValue()

		assert.True(t, tinyflags.IsHelpRequested(fs.Parse([]string{"--names=a", "--help"})))
		assert.True(t, tinyflags.IsVersionRequested(fs.Parse([]string{"--names=a", "--version"})))
	})

	t.Run("nil callbacks remove hooks", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		flag := fs.IntSlice("ports", nil, "Ports").
			ValidateAll(func([]int) error { return errors.New("unexpected validation") }).
			FinalizeAll(func([]int) ([]int, error) { return nil, errors.New("unexpected finalization") }).
			ValidateAll(nil).
			FinalizeAll(nil)

		require.NoError(t, fs.Parse([]string{"--ports=1,2"}))
		assert.Equal(t, []int{1, 2}, *flag.Value())
	})

	t.Run("command scopes finalize before returning", func(t *testing.T) {
		t.Parallel()

		app := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
		serve := app.Command("serve", "Serve")
		global := app.Globals().IntSlice("ports", nil, "Ports").
			FinalizeAll(func(values []int) ([]int, error) { slices.Sort(values); return values, nil })
		local := serve.IntSlice("ports-local", nil, "Local ports").
			FinalizeAll(func(values []int) ([]int, error) { slices.Sort(values); return values, nil })

		require.NoError(t, app.Parse([]string{"--ports=3", "serve", "--ports=1", "--ports-local=2,1"}))
		assert.Equal(t, []int{1, 3}, *global.Value())
		assert.Equal(t, []int{1, 2}, *local.Value())
	})
}

func TestDynamicSliceCollectionHooks(t *testing.T) {
	t.Parallel()

	t.Run("composes callbacks once per ID in sorted order", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		var calls []string
		flag := fs.DynamicGroup("http").IntSlice("ports", nil, "Ports").
			ValidateAll(func(values []int) error {
				calls = append(calls, "validate")
				values[0] = 99
				return nil
			}).
			ValidateAllWithID(func(id string, values []int) error {
				calls = append(calls, "validate:"+id)
				assert.NotContains(t, values, 99)
				return nil
			}).
			FinalizeAll(func(values []int) ([]int, error) {
				calls = append(calls, "finalize")
				slices.Sort(values)
				return slices.Compact(values), nil
			}).
			FinalizeAllWithID(func(id string, values []int) ([]int, error) {
				calls = append(calls, "finalize:"+id)
				if id == "b" {
					return nil, nil
				}
				return values, nil
			})

		require.NoError(t, fs.Parse([]string{"--http.b.ports=3", "--http.a.ports=2,1", "--http.a.ports=2"}))
		assert.Equal(t, []string{"validate", "validate:a", "finalize", "finalize:a", "validate", "validate:b", "finalize", "finalize:b"}, calls)
		assert.Equal(t, []int{1, 2}, flag.MustGet("a"))
		assert.Nil(t, flag.MustGet("b"))
		assert.True(t, flag.Has("b"))
		assert.Equal(t, []int(nil), fs.Overrides()["http.b.ports"].Value)
		assert.Equal(t, tinyflags.ValueSourceFlag, fs.Origin("http.b.ports").Source)

		require.NoError(t, fs.Parse(nil))
		assert.False(t, flag.Changed())
		assert.False(t, flag.Has("b"))
		assert.Len(t, calls, 8)
	})

	t.Run("shared default has no synthetic instance ID", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		group := fs.DynamicGroup("http")
		flag := group.IntSlice("ports", []int{2, 1}, "Ports").
			FinalizeAll(func(values []int) ([]int, error) { slices.Sort(values); return values, nil }).
			FinalizeAllWithID(func(id string, values []int) ([]int, error) {
				t.Fatal("ID hook must not run for defaults")
				return values, nil
			}).FinalizeDefaultValue()

		require.NoError(t, fs.Parse(nil))
		values, set := flag.Get("missing")
		assert.Equal(t, []int{1, 2}, values)
		assert.False(t, set)
		assert.Empty(t, group.Instances())
		assert.Empty(t, fs.Overrides())
	})

	t.Run("custom parser empty expansion runs collection hooks", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		flag := tinyflags.DynamicSlice(fs.DynamicGroup("http"), "codes", []int{200}, "Codes", parseStatusCodes, strconv.Itoa).
			FinalizeAll(func(values []int) ([]int, error) {
				assert.Empty(t, values)
				return []int{204}, nil
			})

		require.NoError(t, fs.Parse([]string{"--http.api.codes=none"}))
		assert.Equal(t, []int{204}, flag.MustGet("api"))
	})

	t.Run("ID finalizer errors preserve input and identify field", func(t *testing.T) {
		t.Parallel()

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		failure := errors.New("invalid ports")
		flag := fs.DynamicGroup("http").IntSlice("ports", nil, "Ports").
			FinalizeAll(func(values []int) ([]int, error) { return append(values, 3), nil }).
			FinalizeAllWithID(func(id string, values []int) ([]int, error) {
				values[0] = 99
				return nil, failure
			})

		err := fs.Parse([]string{"--http.api.ports=1,2"})
		require.ErrorIs(t, err, failure)
		assert.ErrorContains(t, err, "--http.api.ports")
		assert.Equal(t, []int{1, 2}, flag.MustGet("api"))
	})
}
