package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main prints a redacted token and its source.
func main() {
	fs := tinyflags.NewFlagSet("secrets", tinyflags.ContinueOnError)
	fs.NoPositional()

	token := fs.Secret("token", tinyflags.Secret{}, "API token").Env("APP_TOKEN").Required().NotBlank().Value()

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("token=%s (%s)\n", *token, fs.Origin("token"))
}
