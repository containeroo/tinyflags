# Architecture

Register flags on a `FlagSet` for a single command. Use a `Command` tree when the same argument can belong to different scopes. Both paths use the same parser.

## From declaration to execution

```mermaid
flowchart TD
    Command[Command.Parse] --> Route[Route tokens by scope]
    Route --> Set[FlagSet.Parse]
    Set --> Args[internal/argparse]
    Args --> Request{Help or version?}
    Request -->|Yes| Return[Return request]
    Request -->|No| Env[Load environment values]
    Env --> Validate[Finalize and validate]
```

This diagram shows the successful flag set path. A command can also intercept help or version during routing. A standalone flag set starts at `FlagSet.Parse`. After all selected scopes succeed, `ParseRunner` calls the selected factory. The application decides when to call `Run(ctx)`.

## Code ownership

| Change                   | Start here                                                                                                                                              |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Add a builder method     | `internal/builder` attaches metadata to `core.BaseFlag`. The scalar, slice and dynamic packages own conversion and storage.                             |
| Change option syntax     | `internal/argparse/token.go` supplies shared rules for command routing and parsing. Test both paths.                                                    |
| Resolve aliases or scope | `command_parse.go` selects a flag set. `internal/engine/registry.go` maps each spelling to its flag. Only the canonical flag enters registration order. |
| Change validation order  | `internal/engine/parser.go` schedules checks. `internal/validate` implements constraints. See the [parsing lifecycle](parsing.md#parsing-lifecycle).    |
| Change help              | `internal/help` formats flag metadata. `command_help.go` adds subcommands. Compare the output with the golden files in `tests/testdata`.                |
| Adapt a handler          | `command_runner.go` binds arguments and builds the selected runner. See [handler lifetimes](commands.md#choosing-a-handler).                            |

## A routed argument

For `app serve -vp9090`, suppose the root owns a verbosity counter `-v` and `serve` owns an integer port `-p`. Routing sends `-v` to the root and `-p9090` to the child. The child records `-p` as the origin of `port`. A later environment lookup skips that flag because it already has a value.
