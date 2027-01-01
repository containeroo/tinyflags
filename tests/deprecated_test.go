package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestDeprecatedFlagHelp(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	value := cmd.String("old", "", "Old name").Deprecated("use --new").Value()
	require.Contains(t, cmd.HelpText(), "(deprecated: use --new)")
	require.NoError(t, cmd.Parse([]string{"--old=ok"}))
	require.Equal(t, "ok", *value)
}
