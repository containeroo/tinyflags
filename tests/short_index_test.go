package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestReplaceShortAlias(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	first := cmd.Bool("first", false, "").Short("a").Short("b").Value()
	second := cmd.Bool("second", false, "").Short("a").Value()
	cmd.Command("run", "")
	require.NoError(t, cmd.Parse([]string{"run", "-a"}))
	require.True(t, *second)
	require.False(t, *first)
}
