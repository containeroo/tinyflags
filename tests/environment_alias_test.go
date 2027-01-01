package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestEnvAliases(t *testing.T) {
	t.Parallel()
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	env := map[string]string{"OLD": "old", "OLDER": "older"}
	fs.SetGetEnvFn(func(k string) string { return env[k] })
	value := fs.String("host", "", "").Env("NEW").EnvAliases("OLD", "OLDER").Value()
	disabled := fs.String("off", "", "").EnvAliases("OLD").DisableEnv().Value()
	require.NoError(t, fs.Parse(nil))
	require.Equal(t, "old", *value)
	require.Empty(t, *disabled)
	require.Equal(t, "OLD", fs.Origin("host").Key)
	env["NEW"] = "new"
	require.NoError(t, fs.Parse(nil))
	require.Equal(t, "new", *value)
	require.NoError(t, fs.Parse([]string{"--host=cli"}))
	require.Equal(t, "cli", *value)
}
