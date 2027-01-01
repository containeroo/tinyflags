package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main accepts a Unix socket or a host and port pair.
func main() {
	fs := tinyflags.NewFlagSet("groups", tinyflags.ContinueOnError)
	fs.NoPositional()

	host := fs.String("host", "", "Server host").AllOrNone("tcp").Value()
	port := fs.Int("port", 0, "Server port").AllOrNone("tcp").Value()
	socket := fs.String("socket", "", "Unix socket").OneOfGroup("endpoint")
	fs.GetOneOfGroup("endpoint").Required()
	fs.AttachGroupToOneOf("endpoint", "tcp")

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if socket.Changed() {
		fmt.Println(*socket.Value())
		return
	}
	fmt.Printf("%s:%d\n", *host, *port)
}
