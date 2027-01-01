# Flag groups

Use `AllOrNone` for options that must appear together and `OneOfGroup` for alternatives. A database client might accept either a Unix socket or a host and port pair.

```go
fs.String("host", "", "Server host").AllOrNone("tcp")
fs.Int("port", 0, "Server port").AllOrNone("tcp")
fs.String("socket", "", "Unix socket").OneOfGroup("endpoint")
fs.GetOneOfGroup("endpoint").Required()
fs.AttachGroupToOneOf("endpoint", "tcp")
```

| Arguments                                            | Result                |
| ---------------------------------------------------- | --------------------- |
| `--socket=/tmp/db.sock`                              | Unix socket           |
| `--host=localhost --port=5432`                       | TCP connection        |
| `--host=localhost`                                   | Missing port          |
| `--socket=/tmp/db.sock --host=localhost --port=5432` | Conflicting endpoints |
| No arguments                                         | Missing endpoint      |

Without `Required()` on the one-of group, the user can omit both alternatives. Requiring the TCP group itself would make a socket alone invalid.

[Run the grouped options example](examples.md#grouped-options).

## Multiple one-of groups

You can attach a flag to more than one one-of group by chaining `OneOfGroup(...)`. By default, all visible memberships are rendered in help. If you want help to mention only a subset, add `HelpOneOfGroups(...)`.

```go
searchHistoryOnly := fs.Bool("history-only", false, "Search shell history commands only.").
    OneOfGroup("search-mode").
    Value()

searchPinsOnly := fs.Bool("pins-only", false, "Search pinned commands only.").
    OneOfGroup("search-mode").
    OneOfGroup("pins-scope").
    HelpOneOfGroups("search-mode").
    Value()

searchExcludePins := fs.Bool("exclude-pins", false, "Exclude pinned commands from history results.").
    OneOfGroup("pins-scope").
    Value()
```
