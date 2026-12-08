# WriteEffects as a union-merged text file

`fidelity.WriteEffects` (`internal/fidelity/writes.go`) is a Go map every write card adds lines to, beside `operations.txt`, `fields.txt` and `accepted_scopes.txt`, which now merge as a union of lines (`.gitattributes`). The map is the one per-write list left that conflicts when two write cards land at once (069, 073, 074, 076, 077, 079, 080 and 081 all add to it).

Move it to `internal/fidelity/write_effects.txt`, one `operation | event_type event_type…` per line, embedded and parsed at init with the same duplicate rule as the other lists (a line listed twice fails, naming it), and `merge=union` in `.gitattributes`. `TestWriteEffects` keeps checking it against the implemented writes, and an unknown event type fails the parse (check it against every domain's `Payloads`). The agreement suite's `everyWriteSent` reads the same table.
