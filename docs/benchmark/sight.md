# Benchmarks of sight

Conventions and how to run: [index](index.md). Behavior: [sight](../sight.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkTickOfACrowd/players=<n>/sight=<units>` | `server/adapters/deliverygame/protobufencoder` | one tick of the cluster (the world, the zone and the zonelayer) with the delivery of its events and the writing of the frame of every connection as the gateway makes it, for `n` players that walk about at random on the map of 6,400 by 6,400 units at 10 units a tick; the same crowd with a sight of 1,024 units and with one of 8,192 (`MaxSightUnits`: the whole map, which every client was told of before sight) |
| `BenchmarkView/View/sight=<units>` | `sim/state/zonelayer` | `View(tags)` of a zonelayer of 150 characters with an item by each, for a viewer in the middle |
| `BenchmarkGame/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds: [deliverygame](deliverygame.md) |

## Results

One tick of the cluster with `n` players, with the delivery and the frames (`-benchtime=300x`, `200x` for 500; the median of three runs). The `cell design` is the one that subscribed each connection to the channels of the cells around it, kept on the branch before the grid was taken out of the delivery:

| Players | Sight | ms/tick | bytes/tick/connection | MB/tick | allocs/tick | ms/tick, cell design | bytes, cell design |
|---|---|---|---|---|---|---|---|
| 150 | 1,024 | 1.38 | 630 | 0.9 | 7,272 | 1.24 | 1,488 |
| 150 | 8,192 (the whole map) | 3.07 | 3,561 | 3.3 | 6,756 | 5.04 | 4,377 |
| 500 | 1,024 | 2.96 | 612 | 2.5 | 18,022 | 3.44 | 1,475 |
| 500 | 8,192 (the whole map) | 20.6 (12 to 58 between runs) | 6,033 | 18.5 | 19,105 | 13.86 | 7,850 |

`View(tags)` of the zonelayer of 150 characters and 150 items:

| Sight | Entities in the view | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| 1,024 | 102 | 23,500 | 56,400 | 122 |
| 8,192 | 300 | 60,700 | 132,000 | 323 |

## Reading

- **A connection is given 2.3 to 2.4 times fewer bytes than with the cells** at a sight of 1,024 (630 against 1,488, and 612 against 1,475 for 500 players), because it is told of the entities whose position is within the circle of its sight, and not of the squares of the cells that the circle touches.
- **A tick costs about the same as with the cells** at a sight of 1,024: 1.38 ms against 1.24 for 150 players and 2.96 against 3.44 for 500. Finding who sees an entity, and what a body sees as it walks, is done with the grid of points and the circle; telling who sees an entity that moved is a look up in the list that the events of sight keep.
- **A view takes 23 µs at a sight of 1,024 and holds 102 of 300 entities**, against 65 µs with the cells.
- **The load of the whole server is in the load benchmark, not here**: a crowd that stands in one place costs the most, since every body sees every other and each move is told to all of them.
- **A cell of the grid that lies wholly inside a circle is taken as it is, and one wholly outside is left out:** it does not change these figures, where a body has few others near it; it is what spares the crowd that stands in one place ([load](load.md)).
- **What could be made cheaper, and is not:** the events of a tick for a connection are put in as many blocks as it has channels.
