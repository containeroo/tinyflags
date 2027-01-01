package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestRunnerCopiesCollections(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	ids := []int{1}
	names := map[int]string{1: "first"}
	cmd.Run(func(got []int, labels map[int]string) {
		require.Equal(t, []int{1}, got)
		require.Equal(t, "first", labels[1])
	}, ids, names)
	r, err := cmd.ParseRunner(nil)
	require.NoError(t, err)
	ids[0] = 2
	names[1] = "second"
	require.NoError(t, r.Run(t.Context()))
}
