package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestCommandShortGroup(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	verbose := cmd.Counter("verbose", 0, "Verbosity").Short("v").Value()
	port := cmd.Globals().Int("port", 80, "Port").Short("p").Value()
	var unknown []string
	cmd.OnUnknownFlag(func(name string) error {
		unknown = append(unknown, name)
		return nil
	})

	require.NoError(t, cmd.Parse([]string{"-vxp8080"}))
	require.Equal(t, 1, *verbose)
	require.Equal(t, []string{"-x"}, unknown)
	require.Equal(t, 8080, *port)
}
