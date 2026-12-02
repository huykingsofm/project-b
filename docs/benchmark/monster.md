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

## Load benchmark

`tools/loadbench` ([load](load.md)), 4 processors for the server, the scenarios `hotspot-<people>` (the version with no monsters and the one with them) and `hotspot-<people>-spawners-<count>` (the new version only): the people stand within 250 units of the spawn point, and each spawner is at a place by chance within 650 units of it, with a radius of 150 units, 15 rabbits at most and one more every 5 s. The rabbits go after the people and hit them, and the people do not defend themselves. One run each; the ticks are the bounds of classes of a power of two, in ms.

| People | Spawners | CPU (cores) | RSS (MB) | Tick p50 | Tick p99 | Tick longest | KB/s for a player |
|---|---|---|---|---|---|---|---|
| 50 | 0 | 0.10 | 22 | 0.5 | 2 | 2.8 | 18 |
| 50 | 10 | 0.16 | 24 | 2 | 4.1 | 3.3 | 65 |
| 50 | 30 | 0.31 | 26 | 8.2 | 16.4 | 9.1 | 156 |
| 50 | 50 | 0.48 | 29 | 16.4 | 32.8 | 19.1 | 199 |
| 100 | 0 | 0.16 | 26 | 0.5 | 4.1 | 4.0 | 34 |
| 100 | 10 | 0.24 | 28 | 4.1 | 4.1 | 4.6 | 80 |
| 100 | 30 | 0.44 | 32 | 8.2 | 16.4 | 10.6 | 176 |
| 100 | 50 | 0.68 | 34 | 16.4 | 32.8 | 19.7 | 271 |
| 150 | 0 | 0.23 | 31 | 1 | 4.1 | 5.0 | 51 |
| 150 | 10 | 0.34 | 33 | 4.1 | 8.2 | 5.8 | 96 |
| 150 | 30 | 0.56 | 37 | 8.2 | 16.4 | 11.1 | 191 |
| 150 | 50 | 0.80 | 42 | 32.8 | 32.8 | 21.1 | 283 |

- With no spawner, the version with monsters and the one without give the same numbers in all three crowds (CPU, ticks, bytes); the time between two ticks that the players see is 50.0 ms at the median and 52 to 53 ms at p99 in both, which is the jitter of the players' own processors.
- CPU, the tick and the bytes grow with the number of spawners, about in a line: 50 spawners (750 rabbits at most) take 0.8 core and a tick of 21 ms at most, in a period of 50 ms. The time between two ticks that 150 people see goes from 53 ms (p99, no spawner) to 58 ms (p99, 50 spawners).
- The bytes grow 5 to 6 times with 50 spawners: each rabbit that moves is told to everyone who sees it.
- No connection was closed, no command refused and no warning logged in the 15 runs.
