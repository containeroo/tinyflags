package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main reads a separate address and port list for each service.
func main() {
	fs := tinyflags.NewFlagSet("dynamic", tinyflags.ContinueOnError)
	fs.NoPositional()

	svc := fs.DynamicGroup("svc")
	addr := svc.String("addr", "", "Service address")
	addr.Required()
	ports := svc.IntSlice("port", nil, "Service ports").Validate(tinyflags.Between(1, 65535))

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, id := range svc.Instances() {
		values, _ := ports.Get(id)
		fmt.Printf("%s: %s %v\n", id, addr.MustGet(id), values)
	}
}
