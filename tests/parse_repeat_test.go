package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestParseResetsState(t *testing.T) {
	t.Parallel()
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	tags := fs.StringSlice("tag", nil, "").Value()
	group := fs.DynamicGroup("server")
	group.String("addr", "", "")
	require.NoError(t, fs.Parse([]string{"--tag=a,b", "--server.first.addr=x", "--", "tail"}))
	require.Error(t, fs.Parse([]string{"--tag=bad", "--unknown"}))
	require.NoError(t, fs.Parse(nil))
	require.Empty(t, *tags)
	require.Empty(t, group.Instances())
	require.Empty(t, fs.Args())
	require.Empty(t, fs.Overrides())
	require.Equal(t, tinyflags.ValueSourceDefault, fs.Origin("tag").Source)
}
