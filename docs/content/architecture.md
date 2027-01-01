# Architecture

## From declaration to execution

1. Public builders in `tinyflags` register values with the engine. `internal/builder` attaches metadata to `core.BaseFlag`. The scalar, slice and dynamic packages own conversion and storage.
2. `command_parse.go` selects a command and routes options to local or inherited flag sets. The engine registry indexes names and aliases separately from registration order.
3. `internal/argparse` consumes tokens and records successful assignments through engine callbacks. It has no command tree or environment access.
4. `internal/engine` loads remaining values from the environment and runs finalizers and validation. `internal/validate` checks constraints. `internal/help` formats usage from metadata.
5. `ParseRunner` builds the selected runner. The caller supplies the context and decides when to run it.

## Where to make changes

Keep token rules shared between command routing and standalone parsing. Test changes to option syntax in both paths. Keep aliases out of the registration list so a value is finalized once. Use registration order for validation and display order for help. Check reporting changes against secret redaction tests and the golden files in `tests/testdata`.
