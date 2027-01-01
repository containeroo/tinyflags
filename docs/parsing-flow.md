# Command and flag set parsing

```mermaid
flowchart TD
    Command[Command.Parse] --> Route[Route tokens by scope]
    Route --> Set[FlagSet.Parse]
    Set --> Args[internal/argparse]
    Args --> Request{Help or version?}
    Request -->|Yes| Return[Return request]
    Request -->|No| Env[Load environment values]
    Env --> Validate[Finalize and validate]
```
