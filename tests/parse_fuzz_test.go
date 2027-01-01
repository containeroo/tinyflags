package tinyflags_test

import (
	"strings"
	"testing"

	"github.com/containeroo/tinyflags"
)

// FuzzParseStaticArgs fuzzes parsing of static flag arguments.
func FuzzParseStaticArgs(f *testing.F) {
	seeds := [][]string{
		{"--name=alice", "--count=3", "--debug"},
		{"-d", "--count", "7", "positional"},
		{"--name=a,b", "--unknown"},
		{"--", "--name=literal", "tail"},
	}
	for _, seed := range seeds {
		f.Add(strings.Join(seed, "\n"))
	}

	f.Fuzz(func(t *testing.T, joined string) {
		args := fuzzArgs(joined)

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		fs.String("name", "", "name")
		fs.Int("count", 0, "count")
		fs.Bool("debug", false, "debug").Short("d")
		fs.StringSlice("tag", nil, "tags")
		fs.MinPositional(0)

		_ = fs.Parse(args)
	})
}

// FuzzParseDynamicArgs fuzzes parsing of dynamic flag arguments.
func FuzzParseDynamicArgs(f *testing.F) {
	seeds := [][]string{
		{"--http.alpha.addr=127.0.0.1", "--http.alpha.port=8080"},
		{"--http.beta.tags=a,b,c", "--http.beta.enabled"},
		{"--http.alpha.addr", "localhost"},
		{"--http.alpha.unknown=value"},
	}
	for _, seed := range seeds {
		f.Add(strings.Join(seed, "\n"))
	}

	f.Fuzz(func(t *testing.T, joined string) {
		args := fuzzArgs(joined)

		fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
		http := fs.DynamicGroup("http")
		http.String("addr", "", "addr")
		http.Int("port", 80, "port")
		http.StringSlice("tags", nil, "tags")
		http.Bool("enabled", false, "enabled")

		_ = fs.Parse(args)
	})
}

// fuzzArgs converts a fuzz seed into a bounded argument slice.
func fuzzArgs(joined string) []string {
	if joined == "" {
		return nil
	}

	parts := strings.Split(joined, "\n")
	args := make([]string, 0, len(parts))
	for _, part := range parts {
		if len(part) > 64 {
			part = part[:64]
		}
		args = append(args, part)
	}
	return args
}

// FuzzCommandRouting exercises local, inherited and dynamic options across reparses.
func FuzzCommandRouting(f *testing.F) {
	for _, seed := range []string{"serve\n-vp81", "serve\n--server.a.addr=x", "serve\n--\n--help", "--address\nserve", "serve\n-vx"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 2048 {
			t.Skip()
		}
		cmd := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
		count := cmd.Counter("verbose", 0, "").Short("v").Value()
		cmd.String("host", "", "").Alias("address")
		child := cmd.Command("serve", "")
		port := child.Int("port", 80, "").Short("p").Value()
		child.DynamicGroup("server").String("addr", "", "")
		_ = cmd.Parse(fuzzArgs(input))
		if err := cmd.Parse([]string{"serve", "-vp81"}); err != nil || *count != 1 || *port != 81 || cmd.SelectedCommand() != child {
			t.Fatalf("unexpected state after reparse: count=%d port=%d err=%v", *count, *port, err)
		}
	})
}
