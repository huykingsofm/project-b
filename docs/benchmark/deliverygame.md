# Benchmarks of the adapter of the game for the delivery

Conventions and how to run: [index](index.md). Behavior: [delivery](../delivery.md#the-games-side).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkPorts/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds, with 2,000 characters in the directory |

## Results

| Case | ns/op | B/op | allocs/op |
|---|---|---|---|
| ApplyEvent of an event that has nothing to do with tags | 11 | 0 | 0 |
| ApplyEvent of a character that enters | 231 | 72 | 4 |
| Resolve an event for whoever sees an area | 33 | 0 | 0 |
| Resolve an event for a character | 81 | 24 | 2 |
| ChannelsOf the claims of a connection | 2,196 | 1,256 | 19 |

- The two calls that every event pays, `ApplyEvent` and `Resolve`, cost 44 ns for an event that is not about a place and is for everyone, which is most of them; 150 events of a tick are 6.6 µs of the goroutine of the hub.
- `ChannelsOf` is asked only when a connection opens or what it holds changes, so its 2.2 µs and 19 allocations are not paid for each event.
