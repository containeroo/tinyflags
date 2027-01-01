# Flags and types

## Supported types

| Type                 | Scalar constructors                      | Slice constructors                  |
| -------------------- | ---------------------------------------- | ----------------------------------- |
| `bool`               | `Bool`, `BoolVar`                        | —                                   |
| `int`                | `Int`, `IntVar`                          | `IntSlice`, `IntSliceVar`           |
| `int32`              | `Int32`, `Int32Var`                      | `Int32Slice`, `Int32SliceVar`       |
| `int64`              | `Int64`, `Int64Var`                      | `Int64Slice`, `Int64SliceVar`       |
| `float32`            | `Float32`, `Float32Var`                  | `Float32Slice`, `Float32SliceVar`   |
| `float64`            | `Float64`, `Float64Var`                  | `Float64Slice`, `Float64SliceVar`   |
| `string`             | `String`, `StringVar`, `Enum`, `EnumVar` | `StringSlice`, `StringSliceVar`     |
| `tinyflags.Secret`   | `Secret`, `SecretVar`                    | —                                   |
| Counter (`int`)      | `Counter`, `CounterVar`                  | —                                   |
| `time.Duration`      | `Duration`, `DurationVar`                | `DurationSlice`, `DurationSliceVar` |
| `time.Time`          | `Time`, `TimeVar`                        | `TimeSlice`, `TimeSliceVar`         |
| Byte size (`uint64`) | `Bytes`, `BytesVar`                      | `BytesSlice`, `BytesSliceVar`       |
| `net.IP`             | `IP`, `IPVar`                            | `IPSlice`, `IPSliceVar`             |
| `net.IPMask`         | `IPMask`, `IPv4MaskVar`                  | `IPMaskSlice`, `IPMaskSliceVar`     |
| `*net.TCPAddr`       | `TCPAddr`, `TCPAddrVar`                  | `TCPAddrSlice`, `TCPAddrSliceVar`   |
| `*url.URL`           | `URL`, `URLVar`                          | `URLSlice`, `URLSliceVar`           |
| `*os.File`           | `File`, `FileVar`                        | `FileSlice`, `FileSliceVar`         |

Slice flags accept repeated use or custom-delimited strings. Byte-size flags accept raw bytes, SI units such as `32MB`, and IEC units such as `32MiB`.

## Common flag-builder methods

| Method                      | Applies to    | Description                                                                                                |
| :-------------------------- | :------------ | :--------------------------------------------------------------------------------------------------------- |
| `Alias(name)`               | static only   | Accept another long name for the same flag.                                                                |
| `EnvAliases(keys...)`       | static only   | Try fallback keys after the primary key.                                                                   |
| `RequiredIf(condition)`     | static only   | Require a value when the predicate returns true.                                                           |
| `ConflictsWith(names...)`   | static only   | Reject options supplied together.                                                                          |
| `Short(s string)`           | static only   | One-letter alias (`-p`). Must be exactly one rune (panics otherwise).                                      |
| `Required()`                | all flags     | Mark the flag as required; parser errors if unset.                                                         |
| `NotEmpty()`                | all flags     | Reject an explicitly set empty/zero value; combine with `Required()` to require both presence and content. |
| `NotBlank()`                | string values | Reject explicitly set empty or whitespace-only strings.                                                    |
| `HideRequired()`            | all flags     | Hide the "(Required)" suffix from help.                                                                    |
| `Hidden()`                  | all flags     | Omit this flag from generated help output.                                                                 |
| `Deprecated(reason string)` | all flags     | Show `(deprecated: reason)` in help. Parsing still accepts the flag.                                       |
| `OneOfGroup(group string)`  | all flags     | Assign to a named mutual-exclusion group. Parsing errors if more than one in group set.                    |
| `HelpOneOfGroups(names...)` | all flags     | Override which one-of groups for this flag are shown in help output.                                       |
| `AllOrNone(group string)`   | all flags     | Assign to a named require-together group. All or none in group must be set.                                |
| `Env(key string)`           | static only   | Override the environment-variable name (panics if `DisableEnv` already called).                            |
| `HideEnv()`                 | all flags     | Hide the environment-variable name from help output.                                                       |
| `DisableEnv()`              | all flags     | Disable environment lookup for this flag (panics if `Env(...)` already called).                            |
| `Placeholder(text string)`  | all flags     | Customize the `<VALUE>` placeholder in help.                                                               |
| `Allowed(vals ...string)`   | all flags     | Advertise allowed values in help; use `Choices` to enforce them.                                           |
| `HideAllowed()`             | all flags     | Hide the allowed values from help.                                                                         |
| `Requires(names ...string)` | all flags     | Require the listed flags when this flag is set. Dynamic dependencies use the same instance ID.             |
| `HideRequires()`            | all flags     | Hide the “(Requires)” suffix from help.                                                                    |
| `OverriddenValueMaskFn(fn)` | all flags     | Provide a mask function used by `Overrides()` and its `Values()` projection.                               |
| `Value() *T`                | static only   | Return the pointer to the parsed value (after `Parse`).                                                    |

An empty argument such as `--token=` satisfies `Required()`. Chain `NotBlank()` to reject empty and whitespace-only strings.

## Enums and named types

Use `fs.Enum` for a string with a fixed set of choices. Use `tinyflags.Enum` to keep a named string or integer type. For integer constants with human-readable names, map each name with `Choice`.

```go
type Level int
const (
    Info Level = iota
    Debug
)

level := tinyflags.EnumMap(fs, "level", Info, "Log level",
    tinyflags.Choice("info", Info),
    tinyflags.Choice("debug", Debug),
).Value()
```

With `--level=debug`, `*level` is `Debug`. Use [slice flags](slices.md) to accept multiple values.

## Type-specific methods

- `Choices` restricts allowed values. `Allowed` only lists them in help.
- [Validation and finalization](validation.md) covers `Validate`, `Finalize`, `FinalizeDefaultValue` and collection hooks.
- [Slice flags](slices.md) covers delimiters, whitespace and empty values.
- [Dynamic flags](dynamic-flags.md) covers custom parsers and per-instance hooks.

## Binding to existing variables

Use a constructor ending in `Var` to bind a flag to an existing variable or struct field.

```go
var cfg struct {
    Port int
    Host string
}
fs.IntVar(&cfg.Port, "port", 8080, "Listen port")
fs.StringVar(&cfg.Host, "host", "localhost", "Listen host")
```

## Slice flags

See [Slice flags](slices.md) for repeated values, delimiters and enum slices.

## Boolean flags and counters

Use `.Strict()` on a boolean flag to require an explicit value, for example `--silent=true` or `--silent=false`. Ordinary boolean flags accept `--debug` (implicit `true`), `--debug=true`, and `--debug=false`. Explicit values are parsed and validated, and override environment values even when they equal the default. The same syntax applies to dynamic boolean flags. A counter increments each time its flag is supplied.

```go
silent := fs.Bool("silent", false, "Silent mode").Strict().Value()
verbose := fs.Counter("verbose", 0, "Verbosity").Short("v").Value()
```

## Handling toggles with multiple flags

Use a one-of group to reject conflicting switches. A flag named `no-debug` still parses as `true` when present, so invert its value explicitly. `FirstChanged` returns the first changed value in the order you pass the flags. It does not interpret names.

```go
debug := fs.Bool("debug", false, "Enable debug").OneOfGroup("debug")
noDebug := fs.Bool("no-debug", false, "Disable debug").OneOfGroup("debug")
if err := fs.Parse(os.Args[1:]); err != nil {
    return err
}

enabled := *debug.Value()
if noDebug.Changed() {
    enabled = !*noDebug.Value()
}
fmt.Println(enabled)
```

## Secret flags

See [Secret flags](secrets.md) for secret values, validation and custom masks.

## Static aliases and dependencies

```go
tls := fs.Bool("tls", false, "Enable TLS").ConflictsWith("plain").Value()
fs.Bool("plain", false, "Use plain HTTP")
fs.String("cert", "", "Certificate path").
    Alias("certificate").
    RequiredIf(func() bool { return *tls }).
    Requires("key")
fs.String("key", "", "Private key path")
```

`RequiredIf` evaluates the predicate after values have been loaded and finalized. It checks presence. Use `NotBlank` to reject an empty path. `Requires` and `ConflictsWith` take canonical names from the same flag set. They count explicit values, including `--plain=false`. Dynamic fields support `Requires` within the same instance.

Use [environment aliases](environment.md#precedence) to migrate an environment key independently of the CLI spelling.
