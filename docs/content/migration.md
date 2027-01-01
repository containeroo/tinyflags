# Migration guide

## v0.20.0

[Release notes](https://github.com/containeroo/tinyflags/releases/tag/v0.20.0) · [Changes since v0.19.0](https://github.com/containeroo/tinyflags/compare/v0.19.0...v0.20.0)

### Breaking API changes

| Previous API                                                                           | Replacement                                                          |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `tinyflags.Runnable`                                                                   | `tinyflags.Runner`                                                   |
| `cmd.ParseRunnable(args)`                                                              | `cmd.ParseRunner(args)`                                              |
| Reassigning `IsHelpRequested`, `IsVersionRequested`, `RequestHelp` or `RequestVersion` | Call the functions directly. Put custom behavior in a local wrapper. |

Calls to the four helper functions still compile. Only code that reassigns them needs to change.

### Behavior changes

- Dynamic `Requires` checks each instance separately. If `cert` requires `key`, supplying `--server.b.key` cannot satisfy `--server.a.cert`.
- A command with help disabled no longer intercepts a user-defined `--help` option.
- If several required flags are missing, the first one registered is reported first.
- `Run` copies top-level slices and maps when it builds a runner. Nested references remain shared.

### Optional handler migration

Existing `Run` and `BuildCommand` registrations still work. A handler with the signature `func(context.Context) error` and no bound arguments can move from `cmd.Run(handler)` to `cmd.RunFunc(handler)`. Run it before the next parse of that command tree. To retain a configuration across parses, use [Build](commands.md#keeping-a-runner-across-parses) and copy the values you need.
