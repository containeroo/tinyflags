package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestDisabledCommandBuiltins(t *testing.T) {
	t.Parallel()
	app := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	app.DisableHelp()
	app.DisableVersion()
	for _, arg := range []string{"--help", "-h", "--version"} {
		require.ErrorContains(t, app.Parse([]string{arg}), "unknown flag")
	}
	child := app.Command("child", "")
	child.DisableHelp()
	value := child.String("help", "", "").Short("h").Value()
	require.NoError(t, app.Parse([]string{"child", "-h", "manual"}))
	require.Equal(t, "manual", *value)
}
