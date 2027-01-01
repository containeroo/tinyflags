package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestDynamicRequires(t *testing.T) {
	t.Parallel()
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	server := fs.DynamicGroup("server")
	server.String("cert", "", "").Requires("key")
	server.String("key", "", "")
	require.ErrorContains(t, fs.Parse([]string{"--server.a.cert=c", "--server.b.key=k"}), "--server.a.cert requires --server.a.key")
	require.NoError(t, fs.Parse([]string{"--server.a.cert=c", "--server.a.key=k"}))
}
