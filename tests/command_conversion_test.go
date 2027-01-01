package tinyflags_test

import (
	"context"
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

func TestCommandInvocation(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	cmd.Run(func(ids ...int) { require.Equal(t, []int{1, 2}, ids) }, []int{1, 2})
	runner, err := cmd.ParseRunner(nil)
	require.NoError(t, err)
	require.NoError(t, runner.Run(t.Context()))

	type customContext interface {
		context.Context
		Custom()
	}
	cmd.Run(func(customContext) { t.Fatal("incompatible context was injected") })
	runner, err = cmd.ParseRunner(nil)
	require.NoError(t, err)
	require.ErrorContains(t, runner.Run(t.Context()), "cannot satisfy")

	cmd.Build(func() (tinyflags.Runner, error) { var r *portRunner; return r, nil })
	_, err = cmd.ParseRunner(nil)
	require.ErrorContains(t, err, "nil Runner")
}
