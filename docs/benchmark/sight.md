# Benchmarks of sight

Conventions and how to run: [index](index.md). Behavior: [sight](../sight.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkTickOfACrowd/players=<n>/sight=<units>` | `server/adapters/deliverygame/protobufencoder` | one tick of the cluster (the world, the zone and the zonelayer) with the delivery of its events and the writing of the frame of every connection as the gateway makes it, for `n` players that walk about at random on the map of 6,400 by 6,400 units at 10 units a tick; the same crowd with a sight of 1,024 units and with one of 8,192 (`MaxSightUnits`: every cell of the map, which every client was told of before sight) |
| `BenchmarkView/View/sight=<units>` | `sim/state/zonelayer` | `View(tags)` of a zonelayer of 150 characters with an item by each, for a viewer in the middle |
| `BenchmarkGame/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds: [deliverygame](deliverygame.md) |

## Results

One tick of the cluster with `n` players, with the delivery and the frames (`-benchtime=300x`, `200x` for 500):

| Players | Sight | ms/tick | bytes/tick/connection | MB/tick | allocs/tick |
|---|---|---|---|---|---|
| 150 | 1,024 | 1.30 | 1,917 | 1.7 | 8,120 |
| 150 | 8,192 (the whole map) | 4.90 | 5,790 | 7.6 | 9,073 |
| 500 | 1,024 | 2.78 | 1,887 | 4.9 | 19,037 |
| 500 | 8,192 (the whole map) | 11.28 | 9,820 | 29.3 | 24,368 |

`View(tags)` of the zonelayer of 150 characters and 150 items:

| Sight | Entities in the view | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| 1,024 | 154 | 65,100 | 106,900 | 176 |
| 8,192 | 300 | 119,500 | 132,000 | 323 |

## Reading

- **Sight makes a tick 3.8 to 4.1 times cheaper for the crowd of 150 and 500, and the bytes that a connection is given 3 to 5 times fewer:** a client holds and is told of the part of the crowd around it. At 500 players on this map the bytes for each connection stay at 1.9 KB a tick when the crowd grows, while a client that sees the whole map is given 9.8 KB. The whole-map figure is the cost with the channels of cells and not the cost of the one public channel that every client had before sight; it says what a client that sees everything costs, not the old server.
- **A tick of 150 players takes 1.3 ms and one of 500 takes 2.8 ms** of the cluster, the delivery and the frames, on one machine: the targets are 45 ms for a tick of a layer and 20 ms of the network layer.
- **A view for a viewer in the middle holds half of the entities and takes 65 µs**, which is more than the 42 µs that a view of all 300 took before sight: 0.42 µs for each entity against 0.14 µs, since a view now walks the cells of the subscription and looks each key up in the grid (`Grid.find`, 27 percent of the time), sorts the IDs and joins them with the ones that everyone sees. It is made when the subscription of a client moves, once for each 512 units of way, off the goroutine of the engine.
- **The costs that sight adds to what an engine does:** a step of a move 186 ns (117 ns before the grid, 148 with it), an entity added and removed 1.3 µs for a body, the clone of a zonelayer 48.9 µs (37.5 µs before the grid), and reading it from its bytes 281 µs ([checkpoint](checkpoint.md)); a move that keeps the cells of its entity allocates nothing.
- **What could be made cheaper, and is not:** the grid finds the entry of each key by a binary search in the read; an index into an array of entries would take away the 27 percent of the view.
