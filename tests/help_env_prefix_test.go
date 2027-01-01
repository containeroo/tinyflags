package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestHelpLeavesEnvPrefixLive(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	cmd.EnvPrefix("OLD")
	host := cmd.String("host", "", "").Value()
	require.Contains(t, cmd.HelpText(), "OLD_HOST")
	cmd.EnvPrefix("NEW")
	cmd.SetGetEnvFn(func(key string) string { return key })
	require.NoError(t, cmd.Parse(nil))
	require.Equal(t, "NEW_HOST", *host)
}
