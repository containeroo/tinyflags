package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestValidationOrder(t *testing.T) {
	t.Parallel()
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	fs.String("z", "", "").Required()
	fs.String("a", "", "").Required()
	fs.SortedFlags()
	for range 20 {
		require.ErrorContains(t, fs.Parse(nil), "--z is required")
	}
}
