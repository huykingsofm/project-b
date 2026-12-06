# Benchmarks of sight

Conventions and how to run: [index](index.md). Behavior: [sight](../sight.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkTickOfACrowd/players=<n>/sight=<units>` | `server/adapters/deliverygame/protobufencoder` | one tick of the cluster (the world, the zone and the zonelayer) with the delivery of its events and the writing of the frame of every connection as the gateway makes it, for `n` players that walk about at random on the map of 6,400 by 6,400 units at 10 units a tick; the same crowd with a sight of 1,024 units and with one of 8,192 (`MaxSightUnits`: the whole map, which every client was told of before sight) |
| `BenchmarkTickOfACrowdInGroups/players=500/sight=<units>/group=<n>` | `server/adapters/deliverygame/protobufencoder` | the same tick for 500 players in groups of `n` that share their sight (one group after the other: the first `n` players are the first group; `n` of 1 puts no one in a group), at the sight of the game (1,024) and at half of it (512) |
| `BenchmarkView/View/sight=<units>` | `sim/state/zonelayer` | `View(tags)` of a zonelayer of 150 characters with an item by each, for a viewer in the middle |
| `BenchmarkGame/<case>` | `server/adapters/deliverygame` | what the hub asks of the game for an event and for a change of what a connection holds: [deliverygame](deliverygame.md) |

## Results

One tick of the cluster with `n` players, with the delivery and the frames (`-benchtime=300x`, `200x` for 500; the median of three runs). The `cell design` is the one that subscribed each connection to the channels of the cells around it, kept on the branch before the grid was taken out of the delivery:

| Players | Sight | ms/tick | bytes/tick/connection | MB/tick | allocs/tick | ms/tick, cell design | bytes, cell design |
|---|---|---|---|---|---|---|---|
| 150 | 1,024 | 1.18 | 630 | 0.8 | 7,512 | 1.24 | 1,488 |
| 150 | 8,192 (the whole map) | 2.26 | 3,561 | 2.5 | 7,484 | 5.04 | 4,377 |
| 500 | 1,024 | 3.31 | 612 | 2.2 | 18,603 | 3.44 | 1,475 |
| 500 | 8,192 (the whole map) | 9.8 (8 to 47 between runs) | 6,039 | 14.0 | 21,910 | 13.86 | 7,850 |

One tick with 500 players in groups that share their sight (`-benchtime=300x`, the median of three runs; the walk is random, so a run varies):

| Sight | Group size | ms/tick | bytes/tick/connection | MB/tick | allocs/tick |
|---|---|---|---|---|---|
| 1,024 | none | 3.03 | 609 | 2.2 | 18,842 |
| 1,024 | 5 | 4.49 | 1,923 | 4.9 | 20,790 |
| 1,024 | 20 | 4.17 | 3,111 | 7.3 | 19,466 |
| 1,024 | 100 | 4.20 | 3,856 | 9.2 | 19,593 |
| 512 | none | 1.79 | 222 | 1.4 | 16,225 |
| 512 | 5 | 2.73 | 790 | 2.5 | 18,887 |
| 512 | 20 | 2.63 | 2,046 | 4.7 | 18,386 |
| 512 | 100 | 3.73 | 3,653 | 8.1 | 18,360 |

`View(tags)` of the zonelayer of 150 characters and 150 items:

| Sight | Entities in the view | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| 1,024 | 116 | 67,461 | 145,241 | 144 |
| 8,192 | 300 | 157,376 | 327,002 | 331 |

## Reading

- **The footprints cost a tick about a fifth more** (2026-12-06, 500 players, sight 1,024, the same machine, three runs of each; the machine moves a lot between runs, from 3.9 to 34 ms): 4.0 ms and 25,900 allocations a tick against 3.3 ms and 22,400 before, for the same 610 to 630 bytes a connection. The 3,500 allocations more are the footprints that the events carry and the lists of the boxes of the grid; a move that stays within its cells is refiled in place, and a change that does not move the footprint is not worked out again.

- **A connection is given 2.3 to 2.4 times fewer bytes than with the cells** at a sight of 1,024 (630 against 1,488, and 612 against 1,475 for 500 players), because it is told of the entities whose position is within the circle of its sight, and not of the squares of the cells that the circle touches.
- **A tick costs about the same as with the cells** at a sight of 1,024: 1.18 ms against 1.24 for 150 players and 3.3 against 3.44 for 500. Finding who sees an entity, and what a body sees as it walks, is done with the grid of points and the circle; telling who sees an entity that moved is a look up in the list that the events of sight keep.
- **A view takes 67 µs at a sight of 1,024 and holds 116 of 300 entities** (2026-12-06, the numbers of the table of the view run again on the code with footprints, on the machine of the other rows of that day: 49 µs and 102 entities before; the ones of the other tables are older). An entity is seen when the sight reaches a part of its box, so the ones whose box is cut by the circle are in the view, and the footprints of an entity add one allocation to each event.
- **A group makes a connection be told of what any character of the group sees, so the bytes it is given grow with the size of the group and stop at what the whole map costs:** at a sight of 1,024 they are 3.2 times as many for a group of 5, 5.1 times for 20 and 6.3 times for 100 (3,856 bytes, where the whole map is 6,368); at 512, where a sight reaches less of the map, 3.6, 9.2 and 16.5 times, from a base that is a third of the other. They cannot be less, since each connection is given what its group sees.
- **The time of a tick grows much less than the bytes** (3.0 to 4.2 ms at 1,024 with a group of 100, where the whole map is 13.8 ms): an event goes to the channel of the group once and its block is built once for all the connections of the group, so a character of a group costs the writing of the frame and not the work of an event for each of them.
- **The load of the whole server is in the load benchmark, not here**: a crowd that stands in one place costs the most, since every body sees every other and each move is told to all of them.
- **A cell of the grid that lies wholly inside a circle is taken as it is, and one wholly outside is left out:** it does not change these figures, where a body has few others near it; it is what spares the crowd that stands in one place ([load](load.md)).
- **What could be made cheaper, and is not:** the events of a tick for a connection are put in as many blocks as it has channels.
