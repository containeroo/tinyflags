# Getting started

Install Go 1.25 or later. In an empty directory, initialize a module and install tinyflags. Skip the first command if you already have a module.

```sh
go mod init example.com/app
go get github.com/containeroo/tinyflags
```

## Read a port

Save this as `main.go`. The builder returns a pointer because parsing happens after registration. Read `*port` after `Parse` succeeds.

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

## Try each input

```sh
go run .
APP_PORT=9090 go run .
APP_PORT=9090 go run . -p 9000
go run . --help
```

The first three commands print `8080`, `9090` and `9000`. The last prints help and exits successfully. Try `go run . --port=70000` to see a validation error.

`NoPositional` rejects extra arguments. Remove it if your application accepts file names or other [positional arguments](parsing.md).

## Add a version

Register `fs.Version("v1.2.3")` before parsing. Handle `--version` alongside help so both requests exit successfully.

```go
if tinyflags.IsHelpRequested(err) || tinyflags.IsVersionRequested(err) {
    fmt.Println(err)
    return
}
```

Next, [bind a struct](flags.md#binding-to-existing-variables) or [register a subcommand](commands.md).
