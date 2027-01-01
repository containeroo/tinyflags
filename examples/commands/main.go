package main

import (
	"context"
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main runs a subcommand that reads a global flag and a local flag.
func main() {
	app := tinyflags.NewCommand("app", tinyflags.ContinueOnError).RequireCommand()
	prefix := app.Globals().String("prefix", "Hello", "Greeting").Value()
	greet := app.Command("greet", "Print a greeting").NoPositional()
	name := greet.String("name", "world", "Who to greet").Value()
	greet.RunFunc(func(context.Context) error {
		fmt.Printf("%s, %s!\n", *prefix, *name)
		return nil
	})

	runner, err := app.ParseRunner(os.Args[1:])
	if err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := runner.Run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
