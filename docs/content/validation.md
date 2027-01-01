# Validation and finalization

## Choosing a check

| Requirement                                     | Method                   | Example                                       |
| ----------------------------------------------- | ------------------------ | --------------------------------------------- |
| The caller must supply a value                  | `Required()`             | `--count=0` counts as supplied                |
| Reject an explicit zero or empty value          | `NotEmpty()`             | Reject `--count=0`                            |
| Reject empty or whitespace-only strings         | `NotBlank()`             | Reject `--name=" "`                           |
| Require a value only in some modes              | `RequiredIf(fn)`         | Require a certificate when TLS is enabled     |
| Require another option when this one is present | `Requires("key")`        | Require a private key alongside a certificate |
| Reject an incompatible option                   | `ConflictsWith("plain")` | Reject `--tls --plain`                        |

Environment values count as explicit input. Defaults do not. See [static dependencies](flags.md#static-aliases-and-dependencies) for a complete registration example.

## Per-flag validation and finalization

`Validate` checks a parsed value before `Finalize` transforms it. For example, validate a directory name before cleaning its path.

```go
dir := fs.String("dir", "./data/", "Data directory").
    Validate(tinyflags.NotBlank()).
    Finalize(filepath.Clean).
    FinalizeDefaultValue().
    Value()
```

Without `FinalizeDefaultValue`, the default stays `./data/`. With it, the default becomes `data` and the origin remains `Default`. This option does not validate defaults.

## Cross-flag validation

Use `fs.Validate` for relationships between values. The callbacks run in registration order after positional finalization. The first error stops validation.

```go
min := fs.Int("min", 1, "Minimum workers").Value()
max := fs.Int("max", 8, "Maximum workers").Value()

fs.Validate(func() error {
    if *min > *max {
        return fmt.Errorf("--min cannot exceed --max")
    }
    return nil
})
```

## Collection hooks for slice flags

All static and dynamic slice builders support `ValidateAll(func([]T) error)` and `FinalizeAll(func([]T) ([]T, error))` alongside their element-level hooks. The collection hooks run once after CLI arguments and environment values have been loaded and default element finalization has run. Repeated flags are accumulated before collection validation and finalization.

```go
names := fs.StringSlice("name", nil, "Names").
    FinalizeAll(func(values []string) ([]string, error) {
        slices.Sort(values)
        return slices.Compact(values), nil
    }).Value()
```

For example, `--name=b,a --name=b` produces `[]string{"a", "b"}`.

Use `AllowEmpty()` to permit empty input elements before collection processing. To interpret a single empty element as clearing the slice, use:

```go
fs.StringSliceVar(&groups, "admin-groups", nil, "Administrator groups").
    AllowEmpty().
    FinalizeAll(func(values []string) ([]string, error) {
        if len(values) == 1 && values[0] == "" {
            return nil, nil
        }
        return values, nil
    })
```

An explicitly supplied slice remains changed even when the finalizer returns nil. `Required()` checks presence and `NotEmpty()` checks the finalized value. Overrides and origins report the finalized value and original input source.

Collection validators and finalizers receive shallow copies (pointer elements still refer to their original objects). Validation runs before finalization; callback errors abort parsing and identify the flag. A failed callback does not publish a transformed slice for that flag or dynamic instance. Passing nil removes a hook; registering it again replaces the previous callback.

Untouched static defaults skip collection hooks unless `FinalizeDefaultValue()` is enabled. With it enabled, both collection hooks run after element default finalization. Dynamic slices apply non-ID hooks once to their shared default when enabled; ID-aware callbacks run only for explicitly supplied instances. When both regular and ID-aware hooks exist, the order is regular validation, ID-aware validation, regular finalization, ID-aware finalization.

Help/version requests skip collection hooks. Empty environment variables retain their existing unset semantics; nonempty environment inputs use the same collection lifecycle as CLI input.

## Collection validators

See [collection validators](validators.md#collection-validators) for uniqueness and item-count constraints.
