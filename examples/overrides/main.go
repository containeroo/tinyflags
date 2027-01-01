package main

import (
	"fmt"
	"maps"
	"os"

	"github.com/containeroo/tinyflags"
)

// main applies only explicitly supplied values to an existing configuration.
func main() {
	fs := tinyflags.NewFlagSet("overrides", tinyflags.ContinueOnError)
	fs.NoPositional()

	fs.String("host", "localhost", "Server host")
	fs.Int("port", 8080, "Listen port").Short("p")

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	config := map[string]any{"host": "db.internal", "port": 5432}
	maps.Copy(config, fs.Overrides().Values())
	fmt.Printf("%s:%d\n", config["host"], config["port"])
}
