package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main combines repeated lists and rejects duplicate labels.
func main() {
	fs := tinyflags.NewFlagSet("slices", tinyflags.ContinueOnError)
	fs.NoPositional()

	tags := fs.StringSlice("tag", nil, "Labels").Delimiter(",").TrimSpace().ValidateAll(tinyflags.Unique[string]()).Value()

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(*tags)
}
