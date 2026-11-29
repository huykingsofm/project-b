# Benchmarks of a move

Conventions and how to run: [index](index.md). Behavior: [`TileMap.Step`](../tilemap.md#step), and [`ZoneLayerCharacterMoveToAction`](../action/zonelayer.md#zonelayercharactermovetoaction).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkStep` | `sim/tilemap` | one `Step` of 3 units east, in a map of 100 by 100 tiles |
| `BenchmarkMoveEntityTo` | `sim/state/zonelayer` | one `MoveEntityTo` of 3 units east, with the events taken |

## Results

| Benchmark | ns/op | B/op | allocs/op |
|---|---|---|---|
| Step | 24.0 | 0 | 0 |
| MoveEntityTo | 97.3 | 112 | 4 |

- A step costs what a tick of one character costs. The server searches for no way for a player: the client does.
