package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestInvalidCommandBindings(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	cmd.Run(func([2]int) {}, []int{1})
	_, err := cmd.ParseRunner(nil)
	require.ErrorContains(t, err, "binding 1")
	var handler func()
	require.Panics(t, func() { cmd.Run(handler) })
	var build func() tinyflags.Runner
	require.Panics(t, func() { cmd.BuildCommand(build) })
}
