package tinyflags_test

import (
	"errors"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnumSlice(t *testing.T) {
	t.Parallel()

	t.Run("defaults and repeated flags", func(t *testing.T) {
		t.Parallel()
		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		var modes []Mode
		tinyflags.EnumSliceVar(fs, &modes, "mode", []Mode{dev}, "Modes", dev, staging, prod)
		require.NoError(t, fs.Parse(nil))
		assert.Equal(t, []Mode{dev}, modes)
		require.NoError(t, fs.Parse([]string{"--mode=staging, prod", "--mode=dev"}))
		assert.Equal(t, []Mode{staging, prod, dev}, modes)
	})

	t.Run("environment and CLI precedence", func(t *testing.T) {
		t.Parallel()
		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.SetGetEnvFn(func(key string) string {
			if key == "ENUM_SLICE_MODES" {
				return "staging,prod"
			}
			return ""
		})
		modes := tinyflags.EnumSlice(fs, "mode", []Mode{dev}, "Modes", dev, staging, prod).Env("ENUM_SLICE_MODES").Value()
		require.NoError(t, fs.Parse(nil))
		assert.Equal(t, []Mode{staging, prod}, *modes)
		require.NoError(t, fs.Parse([]string{"--mode=dev"}))
		assert.Equal(t, []Mode{dev}, *modes)
	})

	t.Run("typed numeric choices and global delimiter", func(t *testing.T) {
		t.Parallel()
		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.GlobalDelimiter(";")
		levels := tinyflags.EnumSlice(fs, "level", []LogLevel{info}, "Levels", debug, info, warn).Value()
		require.NoError(t, fs.Parse([]string{"--level=0; 2"}))
		assert.Equal(t, []LogLevel{debug, warn}, *levels)
		require.Error(t, fs.Parse([]string{"--level=99"}))
	})

	t.Run("unknown and empty choices are rejected", func(t *testing.T) {
		t.Parallel()
		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		tinyflags.EnumSlice(fs, "mode", []Mode{dev}, "Modes", dev, prod)
		require.Error(t, fs.Parse([]string{"--mode=unknown"}))
		require.Error(t, fs.Parse([]string{"--mode=dev,"}))
	})

	t.Run("collection validation receives typed values", func(t *testing.T) {
		t.Parallel()
		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		tinyflags.EnumSlice(fs, "mode", []Mode{dev}, "Modes", dev, prod).ValidateAll(func(values []Mode) error {
			if len(values) != 2 {
				return errors.New("two modes required")
			}
			return nil
		})
		require.ErrorContains(t, fs.Parse([]string{"--mode=dev"}), "two modes required")
		require.NoError(t, fs.Parse([]string{"--mode=dev", "--mode=prod"}))
	})
}
