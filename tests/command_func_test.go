package tinyflags_test

import (
	"context"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestCommandRunFunc(t *testing.T) {
	t.Parallel()
	app := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	cmd := app.Command("serve", "Serve")
	port := cmd.Int("port", 80, "Port")
	called := false
	cmd.RunFunc(func(ctx context.Context) error {
		called = true
		require.Equal(t, 8080, *port.Value())
		return ctx.Err()
	})
	runner, err := app.ParseRunner([]string{"serve", "--port", "8080"})
	require.NoError(t, err)
	require.False(t, called)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, runner.Run(ctx), context.Canceled)
	require.True(t, called)
}
