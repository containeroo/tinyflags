package tinyflags_test

import (
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestRequiredIf(t *testing.T) {
	t.Parallel()
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	tls := fs.Bool("tls", false, "").Value()
	fs.String("cert", "", "").RequiredIf(func() bool { return *tls })
	require.NoError(t, fs.Parse(nil))
	require.ErrorContains(t, fs.Parse([]string{"--tls"}), "--cert is required")
	require.NoError(t, fs.Parse([]string{"--tls", "--cert=file"}))
}
