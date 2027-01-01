# tinyflags

Parse command-line flags and environment variables in Go 1.25 or later. The library has no third-party runtime dependencies.

```go
fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
fs.EnvPrefix("APP")
port := fs.Int("port", 8080, "Listen port").
    Short("p").
    Validate(tinyflags.Between(1, 65535)).
    Value()
```

After `fs.Parse(args)` succeeds, `*port` holds an `int`. With `APP_PORT=9090` and `-p 9000`, the result is `9000`. Call `fs.Origin("port")` to find out which input won.

[Run the complete program](getting-started.md) or [browse the examples](examples.md).

## Common tasks

| Task                                                                     | Guide                                                     |
| ------------------------------------------------------------------------ | --------------------------------------------------------- |
| Bind flags to a configuration struct                                     | [Flags and types](flags.md#binding-to-existing-variables) |
| Keep old environment keys working during a rename                        | [Environment precedence](environment.md#precedence)       |
| Apply only values the user supplied                                      | [Overrides and origins](overrides.md)                     |
| Keep credentials out of help and logs                                    | [Secret flags](secrets.md)                                |
| Configure several services with `--svc.api.port` and `--svc.worker.port` | [Dynamic flags](dynamic-flags.md)                         |
| Run a subcommand with a context                                          | [Typed execution](commands.md#typed-execution)            |

Upgrading from v0.19.0? Read the [v0.20.0 migration guide](migration.md) before changing your dependency.
