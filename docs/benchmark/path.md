# Benchmarks of the way

Conventions and how to run: [index](index.md). Behavior: [tilemap](../tilemap.md#way).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkFindPath/<search>` | `server/game/sim/tilemap` | `TileMap.FindPath` for a body of radius 16 and speed 6 on a map of 400 by 400 cells with 60 small walls and a wall of 30 cells between the two positions, which are 300 units apart: the way goes round the wall, about 800 units, with the search in a window round the two positions and in the whole map |

## Results

`-benchtime=300x`, one run:

| Search | us/op | B/op | allocs/op |
|---|---|---|---|
| window | 353 | 142,128 | 1,094 |
| whole map | 1,754 | 4,741,134 | 1,094 |

## Reading

- **The window is five times as fast and takes thirty times less memory than the whole map** for a short way, and finds the same way: for the ways of up to 1,000 units on the map of the village, the points are the same as the ones of the whole map (`TestTheWindowThatTheServerLooksAtFindsTheWayOfTheWholeMapForAShortWay`).
- **Most of the time is not the search but the walk that checks each stretch** (`walkThrough`, the rule of the walk that is run for every candidate of a stretch, so that the way never slides at a corner), which is what the client does too; 353 us is a way round one wall. A character that works out a way every few ticks takes 0.7 ms of a tick of 50 ms for every two ways in a tick.
