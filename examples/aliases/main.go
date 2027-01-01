package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main accepts an old CLI spelling and environment key.
func main() {
	fs := tinyflags.NewFlagSet("aliases", tinyflags.ContinueOnError)
	fs.NoPositional()

	host := fs.String("host", "localhost", "Server host").Alias("address").
		Env("APP_HOST").EnvAliases("OLD_HOST").Value()

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("host=%s (%s)\n", *host, fs.Origin("host"))
}
