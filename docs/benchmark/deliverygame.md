# Benchmarks of the adapter of the game for the delivery

Conventions and how to run: [index](index.md). Behavior: [delivery](../delivery.md#the-games-side).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkGame/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds, with 2,000 characters in the directory |

## Results

| Case | ns/op | B/op | allocs/op |
|---|---|---|---|
| ApplyEvent of an event that has nothing to do with tags | 16 | 0 | 0 |
| ApplyEvent of a character that enters | 96 | 72 | 4 |
| Resolve an event for whoever sees an area | 26 | 0 | 0 |
| Resolve an event for a character | 47 | 24 | 2 |
| ChannelsOf the claims of a connection | 655 | 1,256 | 18 |

- The two calls that every event pays, `ApplyEvent` and `Resolve`, cost 42 ns for an event that is not about a place and is for everyone, which is most of them; 150 events of a tick are 6.3 µs of the goroutine of the hub. `ApplyEvent` includes the lock of the directory, which the gateway reads from other goroutines, and the look of the remover of guest characters (a lock and a type switch).
- `ChannelsOf` is asked only when a connection opens or what it holds changes, so its 0.65 µs and 18 allocations are not paid for each event.
