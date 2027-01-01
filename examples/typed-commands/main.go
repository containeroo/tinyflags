package main

import (
	"context"
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// delivery owns a snapshot of the selected queue and file names.
type delivery struct {
	queue string   // Destination queue.
	files []string // Files in submission order.
}

// Run prints the plan unless the caller has canceled it.
func (d delivery) Run(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fmt.Printf("%s: %v\n", d.queue, d.files)
	return nil
}

// main captures the parsed arguments before running the command.
func main() {
	app := tinyflags.NewCommand("app", tinyflags.ContinueOnError).RequireCommand()
	send := app.Command("send", "Print a delivery plan").MinPositional(1)
	queue := send.String("queue", "default", "Destination queue").Value()
	send.Build(func() (tinyflags.Runner, error) {
		return delivery{queue: *queue, files: append([]string(nil), send.Args()...)}, nil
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
