# Migration guide

## Updating existing applications

| Previous API                                                                           | Replacement                                                          |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `tinyflags.Runnable`                                                                   | `tinyflags.Runner`                                                   |
| `cmd.ParseRunnable(args)`                                                              | `cmd.ParseRunner(args)`                                              |
| Reassigning `IsHelpRequested`, `IsVersionRequested`, `RequestHelp` or `RequestVersion` | Call the functions directly. Put custom behavior in a local wrapper. |

Existing `Run` and `BuildCommand` registrations still work. Use [typed execution](commands.md#typed-execution) for new commands. A `RunFunc` runner expires when the tree is parsed again. Use `Build` to keep a snapshot.

Check dynamic fields that declare `Requires`. Each instance now needs its own dependency. Disabled command help no longer intercepts user-defined flags. If several required flags are missing, the first registered one is reported first.
