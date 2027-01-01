# Overrides and value origins

Use `fs.Origin("port")` to find out where a value came from. Use `fs.Overrides()` to merge only explicit inputs into a configuration loaded from another source. A user who passes `--port=8080` creates an override even if 8080 is the default.

`Overrides().Values()` returns reporting values with masks applied. `Overrides().Origins()` returns the corresponding sources. An untouched flag has a `Default` origin and no override entry. A CLI origin records the spelling, such as `-p`, without the argument value.

```go
fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
fs.EnvPrefix("APP")
fs.String("host", "localhost", "Server host")
fs.Int("port", 8080, "Server port").Short("p")
fs.String("dsn", "", "Database DSN").Env("DATABASE_DSN").
    OverriddenValueMaskFn(tinyflags.MaskPostgresURL)
fs.String("mode", "development", "Runtime mode")

// APP_HOST=db.internal DATABASE_DSN=postgres://... app -p 9090
if err := fs.Parse(os.Args[1:]); err != nil {
    return err
}

overrides := fs.Overrides()
fmt.Println(overrides.Values())
fmt.Println(overrides["host"].Origin) // Environment · APP_HOST
fmt.Println(overrides["port"].Origin) // Flag · -p
fmt.Println(overrides["dsn"].Origin)  // Environment · DATABASE_DSN
fmt.Println(fs.Origin("mode"))        // Default
```

## Masking sensitive values

Use [secret flags](secrets.md) for credentials. For a value such as a connection URL, `OverriddenValueMaskFn` changes the reporting value without changing the value used by your application. Check the mask before logging overrides. Never log raw arguments.
