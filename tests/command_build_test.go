package tinyflags_test

import (
	"context"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

type portRunner struct {
	port int // Port selected when the command was parsed.
}

// Run satisfies tinyflags.Runner.
func (portRunner) Run(context.Context) error { return nil }

func TestTypedBuild(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	port := cmd.Int("port", 80, "").Value()
	cmd.Build(func() (tinyflags.Runner, error) { return portRunner{*port}, nil })
	first, err := cmd.ParseRunner([]string{"--port=81"})
	require.NoError(t, err)
	second, err := cmd.ParseRunner([]string{"--port=82"})
	require.NoError(t, err)
	require.Equal(t, portRunner{81}, first)
	require.Equal(t, portRunner{82}, second)
	cmd.Build(func() (tinyflags.Runner, error) { return nil, nil })
	_, err = cmd.ParseRunner(nil)
	require.Error(t, err)
}
