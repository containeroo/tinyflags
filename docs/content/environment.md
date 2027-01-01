# Environment variables

Flags can be set from environment variables in addition to CLI arguments. Automatic environment lookup is enabled by setting a global prefix:

- static flags use `PREFIX_FLAG_NAME`
- dynamic flags use `PREFIX_GROUP_ID_FIELD`
- `-`, `.`, and `/` are replaced with `_`
- the derived key is upper-cased

From the repository root, run the example that sets `EnvPrefix("APP")`.

```bash
APP_PORT=9090 go run ./examples/environment
```

With `EnvPrefix("MYAPP")`, a static flag `--db.user` will look up `MYAPP_DB_USER`. A dynamic flag `--http.api.port` will look up `MYAPP_HTTP_API_PORT` and create the `api` instance if needed.

Static flags can also bind to an exact key without a global prefix:

```go
fs.Secret("token", tinyflags.Secret{}, "API token").Env("TOKEN")
```

Dynamic flags require `EnvPrefix` to discover instances.


## Precedence

A command-line value wins, including an explicitly empty string. For an unset static flag, tinyflags reads its explicit `Env` key or the derived key, then tries `EnvAliases` from left to right. Empty environment values are skipped. The first nonempty value wins. If it fails validation, tinyflags reports the error or keeps the default when `IgnoreInvalidEnv(true)` is set. It does not try another key.

```go
fs.String("host", "localhost", "Server host").
    Alias("address").
    Env("APP_HOST").
    EnvAliases("APP_ADDRESS", "OLD_HOST")
```

With `--address=example.org`, `fs.Origin("host").Key` is `--address`. With only `OLD_HOST` set, the key is `OLD_HOST`. Both inputs produce an override named `host`. Long aliases do not create derived environment keys.

You can disable env binding per-flag:

```go
fs.Bool("internal", false, "internal use only").DisableEnv()
```

## Custom key mapping

You can override how static keys are derived with `SetEnvKeyFunc`:

```go
fs.EnvPrefix("MYAPP")
fs.SetEnvKeyFunc(fs.NewReplacerEnvKeyFunc(
    strings.NewReplacer("-", "_", ".", "_", "/", "_"),
    true, // upper-case
))
```

This would map static flags as follows:

- `--log.level` → `MYAPP_LOG_LEVEL`
- `--db-user` → `MYAPP_DB_USER`
- `--api/v1` → `MYAPP_API_V1`

Dynamic env keys keep the canonical `PREFIX_GROUP_ID_FIELD` mapping.
