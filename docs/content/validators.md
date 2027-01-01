# Validator reference

## Scalar validators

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

sessionSecret := fs.Secret("oidc-session-secret", tinyflags.Secret{}, "OIDC session secret").
    Validate(tinyflags.Optional(tinyflags.MinLength(32))).
    Value()

encryptionKey := fs.Secret("encryption-key", tinyflags.Secret{}, "Raw encryption key").
    Validate(tinyflags.ExactLength(32)).
    Required().
    Value()
```

`AtLeast` and `AtMost` provide one-sided inclusive bounds. `Between` is inclusive and panics when its minimum is greater than its maximum. Numeric validators also support named numeric types such as `time.Duration`.

`MinLength`, `MaxLength`, `ExactLength`, and `LengthBetween` use Go's `len` to count bytes, not Unicode characters. For example, `ExactLength(2)` accepts `"é"`. All four panic on negative bounds; `LengthBetween` also panics when its minimum exceeds its maximum. Zero and equal bounds are valid.

`Optional` skips the wrapped validator only when the value equals the type's zero value, such as `""`, `0`, or `false`. For an optional fixed-length value, use `tinyflags.Optional(tinyflags.ExactLength(32))`. An encoded key must be decoded and validated separately if the constraint applies to its decoded length.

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
