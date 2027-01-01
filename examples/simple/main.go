package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main reads a name, an explicit boolean and a repeatable counter.
func main() {
	fs := tinyflags.NewFlagSet("simple", tinyflags.ContinueOnError)
	fs.NoPositional()

	name := fs.String("name", "world", "Who to greet").Value()
	silent := fs.Bool("silent", false, "Suppress the greeting").Strict().Value()
	verbose := fs.Counter("verbose", 0, "Increase verbosity").Short("v").Value()

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *verbose > 0 {
		fmt.Println("verbosity:", *verbose)
	}
	if !*silent {
		fmt.Printf("Hello, %s!\n", *name)
	}
}
