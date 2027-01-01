package tinyflags_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestExamples builds each executable once and checks the commands in the guide.
func TestExamples(t *testing.T) {
	bin := t.TempDir()
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin+string(os.PathSeparator), "./examples/...")
	build.Dir = ".."
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)

	guide, err := os.ReadFile("../docs/content/examples.md")
	require.NoError(t, err)
	programs, err := os.ReadDir(bin)
	require.NoError(t, err)
	require.NotEmpty(t, programs)
	binaries := make(map[string]string)
	for _, program := range programs {
		name := strings.TrimSuffix(program.Name(), ".exe")
		path := filepath.Join(bin, program.Name())
		binaries[name] = path
		t.Run(name, func(t *testing.T) {
			help, err := exec.Command(path, "--help").CombinedOutput()
			require.NoError(t, err, "%s", help)
			require.Contains(t, string(help), "Usage:")
			invalid, err := exec.Command(path, "--unknown-option").CombinedOutput()
			require.Error(t, err)
			require.Contains(t, string(invalid), "unknown flag")
		})
	}

	// Only launch binaries built above. Never pass Markdown to a shell.
	tested := make(map[string]bool)
	for _, block := range strings.Split(string(guide), "```sh\n")[1:] {
		line, rest, ok := strings.Cut(block, "\n```\n\n```text\n")
		require.True(t, ok)
		want, _, ok := strings.Cut(rest, "```")
		require.True(t, ok)
		t.Run(line, func(t *testing.T) {
			env, invocation, ok := strings.Cut(line, "go run ./examples/")
			require.True(t, ok)
			args := strings.Fields(invocation)
			require.NotEmpty(t, args)
			name := args[0]
			require.Contains(t, binaries, name)
			tested[name] = true
			cmd := exec.Command(binaries[name], args[1:]...)
			cmd.Env = []string{}
			if env != "" {
				key, value, found := strings.Cut(strings.TrimSpace(env), "=")
				require.True(t, found)
				require.Contains(t, []string{"APP_PORT", "OLD_HOST", "APP_TOKEN"}, key)
				cmd.Env = []string{key + "=" + value}
			}
			got, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", got)
			require.Equal(t, want, string(got))
		})
	}
	require.Len(t, tested, len(binaries))
}
