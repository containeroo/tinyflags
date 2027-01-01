# Commands

Use `RequireCommand` when the root has no action of its own. A missing command returns a `CommandRequired` error with help for that command.

```go
app := tinyflags.NewCommand("app", tinyflags.ContinueOnError).RequireCommand()
app.Command("serve", "Run the server")

if err := app.Parse(os.Args[1:]); err != nil {
    if tinyflags.IsHelpRequested(err) || tinyflags.IsVersionRequested(err) {
        fmt.Println(err)
        return nil
    }
    if help, ok := tinyflags.HelpText(err); ok {
        return fmt.Errorf("%w\n%s", err, help)
    }
    return err
}
```

## Local and inherited flags

```go
app := tinyflags.NewCommand("app", tinyflags.ContinueOnError)
verbose := app.Globals().Bool("verbose", false, "Verbose logging").Value()
serve := app.Command("serve", "Run a server")
port := serve.Int("port", 8080, "Listen port").Value()
```

For `app --verbose serve --port=9090`, `verbose` and `port` are bound to their respective scopes. Use `SelectedCommand()` after parsing to identify the selected command. Nested command scopes can register their own persistent flags with `Globals()`.

## Nested commands

A child inherits the nearest configured `EnvPrefix`, even if you set it after registering the child. Use `child.EnvPrefix("SERVER")` to replace it or `child.EnvPrefix("")` to stop automatic lookup. An explicit `Env("KEY")` still works. Inherited globals keep the prefix of the flag set that owns them.

Try the [nested command example](examples.md#nested-commands) to see how `cluster node drain` resolves a cluster-wide region and a local node name.

## Positional argument hooks

Commands inherit the `FlagSet` positional hooks, including `SetPositionalValidateAll` and `SetPositionalFinalizeAll`. Each participating flag set processes its own positional slice. See [Parsing and positional arguments](parsing.md) for the execution order and an IP-address deduplication example.

## Typed execution

Use `RunFunc` when the command runs immediately after parsing. Read flag pointers inside the handler. The next `Command.Parse` or `ParseRunner` on the same tree expires the previous handler, even if that parse fails.

```go
app := tinyflags.NewCommand("app", tinyflags.ContinueOnError).RequireCommand()
serve := app.Command("serve", "Run the server").NoPositional()
port := serve.Int("port", 8080, "Listen port").Value()

serve.RunFunc(func(ctx context.Context) error {
    fmt.Println(*port)
    return ctx.Err()
})

runner, err := app.ParseRunner(os.Args[1:])
if err != nil {
    return err
}
return runner.Run(ctx)
```

See the [typed commands example](https://github.com/containeroo/tinyflags/tree/main/examples/typed-commands) for a complete factory that copies positional arguments.

## Choosing a handler

| Method         | When to use it                                                                                              |
| -------------- | ----------------------------------------------------------------------------------------------------------- |
| `RunFunc`      | Run immediately and read bound values in a typed function.                                                  |
| `Build`        | Copy configuration into a runner you can keep across parses.                                                |
| `Run`          | Bind flag pointers to the parameters of an existing function. Reflection checks the bindings at parse time. |
| `BuildCommand` | Adapt an existing factory that returns a concrete runner, with or without an error.                         |

## Command API

| Method                                                         | Description                                                                           |
| :------------------------------------------------------------- | :------------------------------------------------------------------------------------ |
| `NewCommand(name string, mode ErrorHandling)`                  | Create a root command tree.                                                           |
| `Command(name, summary string)`                                | Register a child command.                                                             |
| `Globals()`                                                    | Access persistent flags inherited by that subtree.                                    |
| `RequireCommand()`                                             | Return an error if this command is selected without a child command.                  |
| `MinPositional(n)` / `ExactPositional(n)` / `MaxPositional(n)` | Configure positional argument counts and return the command for fluent chaining.      |
| `NoPositional()`                                               | Reject all positional arguments and return the command for fluent chaining.           |
| `RequirePositional(n)`                                         | Deprecated fluent compatibility alias for `MinPositional(n)`.                         |
| `HelpText()`                                                   | Return rendered help for the selected command when available, otherwise the receiver. |
| `WriteHelp(w io.Writer)`                                       | Write rendered help for the selected command when available, otherwise the receiver.  |
| `Parse(args)`                                                  | Parse flags and select the active command.                                            |
| `SelectedCommand()`                                            | Return the selected leaf command from the last parse.                                 |
| `ParseRunner(args)`                                            | Parse and build the selected runner.                                                  |

## Keeping a runner across parses

Use `Build` when you need to keep several configurations. Copy values in the factory. The example assumes that `server` implements `Run(context.Context) error`.

```go
serve.Build(func() (tinyflags.Runner, error) {
    return &server{port: *port}, nil
})
```

A factory owns its snapshot. Clone slices and maps if later changes must stay private. The reflective `Run` adapter copies the top level of slice and map bindings when it builds the runner. Nested references remain shared.
