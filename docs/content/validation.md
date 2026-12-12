# Validation and finalization

## Cross-flag validation

Flag sets can register multiple cross-flag validators with
`Validate(func() error)`. They run in registration order after command-line
and environment values, defaults, and built-in relationships have been
processed. Parsing stops at the first validation error. Help and version
requests do not run validators.

```go
mode := fs.String("mode", "development", "Runtime mode").Value()
token := fs.String("token", "", "Production token").Value()

fs.Validate(func() error {
    if *mode == "production" && *token == "" {
        return fmt.Errorf("production mode requires --token")
    }
    return nil
})
```

## Per-flag validation and finalization

1. **Validate**
   - After parsing a flag's raw input into `T`, Tinyflags calls your validator:

   ```go
   fs := tinyflags.NewFlagSet("app", tinyflags.ExitOnError)

   count := fs.Int("count", 0, "Number of items").
       Validate(func(n int) error {
           if n < 0 {
               return fmt.Errorf("must be non-negative")
           }
           return nil
       }).
       Value()

   fs.Parse(os.Args[1:])
   fmt.Println("Count:", *count)
   ```

   - If the user does `--count=-5`, they see:

     ```text
     invalid value for --count: must be non-negative
     ```

   - On error, parsing aborts and your message is shown to the user.

   Tinyflags also includes reusable validators for common constraints:

   ```go
   timeout := fs.Duration("timeout", 5*time.Second, "Request timeout").
       Validate(tinyflags.Positive[time.Duration]()).
       Value()

   retries := fs.Int("retries", 3, "Retry count").
       Validate(tinyflags.NonNegative[int]()).
       Value()

   port := fs.Int("port", 8080, "Listen port").
       Validate(tinyflags.Between(1, 65535)).
       Value()

   name := fs.String("name", "app", "Application name").
       Validate(tinyflags.NotBlank()).
       Value()

   sessionSecret := fs.String("oidc-session-secret", "", "OIDC session secret").
       Validate(tinyflags.Optional(tinyflags.MinLength(32))).
       Value()

   encryptionKey := fs.String("encryption-key", "", "Raw encryption key").
       Validate(tinyflags.ExactLength(32)).
       Required().
       Value()
   ```

   `AtLeast` and `AtMost` provide one-sided inclusive bounds. `Between` is inclusive
   and panics when its minimum is greater than its maximum. Numeric validators also
   support named numeric types such as `time.Duration`.

   `MinLength`, `MaxLength`, `ExactLength`, and `LengthBetween` use Go's `len`
   to count bytes, not Unicode characters. For example, `ExactLength(2)` accepts
   `"é"`. All four panic on negative bounds; `LengthBetween` also panics when
   its minimum exceeds its maximum. Zero and equal bounds are valid.

   `Optional` skips the wrapped validator only when the value equals the type's
   zero value, such as `""`, `0`, or `false`. For an optional fixed-length value,
   use `tinyflags.Optional(tinyflags.ExactLength(32))`. An encoded key must be decoded
   and validated separately if the constraint applies to its decoded length.

2. **Finalize**
   - Only after validation succeeds, Tinyflags passes the parsed value through your finalizer:

   ```go
   fs := tinyflags.NewFlagSet("app", tinyflags.ExitOnError)

   name := fs.String("name", "", "User name").
     Finalize(func(s string) string {
             return strings.TrimSpace(s)
             }).
     Value()

   url := fs.URL("url", nil, "URL to use").
     // Ensure the URL ends with a slash
     Finalize(func(u *url.URL) *url.URL {
        // Clone to avoid mutating the original (optional, if needed)
        u2 := *u
        if len(u2.Path) > 0 && u2.Path[len(u2.Path)-1] != '/' {
            u2.Path += "/"
        }
        return &u2
     }).
     Value()


    if err := fs.Parse([]string{"--name=   Alice Smith  ", "--url", "https://containeroo.ch"}); err != nil {
        return err
    }
    fmt.Println("Hello,", *name)
    fmt.Println("Visit:", *url)
   ```

3. **FinalizeDefaultValue**
   - Runs only when a flag is _unset_ (after env parsing), and does not mark it as changed.
   - Uses the flag’s `Finalize(...)` function; slice flags also run their collection hooks as described below.

   ```go
   fs.String("name", " app ", "Name").
       Finalize(strings.TrimSpace).
       FinalizeDefaultValue()
   ```

   - Useful for trimming whitespace, applying normalization, setting derived defaults, etc.

## Collection hooks for slice flags

All static and dynamic slice builders support `ValidateAll(func([]T) error)` and
`FinalizeAll(func([]T) ([]T, error))` alongside their element-level hooks. The
collection hooks run once after CLI arguments and environment values have been
loaded and default element finalization has run. Repeated flags are accumulated
before collection validation and finalization.

```go
names := fs.StringSlice("name", nil, "Names").
    FinalizeAll(func(values []string) ([]string, error) {
        slices.Sort(values)
        return slices.Compact(values), nil
    }).Value()
```

For example, `--name=b,a --name=b` produces `[]string{"a", "b"}`.

Use `AllowEmpty()` to permit empty input elements before collection processing.
To interpret a single empty element as clearing the slice, use:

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

An explicitly supplied slice remains changed even when the finalizer returns nil.
`Required()` checks presence and `NotEmpty()` checks the finalized value.
Overrides and origins report the finalized value and original input source.

Collection validators and finalizers receive shallow copies (pointer elements
still refer to their original objects). Validation runs before finalization;
callback errors abort parsing and identify the flag. A failed callback does not
publish a transformed slice for that flag or dynamic instance. Passing nil
removes a hook; registering it again replaces the previous callback.

Untouched static defaults skip collection hooks unless `FinalizeDefaultValue()`
is enabled. With it enabled, both collection hooks run after element default
finalization. Dynamic slices apply non-ID hooks once to their shared default
when enabled; ID-aware callbacks run only for explicitly supplied instances.
When both regular and ID-aware hooks exist, the order is regular validation,
ID-aware validation, regular finalization, ID-aware finalization.

Help/version requests skip collection hooks. Empty environment variables retain
their existing unset semantics; nonempty environment inputs use the same
collection lifecycle as CLI input.

## Collection validators

Use `Unique`, `MinItems`, `MaxItems`, `ExactItems`, and `ItemsBetween` with `ValidateAll` on static or dynamic slice flags, or with `SetPositionalValidateAll` on positional arguments. They validate the accumulated, element-finalized slice before collection finalization.

```go
ports := fs.IntSlice("ports", nil, "Listen ports").
    Validate(tinyflags.Between(1, 65535)).
    ValidateAll(tinyflags.AllOf(
        tinyflags.ItemsBetween[int](1, 3),
        tinyflags.Unique[int](),
    )).
    Value()
```

For example, `--ports=80,443 --ports=80` fails with a duplicate-elements error. `Unique` reports the one-based positions of the first and repeated elements without exposing their values. It uses Go equality: strings are case-sensitive, pointers compare by identity, and NaN values do not compare equal. Elements must be comparable at runtime; for types such as `net.IP` or values needing semantic equality, use a custom validator.

The item-count validators accept any element type. Nil and empty slices have zero items; bounds are inclusive, zero is valid, and negative or reversed bounds panic when constructing the validator.

To combine positional constraints:

```go
cmd.SetPositionalValidateAll(tinyflags.AllOf(
    tinyflags.MinItems[string](1),
    tinyflags.Unique[string](),
))
```

Collection validators do not change the existing hook lifecycle: unset slice defaults are not validated unless `FinalizeDefaultValue()` is enabled. Use `Required()` to require a flag to be supplied. Collection constraints are not rechecked after `FinalizeAll` or `SetPositionalFinalizeAll` transforms the slice.

`AllOf` also works with scalar validators, for example `Validate(tinyflags.AllOf(tinyflags.NotBlank(), tinyflags.LengthBetween(3, 64)))`. Validators run in the supplied order and stop on the first error, which is returned unchanged. An empty `AllOf[T]()` accepts every value; passing a nil validator panics during construction. Validators should not mutate their input.

## Validator helpers

- `Positive[T]()` / `NonNegative[T]()` — reusable numeric validators for positive and non-negative values.
- `AtLeast(min)` / `AtMost(max)` / `Between(min, max)` — reusable inclusive validators for ordered values.
- `NotBlank()` — rejects empty or whitespace-only strings.
- `MinLength(min)` / `MaxLength(max)` / `ExactLength(n)` / `LengthBetween(min, max)` — reusable string byte-length validators.
- `Optional(validator)` — skips a wrapped validator when the value is the zero value for its type.
- `Unique[T]()` — rejects duplicate comparable slice elements using Go equality.
- `MinItems[T](min)` / `MaxItems[T](max)` / `ExactItems[T](n)` / `ItemsBetween[T](min, max)` — reusable slice item-count validators.
- `AllOf(validators...)` — combines validators of the same input type and returns the first error.
