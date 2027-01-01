package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestConflictsWith(t *testing.T) {
	t.Parallel()
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	fs.Bool("tls", false, "").ConflictsWith("plain")
	fs.Bool("plain", false, "")
	require.NoError(t, fs.Parse([]string{"--plain"}))
	require.ErrorContains(t, fs.Parse([]string{"--plain=false", "--tls"}), "--tls conflicts with --plain")
}
