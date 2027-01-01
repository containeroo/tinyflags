# Slice flags

```go
tags := fs.StringSlice("tag", nil, "Tags").TrimSpace().Value()
```

`--tag=api,web --tag=worker` produces `[]string{"api", "web", "worker"}`. Use `Delimiter(";")` for a different separator, or `NoSplit()` to keep each occurrence intact.

String slices preserve whitespace by default. Call `TrimSpace()` to trim each item or `PreserveSpace()` to keep spaces on typed slices. `AllowEmpty()` permits empty items such as the middle entry in `a,,b`.

## Typed enum slices

Use `tinyflags.EnumSlice` or `tinyflags.EnumSliceVar` to bind a list of defined string or integer enum values. Both enforce the supplied choices per element, use the configured slice delimiter, trim whitespace by default, and support the usual slice builder methods and collection hooks.

```go
type Role string
const (
    Server Role = "server"
    Worker Role = "worker"
)
roles := tinyflags.EnumSlice(fs, "roles", []Role{Server, Worker}, "Roles", Server, Worker).Value()
```

`--roles=server,worker` and repeated `--roles` flags both produce typed `[]Role` values. Use `EnumSliceVar` to bind an existing field directly.

Use [collection hooks](validation.md#collection-hooks-for-slice-flags) to validate the entire slice and [collection validators](validators.md#collection-validators) to enforce uniqueness or item counts.
