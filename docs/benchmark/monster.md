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
| 100 | 0 | 218 | 261,183 | 706 |
| 100 | 20 | 230 | 276,654 | 705 |
| 500 | 0 | 1,244 | 641,770 | 3,099 |
| 500 | 20 | 1,443 | 642,251 | 2,875 |

## Reading

- **A rabbit costs about 2.4 us of a tick** when it patrols (the action that runs every 20 ticks, and the steps of the walks that it sets), and about 2.9 us with people to go after: 500 rabbits and 20 people are 1.4 ms of the 50 ms of a tick. What the delivery adds (each move is told to the characters that see it) is in [sight](sight.md) and [load](load.md).
- A way is worked out (`TileMap.FindPath`, [path](path.md)) when a rabbit goes after a person or goes back; on an open map it is the straight stretch, which costs little.

## Load benchmark

`tools/loadbench` ([load](load.md)), 4 processors for the server, the rabbits seen by everyone (`-rabbit-visibility all`; `monster.rabbit.stats.visibility` is `"all"`), the scenarios `hotspot-<people>` (the version with no monsters and the one with them) and `hotspot-<people>-spawners-<count>` (the new version only): the people stand within 250 units of the spawn point, and each spawner is at a place by chance within 650 units of it, with a radius of 150 units, 15 rabbits at most and one more every 5 s. The rabbits go after the people and hit them, and the people do not defend themselves. One run each; the ticks are the bounds of classes of a power of two, in ms.

| People | Spawners | CPU (cores) | RSS (MB) | Tick p50 | Tick p99 | Tick longest | KB/s for a player |
|---|---|---|---|---|---|---|---|
| 50 | 0 | 0.10 | 22 | 0.5 | 2 | 2.8 | 18 |
| 50 | 10 | 0.13 | 24 | 1 | 4.1 | 4.2 | 66 |
| 50 | 30 | 0.17 | 28 | 2 | 4.1 | 3.9 | 131 |
| 50 | 50 | 0.19 | 30 | 4.1 | 4.1 | 5.0 | 169 |
| 100 | 0 | 0.16 | 26 | 0.5 | 4.1 | 4.0 | 34 |
| 100 | 10 | 0.21 | 29 | 2 | 4.1 | 4.4 | 83 |
| 100 | 30 | 0.28 | 32 | 4.1 | 4.1 | 3.9 | 181 |
| 100 | 50 | 0.30 | 37 | 4.1 | 8.2 | 4.8 | 221 |
| 150 | 0 | 0.23 | 31 | 1 | 4.1 | 5.0 | 51 |
| 150 | 10 | 0.31 | 34 | 2 | 4.1 | 5.4 | 100 |
| 150 | 30 | 0.39 | 39 | 4.1 | 4.1 | 4.4 | 194 |
| 150 | 50 | 0.46 | 47 | 4.1 | 8.2 | 6.1 | 290 |

Rabbits seen by the ones whose sight reaches them (`monster.rabbit.stats.visibility` `"sight"`), the same session, to compare with:

| People | Spawners | CPU (cores) | RSS (MB) | Tick p50 | Tick p99 | Tick longest | KB/s for a player |
|---|---|---|---|---|---|---|---|
| 50 | 10 | 0.16 | 25 | 2 | 4.1 | 3.7 | 67 |
| 50 | 30 | 0.27 | 29 | 8.2 | 16.4 | 10.1 | 120 |
| 50 | 50 | 0.43 | 33 | 16.4 | 32.8 | 20.3 | 164 |
| 100 | 10 | 0.24 | 29 | 4.1 | 4.1 | 4.4 | 83 |
| 100 | 30 | 0.45 | 36 | 8.2 | 16.4 | 11.2 | 182 |
| 100 | 50 | 0.62 | 38 | 16.4 | 32.8 | 20.1 | 228 |
| 150 | 10 | 0.34 | 35 | 4.1 | 8.2 | 5.4 | 98 |
| 150 | 30 | 0.57 | 43 | 8.2 | 16.4 | 11.5 | 194 |
| 150 | 50 | 0.82 | 53 | 32.8 | 32.8 | 21.4 | 294 |

- With no spawner, the version with monsters and the one without give the same numbers in all three crowds (CPU, ticks, bytes); the time between two ticks that the players see is 50.0 ms at the median and 52 to 53 ms at p99 in both, which is the jitter of the players' own processors.
- With the rabbits seen by everyone the CPU and the tick are about half of those with sight, or less: 50 spawners (750 rabbits at most) take 0.46 core and a tick of 6 ms at most for 150 people, against 0.82 core and 21 ms. A rabbit that all see is not worked out against the sight of anyone when it moves (who comes into sight and who leaves it); it is told to everyone. The time between two ticks that 150 people see is 62 ms (p99, 50 spawners), 61 ms with sight.
- The bytes are the same in both, because in this crowd everyone is within 250 units of the spawn point and sees every rabbit by sight too. They do not show the cost of telling everyone: when the players are spread over the map, a rabbit that all see is told to every connection and one that is seen by sight only to a few. That is not measured here; see [sight](sight.md) and [load](load.md) for the crowds that are spread.
- The bytes grow 5 to 6 times with 50 spawners: each rabbit that moves is told to everyone who sees it.
- No connection was closed, no command refused and no warning logged in the 18 runs of rabbits.
