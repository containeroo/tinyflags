package tinyflags_test

import (
	"strings"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestCommandFlagSetParity(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"-vvp81", "--", "--literal"}, {"--listen", "90", "tail"}, {"--port=bad"}, {"--port"}, {"--unknown"}, {"--port=-1"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
			cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
			for _, set := range []*tinyflags.FlagSet{fs, cmd.FlagSet} {
				set.Int("port", 80, "").Short("p").Alias("listen")
				set.Counter("verbose", 0, "").Short("v")
			}
			want, got := fs.Parse(args), cmd.Parse(args)
			if want != nil {
				require.EqualError(t, got, want.Error())
				return
			}
			require.NoError(t, got)
			require.Equal(t, fs.Args(), cmd.Args())
			require.Equal(t, fs.Overrides(), cmd.Overrides())
		})
	}
}
