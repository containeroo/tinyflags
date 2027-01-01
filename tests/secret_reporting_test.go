package tinyflags_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/containeroo/tinyflags"
	"github.com/stretchr/testify/require"
)

func TestSecretReporting(t *testing.T) {
	t.Parallel()
	cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
	cmd.Secret("token", tinyflags.NewSecret("private-default"), "Token").Alias("key").EnvAliases("OLD_TOKEN").Validate(func(raw string) error { return errors.New(raw) })
	cmd.SetGetEnvFn(func(string) string { return "private-env" })
	for _, args := range [][]string{nil, {"--key=private-cli"}} {
		err := cmd.Parse(args)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "private-")
		require.NotContains(t, cmd.HelpText(), "private-")
		require.NotContains(t, fmt.Sprint(cmd.Overrides()), "private-")
	}
}
