# Examples

Run these commands from the repository root. Add `--help` to any example to see its options. The output below assumes a clean environment.

## Greeting and verbosity

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/simple/main.go)

```sh
go run ./examples/simple --name Ada -vv --silent=false
```

```text
verbosity: 2
Hello, Ada!
```

## Positive and negative switches

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/toggle/main.go)

```sh
go run ./examples/toggle --no-debug
```

```text
debug enabled: false (source: Flag · --no-debug)
```

## Repeated lists

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/slices/main.go)

```sh
go run ./examples/slices --tag=red,blue --tag=green
```

```text
[red blue green]
```

## Help sections and default finalization

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/sections/main.go)

```sh
go run ./examples/sections --port=9000
```

```text
data on port 9000
```

## Command-line precedence

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/environment/main.go)

```sh
APP_PORT=8000 go run ./examples/environment -p 9090
```

```text
9090 (Flag · -p)
```

## Old flag names

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/aliases/main.go)

```sh
go run ./examples/aliases --address=db.internal
```

```text
host=db.internal (Flag · --address)
```

## Environment fallback

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/aliases/main.go)

```sh
OLD_HOST=legacy.internal go run ./examples/aliases
```

```text
host=legacy.internal (Environment · OLD_HOST)
```

## Explicit overrides

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/overrides/main.go)

```sh
go run ./examples/overrides -p 8080
```

```text
db.internal:8080
```

## Redacted output

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/secrets/main.go)

```sh
APP_TOKEN=sample go run ./examples/secrets
```

```text
token=[REDACTED] (Environment · APP_TOKEN)
```

## Conditional requirements

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/validation/main.go)

```sh
go run ./examples/validation --tls --cert=server.crt --key=server.key
```

```text
port=8080 tls=true
```

## Grouped options

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/groups/main.go)

```sh
go run ./examples/groups --host=localhost --port=5432
```

```text
localhost:5432
```

## Service instances

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/dynamic/main.go)

```sh
go run ./examples/dynamic --svc.api.addr=10.0.0.1 --svc.api.port=80,443 --svc.worker.addr=10.0.0.2
```

```text
api: 10.0.0.1 [80 443]
worker: 10.0.0.2 []
```

## Command handlers

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/commands/main.go)

```sh
go run ./examples/commands greet --prefix=Welcome --name=Ada
```

```text
Welcome, Ada!
```

## Nested commands

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/nested-commands/main.go)

```sh
go run ./examples/nested-commands cluster node drain --region=eu --name=worker-2 --force
```

```text
selected command: app cluster node drain
verbose: false
region: eu
node: worker-2
force: true
```

## Typed runners

[Source](https://github.com/containeroo/tinyflags/blob/main/examples/typed-commands/main.go)

```sh
go run ./examples/typed-commands send --queue=images a.png b.png
```

```text
images: [a.png b.png]
```
