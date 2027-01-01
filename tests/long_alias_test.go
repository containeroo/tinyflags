package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestLongAlias(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	cmd.Command("run", "")
	host := cmd.String("host", "", "").Alias("address").Required().Value()
	require.Contains(t, cmd.HelpText(), "--address")
	require.NoError(t, cmd.Parse([]string{"run", "--address", "example"}))
	require.Equal(t, "example", *host)
	require.Equal(t, "--address", cmd.Origin("host").Key)
	require.NotContains(t, cmd.Overrides(), "address")
	require.Panics(t, func() { cmd.String("address", "", "") })
	require.Panics(t, func() { cmd.Bool("other", false, "").Alias("host") })
}
