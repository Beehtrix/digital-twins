# Per-domain files register themselves

Every card in milestone 1 edits the same hand-kept aggregation lists, so cards worked in parallel conflict on them even when their own code is in files of their own:

- `internal/fidelity/declarations.go`'s `Declarations()`, a `slices.Concat` of each `declarations_NNN_*.go`'s function;
- the agreement suite's `allEntities` (`registry.go`), `shards.go` and the shared column lists in `columns.go`;
- `orgproj`'s `module.go` (the schema and apply functions) and `bump.go`'s per-event table;
- `orgdomain`'s `Payloads()` in `state.go`, and its `New`.

Each is a list of things that already live in per-domain files. A small generator (run by `mise run gen`, writing only what changed) could collect them instead: e.g. every `func xDeclarations() []Declared` in `internal/fidelity` into a `declarations_gen.go`, every `func xEntities() []entity` into `registry_gen.go`, every payload type with an `EventType()` method into `payloads_gen.go`. A card then adds its file and nothing else; a conflict can only be in generated code, which the `.gitattributes` rule settles (take either side, `mise run -f gen`).

Order matters in some lists (the first matching declaration explains a divergence; shards balance by cost), so the generator would need a stable order (file name, then declaration order) and the lists' tests would say where order still has to be chosen by hand. Measure first how many of the conflicts cards 069 to 081 hit are in these lists rather than in shared code.
