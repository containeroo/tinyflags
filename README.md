# tinyflags

[![Go version](https://img.shields.io/github/go-mod/go-version/containeroo/tinyflags)](go.mod)
[![Latest release](https://img.shields.io/github/v/release/containeroo/tinyflags)](https://github.com/containeroo/tinyflags/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/containeroo/tinyflags.svg)](https://pkg.go.dev/github.com/containeroo/tinyflags)
[![Documentation](https://img.shields.io/badge/docs-tinyflags-blue)](https://containeroo.github.io/tinyflags/)

tinyflags parses command-line flags and environment variables in Go. It supports typed values, validation, subcommands and dynamic flag groups without third-party runtime dependencies.

## Getting started

Use Go 1.25 or later. In a Go module, run

```sh
go get github.com/containeroo/tinyflags
```

Save this program as `main.go`. The port defaults to 8080. The `APP_PORT` environment variable overrides the default, and `--port` or `-p` overrides both.

```go
package main

import (
    "fmt"
    "os"

    "github.com/containeroo/tinyflags"
)

func main() {
    fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
    fs.EnvPrefix("APP")
    fs.NoPositional()

    port := fs.Int("port", 8080, "Listen port").
        Short("p").
        Validate(tinyflags.Between(1, 65535)).Value()

    if err := fs.Parse(os.Args[1:]); err != nil {
        if tinyflags.IsHelpRequested(err) {
            fmt.Print(err)
            return
        }
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }

    fmt.Println(*port)
}
```

```sh
go run .
APP_PORT=9090 go run .
APP_PORT=9090 go run . -p 9000
```

These commands print `8080`, `9090` and `9000`. Run `go run . --help` to see the generated usage.

```text
Usage: app [flags]
Flags:
    -p, --port PORT  Listen port (default: 8080) (env: APP_PORT)
    -h, --help       Show help
```

## Subcommands

Register a handler with `RunFunc` and read the flags when it runs.

```go
app := tinyflags.NewCommand("app", tinyflags.ContinueOnError).RequireCommand()
greet := app.Command("greet", "Print a greeting").NoPositional()
name := greet.String("name", "world", "Who to greet").Value()

greet.RunFunc(func(context.Context) error {
    fmt.Printf("Hello, %s!\n", *name)
    return nil
})
```

`ParseRunner` selects the command and returns its runner. See the [complete example](examples/commands/main.go) for parsing, help and execution.

## Documentation

- [Getting started](https://containeroo.github.io/tinyflags/getting-started/)
- [Commands](https://containeroo.github.io/tinyflags/commands/) and [dynamic flags](https://containeroo.github.io/tinyflags/dynamic-flags/)
- [Validation](https://containeroo.github.io/tinyflags/validation/) and [secret flags](https://containeroo.github.io/tinyflags/secrets/)
- [Runnable examples](docs/content/examples.md) and [Go API](https://pkg.go.dev/github.com/containeroo/tinyflags)
- [Breaking changes in v0.20.0](docs/content/migration.md)

## License

[Apache License 2.0](LICENSE)
