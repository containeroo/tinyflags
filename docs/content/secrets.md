# Secret flags

Use `Secret` or `SecretVar` on a flag set or command for passwords, tokens and other sensitive strings.

```go
token := tf.Secret("token", tinyflags.Secret{}, "API token").
    Required().
    NotBlank().
    Validate(tinyflags.ExactLength(32)).
    Value()

// Explicitly reveal the value only where it is needed.
request.Header.Set("Authorization", "Bearer "+token.Reveal())
```

`tinyflags.NewSecret` wraps a string outside flag parsing. `Reveal` returns the original string, `IsZero` checks whether it is empty, and `IsBlank` checks whether it is empty or whitespace-only.

## What gets displayed

| Operation                            | Default         | With a custom string mask |
| ------------------------------------ | --------------- | ------------------------- |
| Go formatting and structured logging | `[REDACTED]`    | Mask output               |
| JSON, YAML and text marshaling       | `[REDACTED]`    | Mask output               |
| Help defaults and override reports   | `[REDACTED]`    | `[REDACTED]`              |
| `Reveal()`                           | Original string | Original string           |

Set `StringMaskFn` on a flag or call `WithStringMaskFn` on a standalone secret. The callback receives the original string. Its return value can appear in logs and serialized data. Pass `nil` to restore default redaction.

String validators and finalizers receive the original value. tinyflags replaces validator errors with a generic message. Use `Required` to require explicit input and `NotBlank` to reject whitespace-only values.

Redaction is not encryption or a security boundary. Reflection, unexported nested fields, memory inspection, explicitly revealed values, command-line arguments and application callbacks may expose secrets. Redacted serialization is for reporting, not persistence or round-trip decoding. Secret flags are currently supported for static flags, including persistent command flags, not dynamic groups or slices.
