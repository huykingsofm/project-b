# The configuration

`platform/config`. The numbers and settings of the game: variables that the code declares, and a value for each that a document gives. The code holds no default: a document that leaves a variable out is refused, so the world file ([world file](world_file.md)) is the one place that says what the numbers are.

## Declaring a variable

`config.NewVar[T](name, options...)`, while the program starts (a package-level `var`). `T` is any type that `encoding/json` reads.

| Option | Meaning |
|---|---|
| `config.Range[T](lo, hi)`, `Min`, `Max` | a value outside the limit is refused |
| `config.Check[T](f)` | a limit made of a function that returns an error for a value that is not allowed |
| `config.Parse[T](f)` | replaces `json.Unmarshal` as the way the text of a value is read |
| `config.Fixed` | the value is set by the first document and never changed: a later document with another value is refused |
| `config.Public` | the value is told to the clients in `Welcome` (the size of a cell) |

`Fixed` and `Public` are generic functions given as they are: `config.NewVar[int32]("world.cell_unit", config.Fixed, config.Public)`. The first `Build` (or `Names`) ends the declarations: a variable declared later, or twice, panics.

## Documents and snapshots

| Call | Result |
|---|---|
| `config.Build(document)` | the `Snapshot` of a document, the text of the JSON value of each variable by name; every declared variable must be there, and every value is parsed and checked; the error names each one that is wrong or left out; a name that is not declared is kept and read by `config.Lazy` |
| `config.Lazy(snapshot, name, parse, default)` | the value of a name that no variable declares: the default, with one line in the log, when the document gives none or `parse` refuses it; a mechanism that knows its names only when it runs (a skill) reads its numbers this way |
| `config.Names()` | the names of the declared variables, in the order they were declared |
| `Var.Get(snapshot)` | the value; the zero value of the type for a nil snapshot |
| `Snapshot.Apply(set)` | the snapshot with the variables of `set` changed; refused when a value is wrong or a fixed variable would change; the same snapshot when nothing changes |
| `Snapshot.PublicTexts()` | the text of each public variable, by name |
| `config.NewStore(document)` | a store that holds the document, at generation 0; an error when it is not a whole configuration |
| `Store.Apply(document)` | takes a whole document, refused as `Build` says or when it changes a fixed variable; signals `Changed()` once |

## In the cluster

- The coordinator engine starts with `Environment.InitialConfig`, which the server takes from the store; a replay is given the same one in `engine.Options.InitialConfig`, and a cluster made from a checkpoint reads its own.
- Until the copy of the coordinator engine is published, an engine and an action read `InitialConfig` ([coordinator engine](coordinatorengine.md)).
- The messages that change the configuration (`UpdateConfigCommand`, `UpdateConfigAction`) carry the variables to set, and no variable goes back to a default.

## In tests

`configtest.Document(others...)` is the values of every variable of the platform, joined with the values of the others, for the variables that the program declares; `configtest.Snapshot(t, ...)` and `configtest.Store(t, ...)` make a snapshot and a store of it and fail the test when a declared variable has no value. The game adds its own in `server/game/testkit` (`ConfigSnapshot`, `ConfigStore`, `ConfigDocumentWith`). A new variable takes its test value there.
