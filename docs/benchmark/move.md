# Benchmarks of a move

Conventions and how to run: [index](index.md). Behavior: [`TileMap.Go`](../tilemap.md#going), [`StepWalk`](../tilemap.md#walk) and [`ZoneLayerCharacterMoveToAction`](../action/zonelayer.md#zonelayercharactermovetoaction).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkCanGo` | `sim/tilemap` | one `CanGo` of 3 units east, in a map of 100 by 100 tiles |
| `BenchmarkStepWalk` | `sim/tilemap` | one `StepWalk`: the tick that reaches a point and goes on along the next stretch |
| `BenchmarkMoveEntityAlong` | `sim/state/zonelayer` | one `MoveEntityAlong` of 3 units east, with the events taken |

## Results

| Benchmark | ns/op | B/op | allocs/op |
|---|---|---|---|
| CanGo | 16.3 | 0 | 0 |
| StepWalk | 101.7 | 16 | 1 |
| MoveEntityAlong | 147.8 | 136 | 5 |

- A step costs what a tick of one character costs. The server searches for no way for a player: the client does.
