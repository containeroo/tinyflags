# Help and API reference

## Go API

For the complete exported API and signatures, see [pkg.go.dev](https://pkg.go.dev/github.com/containeroo/tinyflags).

## Configuring help

```go
fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
fs.EnvPrefix("APP")
fs.Int("port", 8080, "Listen port").Short("p")
fs.Version("v1.2.3")
```

## Help output

These registrations produce the following output for `--help`.

```text
Usage: app [flags]
Flags:
    -p, --port PORT  Listen port (default: 8080) (env: APP_PORT)
    -h, --help       Show help
        --version    Show version
```

Use `Section` and `SectionOrder` to group options. `HideEnvs` hides all environment keys from help. `HideEnv` hides one. Neither disables environment lookup.

## FlagSet core and help configuration

| Method                                                            | Description                                                                                                      |
| :---------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------------------- |
| `NewFlagSet(name string, mode ErrorHandling)`                     | Create a new flag set (e.g. `ExitOnError`, `ContinueOnError`).                                                   |
| `EnvPrefix(prefix string)`                                        | Set the prefix for derived keys. Use `MYAPP` for `MYAPP_PORT`.                                                   |
| `SetEnvKeyFunc`                                                   | Set a function to derive env keys from prefix+flag name.                                                         |
| `EnvKeyForFlag`                                                   | Derive the env key for a flag.                                                                                   |
| `NewReplacerEnvKeyFunc`                                           | Build an `EnvKeyFunc` that applies the given replacer.                                                           |
| `Version(version string)`                                         | Return this string in a version request for `--version`.                                                         |
| `Help()`                                                          | Access grouped helpers for title/authors/description/note/help text.                                             |
| `Layout()`                                                        | Access grouped helpers for usage/indent/width/note layout.                                                       |
| `BeforeParse(fn func([]string) ([]string, error))`                | Mutate arguments before parsing (e.g., expand @files).                                                           |
| `OnUnknownFlag(fn func(name string) error)`                       | Handle or ignore unknown flags instead of failing.                                                               |
| `VersionText(text string)`                                        | Override the `--version` text. Default: `"Show version"`.                                                        |
| `HelpText(text string)`                                           | Override the `--help` text. Default: `"Show help"`.                                                              |
| `DisableHelp()` / `DisableVersion()`                              | Remove `--help` or `--version`.                                                                                  |
| `Usage func()`                                                    | Optional custom usage function on `FlagSet` that replaces the default renderer.                                  |
| `Title(text string)`                                              | Override the "Usage:" title heading.                                                                             |
| `Authors(text string)`                                            | Add an `Authors:` section to help output.                                                                        |
| `Description(text string)`                                        | Add a free-form description block under the title.                                                               |
| `Note(text string)`                                               | Add a footer note under the flags listing.                                                                       |
| `SetOneOfGroupVerbose(bool)`                                      | Toggle detailed OneOfGroup errors with conflicting flags.                                                        |
| `SetOutput(w io.Writer)` / `Output()`                             | Redirect or retrieve where help/version is written.                                                              |
| `PrintUsage(w, mode)`                                             | Print the `Usage:` line.                                                                                         |
| `PrintTitle(w)`                                                   | Print the title.                                                                                                 |
| `PrintAuthors(w)`                                                 | Print authors section.                                                                                           |
| `PrintDescription(w,indent,width)`                                | Print the description block.                                                                                     |
| `PrintNotes(w,indent,width)`                                      | Print footer notes.                                                                                              |
| `PrintStaticDefaults(w,indent,startCol,width)`                    | Print static flags help.                                                                                         |
| `PrintDynamicDefaults(w,indent,startCol,width)`                   | Print dynamic flags help.                                                                                        |
| `MinPositional(n int)`                                            | Enforce at least `n` positional arguments.                                                                       |
| `ExactPositional(n int)`                                          | Enforce exactly `n` positional arguments.                                                                        |
| `MaxPositional(n int)`                                            | Enforce at most `n` positional arguments.                                                                        |
| `NoPositional()`                                                  | Reject all positional arguments.                                                                                 |
| `DashDashIndex() (int, bool)`                                     | Report the positional index of the literal tail before finalization and whether `--` was seen.                   |
| `RequirePositional(n int)`                                        | Deprecated compatibility alias for `MinPositional(n)`.                                                           |
| `SetPositionalValidate(func(string) error)`                       | Validate each positional argument.                                                                               |
| `SetPositionalFinalize(func(string) string)`                      | Transform each positional argument.                                                                              |
| `SetPositionalValidateAll(func([]string) error)`                  | Validate the entire positional slice after per-argument finalization.                                            |
| `SetPositionalFinalizeAll(func([]string) ([]string, error))`      | Replace the entire positional slice or return an error.                                                          |
| `Args() []string` / `Arg(i int) (string, bool)`                   | Access leftover positional args safely.                                                                          |
| `Overrides() Overrides`                                           | Return explicit args/env overrides with both reporting values and origins (dynamic keys: `group.id.flag`).       |
| `Overrides.Values() map[string]any`                               | Project only the masked reporting values from an `Overrides` map.                                                |
| `Overrides.Origins() map[string]ValueOrigin`                      | Project only the exact origins from an `Overrides` map.                                                          |
| `Origin(name) ValueOrigin`                                        | Return the exact winning flag spelling or environment key for the effective value.                               |
| `MaskFirstLast(value any) any`                                    | Helper mask that keeps first/last character (strings, `[]string`).                                               |
| `MaskFirstLastLimit(limit int) func(any) any`                     | Returns a helper mask that keeps the first/last character and limits masked output length (strings, `[]string`). |
| `MaskPostgresURL(value any) any`                                  | Helper mask for `postgres://user:pass@host/db` credentials.                                                      |
| `AddOneOfGroup(name string, group *tinyflags.OneOfGroup)`         | Register a pre-built mutual-exclusion group.                                                                     |
| `AddAllOrNoneGroup(name string, group *tinyflags.AllOrNoneGroup)` | Register a pre-built require-together group.                                                                     |

## Helpers and exported utilities

- `FirstChanged[T](defaultValue, flags...)` — returns the value of the first changed flag (by order) plus whether any flag was set.
- `IsHelpRequested(err)` / `IsVersionRequested(err)` — detect help/version parse exits.
- `IsCommandRequired(err)` — detect missing required subcommand errors, even when wrapped with usage help.
- `HelpText(err)` — extract rendered help text from usage-bearing parse errors.
- `RequestHelp(msg)` / `RequestVersion(msg)` — trigger help/version errors manually.
- `Flag[T]` — minimal interface implemented by flag handles (`Changed() bool`, `Value() *T`).
- `Override` / `Overrides` — one reporting value together with its `ValueOrigin`, and the map of all explicit overrides.
- `ValueOrigin` — exact provenance (`Source` plus the winning flag or environment key); its `String()` method returns labels such as `Flag · -p` and `Environment · APP_HOST`.
- `ValueSourceDefault` / `ValueSourceFlag` / `ValueSourceEnvironment` — source kinds stored in `ValueOrigin.Source`.

See the [validator reference](validators.md) for numeric bounds, string lengths and collection checks.
