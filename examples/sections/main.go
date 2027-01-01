package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/containeroo/tinyflags"
)

// main groups options in help and normalizes the default directory.
func main() {
	fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
	fs.SectionOrder("General", "Network")
	dir := fs.String("dir", "./data/", "Data directory").Section("General").
		Finalize(filepath.Clean).FinalizeDefaultValue().Value()
	port := fs.Int("port", 8080, "Listen port").Section("Network").Value()

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%s on port %d\n", *dir, *port)
}
