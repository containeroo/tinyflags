package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main shows which input supplied the port.
func main() {
	fs := tinyflags.NewFlagSet("environment", tinyflags.ContinueOnError)
	fs.NoPositional()

	fs.EnvPrefix("APP")
	port := fs.Int("port", 8080, "Listen port").Short("p").Value()

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%d (%s)\n", *port, fs.Origin("port"))
}
