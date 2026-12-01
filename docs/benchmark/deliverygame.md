# Benchmarks of the adapter of the game for the delivery

Conventions and how to run: [index](index.md). Behavior: [delivery](../delivery.md#the-games-side).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkGame/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds, with 2,000 characters in the directory |

## Results

2,000 characters with a sight of 1,024 units, all at one place (so every one of them sees every other, the most that a crowd can ask of it):

| Case | ns/op | B/op | allocs/op |
|---|---|---|---|
| Resolve an event for everyone | 25 | 0 | 0 |
| ApplyEvent of an event that has nothing to do with tags | 30 | 0 | 0 |
| Resolve an event for a character | 38 | 8 | 1 |
| ApplyEvent of the move of a body | 153 | 0 | 0 |
| ApplyEvent of a character that enters | 163 | 24 | 2 |
| ChannelsOf the claims of a connection | 691 | 1,304 | 20 |
| Resolve the move of an entity that characters see | 1,783 | 48 | 1 |
| Resolve an event for whoever sees a point | 41,863 | 60,032 | 15 |

- The two calls that every event pays, `ApplyEvent` and `Resolve`, cost 55 ns for an event that is not about a place and is for everyone. `ApplyEvent` takes a lock of the directory, which the gateway reads from other goroutines, and the look of the remover of guest characters (a lock and a type switch); the move of a body also changes where the character is in the index of the viewers (153 ns).
- **The move of an entity** is told to the characters that the directory keeps for it, which the events of sight update: 1.8 µs for 2,000 watchers, which is the list of their channels and nothing else; the list is kept and given again, so it allocates once.
- **An event about a place, that is not a move,** asks the index of the viewers who sees the position (`Viewers.Seeing`: the cells of the grid that the farthest sight reaches, of which the ones wholly in sight are taken as they are): 42 µs for 2,000 viewers, 21 ns for each. It is asked when something appears, dies, is hurt or attacks, and for the first move of an entity after a character entered or left.
- `ChannelsOf` is asked only when a connection opens or what it holds changes: 0.7 µs and 20 allocations (the world, the zone and the zonelayer, three channels each).
