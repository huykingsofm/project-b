# Benchmarks of the adapter of the game for the delivery

Conventions and how to run: [index](index.md). Behavior: [delivery](../delivery.md#the-games-side).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkGame/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds, with 2,000 characters in the directory |

## Results

| Case | ns/op | B/op | allocs/op |
|---|---|---|---|
| Resolve an event for everyone | 25 | 0 | 0 |
| ApplyEvent of an event that has nothing to do with tags | 33 | 0 | 0 |
| Resolve an event for a character | 48 | 24 | 2 |
| ApplyEvent of a move that keeps the cell of a subscription | 52 | 0 | 0 |
| ApplyEvent of a character that enters | 76 | 24 | 2 |
| ApplyEvent of a move that moves the cell of a subscription | 78 | 24 | 2 |
| Resolve an event for whoever sees an area | 85 | 72 | 3 |
| Resolve an event for whoever sees an area, across four cells | 105 | 144 | 3 |
| ChannelsOf the claims of a connection (121 cells) | 4,363 | 16,248 | 30 |

- The two calls that every event pays, `ApplyEvent` and `Resolve`, cost 58 ns for an event that is not about a place and is for everyone; for the move of an entity in sight, which is most of the events of a crowd, 52 ns for `ApplyEvent` (a lock, a look at the bodies that the directory knows, and the cell of the subscription) and 85 to 105 ns for `Resolve` (the channels of the cells that its area touches, one allocation for each list); 150 events of a tick are about 20 µs of the goroutine of the hub. `ApplyEvent` includes the lock of the directory, which the gateway reads from other goroutines, and the look of the remover of guest characters (a lock and a type switch).
- `ChannelsOf` is asked only when a connection opens or what it holds changes (the cell of its subscription moves, once for each 512 units of way): 4.4 µs and 30 allocations for the 121 cells of a sight of 1,024 units, and 16 KB.
