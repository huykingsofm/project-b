# Load benchmark of the server and the client

Conventions and how to run the others: [index](index.md). What it measures: [sight](../sight.md), [delivery](../delivery.md).

`tools/loadbench` starts a server of each of two versions on the same world, pinned to the processors it is given, with the players on other processors, and measures what the server uses and what the players see. The old version is a commit of git, built by the tool, or a binary that was built before (`-out/old/game`; `-old-sight` when it has sight too). The new version is the working tree.

```
go run ./tools/loadbench -out .tmp/loadbench -cores 1,2,4 [-old-sight] [-only churn-500] [-skip-client] [-rabbit-visibility all]
```

## What is measured

| Measure | How |
|---|---|
| CPU of the server, and in its busiest second | `/proc` of the server, over the measure; as cores and as a share of the cores it was given |
| Memory | RSS when the server started, at the end and the most held |
| Tick of the zonelayer | what the server logs (`engine.log_tick_times_every_ticks`): the classes of all its lines added together, and from them p50, p80, p90, p95, p99 and p99.9, and the longest tick. Each percentile is the upper bound of a class of a power of two of microseconds (1, 2, 4, 8 ms...), so it is the next power of two above the time that it stands for, and a ratio between two of them is rough |
| Time between two ticks for a player | 20 watched players: how late the server is as they see it; p50, p80, p90, p95, p99, p99.9 and the longest, as the times themselves |
| Bytes and frames sent | counted by the players, as KB/s for a player |
| Closes, refusals, warnings | connections that the server closed, commands refused, warnings and errors in the log |
| The client | real clients in node (`client/bench`): CPU, heap, entities held, decoder failures |

The server has 1, 2 and 4 of the processors 0, 2, 4 and 6, and the players the processors 8 to 11. A run is 25 s of warm-up and 25 s of measure, on the map of world 1 with no water.

## Scenarios

| Name | Players |
|---|---|
| `spread-150`, `spread-500`, `spread-1000` | a place each anywhere on the map, walking about it |
| `hotspot-500` | all within 250 units of the spawn, in one crowd |
| `idle-500` | enter the world and stand still |
| `churn-500` | spread, and each second 10 of them (not the 20 that are watched) leave and are replaced by others that enter the world |
| `groups-500-5`, `groups-500-20`, `groups-500-100` | spread, with the players in groups of 5, 20 or 100 that share their sight (the bots send the number of their group in `CreateCharacter`) |
| `hotspot-50`, `hotspot-100`, `hotspot-150` | the crowd of `hotspot-500`, smaller |
| `hotspot-<people>-spawners-<count>` | the same, with 10, 30 or 50 spawners of rabbits at places by chance round the crowd (the new version only: [monster](monster.md)) |

## Results

Each cell is one run, of both versions in the same session. The old version is the one with the cells of the grid as channels (the branch before the circle of sight), the new one the circle of sight by position. KB/s is for a player; the ticks are the p50, p99 and p99.9 of the zonelayer in ms, which are the bounds of classes of a power of two, so a ratio between two of them is rough.

| Scenario, cores | CPU old | CPU new | KB/s old | KB/s new | RSS old | RSS new (MB) | Tick old | Tick new |
|---|---|---|---|---|---|---|---|---|
| spread-500, 1 | 0.50 | 0.43 | 38 | 16 | 62 | 59 | 1 / 2 / 2 | 2 / 4 / 4 |
| spread-500, 4 | 0.68 | 0.51 | 38 | 13 | 62 | 57 | 1 / 8 / 16 | 2 / 8 / 16 |
| spread-1000, 1 | 0.98 | 0.98 | 61 | 40 | 159 | 216 | 1 / 4 / 4 | 4 / 8 / 8 |
| spread-1000, 4 | 1.06 | 0.82 | 32 | 12 | 98 | 93 | 1 / 8 / 33 | 4 / 16 / 33 |
| hotspot-500, 1 | 0.74 | 0.72 | 181 | 155 | 79 | 63 | 1 / 1 / 2 | 2 / 2 / 4 |
| hotspot-500, 4 | 0.90 | 0.94 | 140 | 143 | 70 | 63 | 1 / 4 / 8 | 2 / 8 / 8 |
| churn-500, 1 | 0.59 | 0.54 | 57 | 27 | 70 | 57 | 1 / 2 / 2 | 2 / 4 / 4 |
| churn-500, 4 | 0.85 | 0.65 | 57 | 23 | 66 | 55 | 1 / 8 / 16 | 2 / 16 / 16 |

- The client uses 5.0 ms of CPU a second against 7.4 for the old one in this session.
- A server on one processor with 1,000 players is full in both versions (0.98 of a core); there the longest tick of the new version is 53 ms, over its period, and it holds more memory.
- Hotspot with 4 processors varies much from one run to the next (CPU 0.81 to 1.09, bytes 86 to 155 KB/s for the same code), since the crowd gathers differently each time.
- `churn-500` has no close, refusal or warning in either version.

## Reading

- **The bytes that a player is given are 40 to 70 percent fewer** except in the crowd that stands in one place, where everyone sees everyone.
- **The server uses about the same processor, or less,** though the tick of the zonelayer is 2 to 4 times longer, since each move works out who comes into sight and who leaves it. The tick stays far below the 50 ms of its period, except for the server that is full.
- **Whole cells matter for the crowd that stands in one place:** the median tick of `hotspot-500` fell from 8 ms to 2 ms with one processor when a cell that lies wholly inside the sight was taken as it is.

## Groups that share their sight

`spread-500` with the players in groups of 5 and of 20, 1 and 4 processors, one run of each. The old version is the server before groups (`main`), which ignores the group that the bots send, so it is the same crowd with no group: the column that the new one is read against. The ticks are the bounds of classes of a power of two.

| Scenario, processors | CPU old | CPU new | KB/s old | KB/s new | Tick p50 old | Tick p50 new | Tick p99.9 old | Tick p99.9 new |
|---|---|---|---|---|---|---|---|---|
| spread-500, 1 | 0.42 | 0.42 | 16.5 | 16.4 | 2 | 2 | 8 | 4 |
| groups-500-5, 1 | 0.42 | 0.52 | 16.4 | 56.4 | 2 | 8 | 4 | 16 |
| groups-500-20, 1 | 0.42 | 0.58 | 16.4 | 107.8 | 2 | 4 | 4 | 8 |
| groups-500-5, 4 | 0.54 | 0.70 | 15.8 | 56.4 | 2 | 8 | 16 | 16 |
| groups-500-20, 4 | 0.55 | 0.58 | 16.4 | 62.5 | 2 | 4 | 16 | 16 |

- **A server with no group costs what it did:** `spread-500` on one processor is 0.42 cores in both, with the same bytes and ticks (on 4 processors the bytes of the old run, 9.8 KB/s, are lower than in every other run of the same crowd, which is a difference of the crowd and not of the code).
- **A player is given 3.4 times the bytes with groups of 5 and 3.8 to 6.6 times with groups of 20** (more on one processor, where the crowd gathers differently), as the benchmark of the tick says ([sight](sight.md)).
- **The processor of the server is 1.06 to 1.4 times as much,** and the tick of the zonelayer is 2 to 4 times as long (4 to 8 ms at its median, against a period of 50 ms): working out who sees what for a group looks at the characters that see the position, which a character that sees by itself does not. The time between two ticks that a player sees does not change (p99.9 within 8 percent), and there is no close, refusal or warning.
- Each cell is one run: the figures vary from one run to the next as in the other scenarios, and the tick is rough since it is a class of a power of two.

## The memory of a server that is full

At 1,000 players on one processor (spread-1000) the server uses 216 MB at the end and 309 MB at most, against 159 and 244 MB for the old version (285 and 353 MB before the blocks of the hub shared their entries). With 2 or 4 processors it uses as much or less (99 against 115 MB, 95 against 97 MB).

- In the profile that found this (taken every 6 s, before the blocks shared their entries), the heap of the server that is alive was 100 to 155 MB for the new version and 53 to 93 MB for the old one. The resident memory is about twice that, as the collector lets the heap grow to twice what is alive before it collects.
- What is alive at most in the new version is what a tick makes: the events of sight (`EntityEnteredSight` with the whole entity, and the lists of characters of each), the events of the tick that wait for the hub, and the lists of the characters that see an entity, which a move copies for the body it belongs to. With one processor the server is full (0.98 core), the tick has p99 of 65 ms against the 50 ms of its period, and what an engine emits waits in a queue that has no limit.
- Most of what was allocated was the blocks of the hub: `Block.add` was 61 percent of the bytes (11.9 GB in a run), since each connection has a block of its own for each tick and a move was copied into the block of every character that sees it, where the old version shared one block among the connections of a cell. A block now holds the numbers of its events and refers to entries that are encoded once.
