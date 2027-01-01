# Dynamic flags

Dynamic flags model configuration whose instance names are not known at registration time. Register fields once and supply `--group.id.field=value` at runtime. Each ID gets its own typed values.

```go
package main

import (
    "fmt"
    "os"
    "github.com/containeroo/tinyflags"
)

func main() {
    fs := tinyflags.NewFlagSet("app", tinyflags.ContinueOnError)
    http := fs.DynamicGroup("http")

    port    := http.Int("port", 0, "Backend port")
    timeout := http.Duration("timeout", 0, "Request timeout")

    if err := fs.Parse(os.Args[1:]); err != nil {
        if tinyflags.IsHelpRequested(err) {
            fmt.Print(err)
            return
        }
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }

    for _, id := range http.Instances() {
        p, _ := port.Get(id)
        t, _ := timeout.Get(id)
        fmt.Printf("%s: port=%d, timeout=%s\n", id, p, t)
    }
}
```

```bash
./app --http.a.port=8080 --http.a.timeout=30s \
      --http.b.port=9090 --http.b.timeout=1m
```

```text
a: port=8080, timeout=30s
b: port=9090, timeout=1m0s
```

## Disable slice splitting

Call `.NoSplit()` on any static or dynamic slice to pass each flag input to its parser as one string. For example, `fs.StringSlice("value", nil, "Values").NoSplit()` parses `--value=a,b --value=c,d` as `[]string{"a,b", "c,d"}`. Whitespace handling and `AllowEmpty()` still apply. Calling `.Delimiter(sep)` after `.NoSplit()` enables splitting again.

## Custom dynamic slices

`DynamicSlice` accepts a parser that returns several values from one input and a formatter for each element. This example accepts paths separated by the operating system’s path list separator. `NoSplit` passes the whole argument to `filepath.SplitList`.

```go
worker := fs.DynamicGroup("worker")
paths := tinyflags.DynamicSlice(worker, "path", []string{}, "Search path",
    func(raw string) ([]string, error) {
        return filepath.SplitList(raw), nil
    },
    func(path string) string { return path },
).NoSplit()
```

On Unix, `--worker.api.path=/bin:/usr/bin` gives `paths.Get("api")` two entries. See [collection hooks](validation.md#collection-hooks-for-slice-flags) for validation across entries.

## Dynamic flag accessors

| Method                               | Description                                                                       | Example                                                      |
| :----------------------------------- | :-------------------------------------------------------------------------------- | :----------------------------------------------------------- |
| `Has(id string) bool`                | Return whether the given instance-ID was provided on the command line or via env. | `if port.Has("a") { fmt.Println("port a is set") }`          |
| `Get(id string) (value T, ok bool)`  | Retrieve the parsed value for that ID; `ok==false` if unset (returns default).    | `p, ok := port.Get("a"); if ok { fmt.Println("a →", p) }`    |
| `MustGet(id string) T`               | Like `Get`, but panics if the instance wasn't provided.                           | `timeout.MustGet("b")`                                       |
| `Values() map[string]T`              | Get all parsed values keyed by instance ID.                                       | `for id, v := range timeout.Values() { fmt.Println(id, v) }` |
| `ValuesAny() map[string]interface{}` | Same as `Values()`, but values are `interface{}`.                                 |                                                              |
| `AllowOverride()`                    | Allow re-assignment of a dynamic flag per-ID. Only for Scalar flags.              |                                                              |

## Required fields and instance-aware finalizers

```go
http := fs.DynamicGroup("http")
port := http.Int("port", 8080, "Listen port")
port.Validate(tinyflags.Between(1, 65535))
port.Required()

name := http.String("name", "", "Display name")
name.FinalizeWithID(func(id, value string) string {
    return id + ":" + value
})
```

Required fields are checked for each discovered instance, not for nonexistent instances. Use `Instances()` to enumerate IDs. Dynamic flags use `Get(id)` rather than a static `Value()` pointer. Dynamic scalar and slice builders expose type-specific methods; keep the original typed handle when calling metadata methods such as `Required()` because those methods return the embedded metadata builder.

See [Environment variables](environment.md) for discovery through environment variables. Use `.AllowOverride()` on a dynamic scalar if repeated assignments should be accepted; by default, assigning the same field and ID twice is an error.
