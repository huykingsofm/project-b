# Benchmarks of a move

Conventions and how to run: [index](index.md). Behavior: [`TileMap.Go`](../tilemap.md#going), [`StepWalk`](../tilemap.md#walk) and [`ZoneLayerCharacterMoveToAction`](../action/zonelayer.md#zonelayercharactermovetoaction).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkCanGo` | `sim/tilemap` | one `CanGo` of 3 units east, in a map of 100 by 100 tiles |
| `BenchmarkStepWalk` | `sim/tilemap` | one `StepWalk`: the tick that reaches a point and goes on along the next stretch |
| `BenchmarkMoveEntityAlong` | `sim/state/zonelayer` | one `MoveEntityAlong` of 3 units east, with the events taken |
| `BenchmarkTerrainAt` | `sim/tilemap` | the ground at a position, in a map of 400 by 400 cells |
| `BenchmarkMoveToOnARoad` | `sim/action` | one tick of a walk of a person (`ZoneLayerCharacterMoveToAction.Apply`), off the road and on it |

## Results

| Benchmark | ns/op | B/op | allocs/op |
|---|---|---|---|
| CanGo | 16.3 | 0 | 0 |
| StepWalk | 101.7 | 16 | 1 |
| MoveEntityAlong | 665 | 328 | 10 |
| TerrainAt | 4.3 | 0 | 0 |
| MoveTo, off the road | 138 | 64 | 1 |
| MoveTo, on the road | 184 | 64 | 1 |

- The ground costs a read of its bits in each tick of a walk; on a road the tick also reads the configuration for the speed of the kind, 46 ns more.
- A step costs what a tick of one character costs. The server searches for no way for a player: the client does.
