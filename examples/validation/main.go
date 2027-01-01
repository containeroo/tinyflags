package main

import (
	"fmt"
	"os"

	"github.com/containeroo/tinyflags"
)

// main checks a port range and requires a certificate for TLS.
func main() {
	fs := tinyflags.NewFlagSet("validation", tinyflags.ContinueOnError)
	fs.NoPositional()

	port := fs.Int("port", 8080, "Listen port").Validate(tinyflags.Between(1, 65535)).Value()
	tls := fs.Bool("tls", false, "Enable TLS").ConflictsWith("plain").Value()
	fs.Bool("plain", false, "Use plain HTTP")
	fs.String("cert", "", "Certificate file").RequiredIf(func() bool { return *tls }).NotBlank().Requires("key")
	fs.String("key", "", "Private key file").NotBlank().Requires("cert")

	if err := fs.Parse(os.Args[1:]); err != nil {
		if tinyflags.IsHelpRequested(err) {
			fmt.Print(err)
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("port=%d tls=%t\n", *port, *tls)
}
