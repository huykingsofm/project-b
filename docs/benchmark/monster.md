# Benchmarks of the monsters

Conventions and how to run: [index](index.md). Behavior: [monster](../monster.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkTickWithMonsters/monsters=<n>/people=<m>` | `server/game` | one tick of the cluster (the world, the zone and one zonelayer, with no delivery) with `n` rabbits that patrol on an open map of 400 by 400 cells, alone and with `m` people among them that the rabbits go after and hit |

## Results

`-benchtime=300x`, one run, after 300 ticks in which the rabbits are made and the people come in:

| Rabbits | People | us/tick | B/tick | allocs/tick |
|---|---|---|---|---|
| 100 | 0 | 171 | 256,680 | 495 |
| 100 | 20 | 217 | 276,319 | 536 |
| 500 | 0 | 866 | 628,488 | 2,080 |
| 500 | 20 | 1,216 | 640,053 | 2,174 |

## Reading

- **A rabbit costs about 1.7 us of a tick** when it patrols (the action that runs every 20 ticks, and the steps of the walks that it sets), and about 2.4 us with people to go after: 500 rabbits and 20 people are 1.2 ms of the 50 ms of a tick. What the delivery adds (each move is told to the characters that see it) is in [sight](sight.md) and [load](load.md).
- A way is worked out (`TileMap.FindPath`, [path](path.md)) when a rabbit goes after a person or goes back; on an open map it is the straight stretch, which costs little.
