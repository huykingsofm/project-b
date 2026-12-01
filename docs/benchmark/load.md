# Load benchmark of the server and the client

Conventions and how to run the others: [index](index.md). What it measures: [sight](../sight.md), [delivery](../delivery.md).

`tools/loadbench` starts a server of each of two versions on the same world, pinned to the processors it is given, with the players on other processors, and measures what the server uses and what the players see. The old version is a commit of git, built by the tool, or a binary that was built before (`-out/old/game`; `-old-sight` when it has sight too). The new version is the working tree.

```
go run ./tools/loadbench -out .tmp/loadbench -cores 1,2,4 [-old-sight] [-only churn-500] [-skip-client]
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

## Results

Each cell is one run; the old version is the one with the cells of the grid as channels (`delivery-dedupe`), the new one the circle of sight by position with whole cells taken as they are. KB/s is for a player. Tick is the median of the zonelayer, in ms.

| Scenario, cores | CPU old | CPU new | KB/s old | KB/s new | Tick old | Tick new | RSS old | RSS new (MB) |
|---|---|---|---|---|---|---|---|---|
| spread-500, 1 | 0.50 | 0.41 | 37.7 | 15.7 | 1.0 | 2.0 | 63 | 58 |
| spread-500, 4 | 0.63 | 0.55 | 33.0 | 15.6 | 0.9 | 2.0 | 62 | 58 |
| spread-1000, 4 | 1.10 | 0.97 | 33.6 | 17.2 | 1.0 | 4.1 | 97 | 95 |
| spread-1000, 1 | 0.99 | 0.98 | 60.5 | 43.1 | 1.0 | 4.1 | 155 | 261 |
| hotspot-500, 1 | 0.74 | 0.75 | 181 | 155 | 1.0 | 2.0 | 77 | 77 |
| hotspot-500, 4 | 0.91 | 1.09 | 142 | 155 | 0.8 | 2.0 | 68 | 62 |
| churn-500, 1 | 0.60 | 0.56 | 56.8 | 27.3 | 1.0 | 2.0 | 67 | 58 |
| churn-500, 4 | 0.86 | 0.69 | 56.7 | 24.4 | 1.0 | 3.1 | 68 | 57 |

- The client uses 4.6 ms of CPU a second against 11.6 for the old one, and holds 4 to 14 percent fewer entities.
- A server on one processor with 1,000 players is full in both versions (0.98 of a core); the new one holds more memory there.
- Hotspot with 4 processors: the figures of the new version vary much from one run to the next (CPU 0.81 to 1.09, bytes 86 to 155 KB/s for the same code), since the crowd gathers differently each time.
- `churn-500` has no close, refusal or warning in either version; the longest tick of the new version is 11 to 17 ms with 2 and 4 processors, against 1 to 12 ms for the old.

## The memory of a server that is full

At 1,000 players on one processor (spread-1000) the server uses 285 MB at the end and 353 MB at most, against 154 and 236 MB for the old version. With 2 or 4 processors it uses as much or less (99 against 115 MB, 95 against 97 MB).

- The heap of the server that is alive (a profile of it, taken every 6 s) is 100 to 155 MB for the new version and 53 to 93 MB for the old one. The resident memory is about twice that, as the collector lets the heap grow to twice what is alive before it collects.
- What is alive at most in the new version is what a tick makes: the events of sight (`EntityEnteredSight` with the whole entity, and the lists of characters of each), the events of the tick that wait for the hub, and the lists of the characters that see an entity, which a move copies for the body it belongs to. With one processor the server is full (0.98 core), the tick has p99 of 65 ms against the 50 ms of its period, and what an engine emits waits in a queue that has no limit.
- Most of what is allocated is the blocks of the hub: `Block.add` is 61 percent of the bytes (11.9 GB in a run), since each connection has a block of its own for each tick and a move is copied into the block of every character that sees it, where the old version shared one block among the connections of a cell.

## Reading

- **The bytes that a player is given are 40 to 60 percent fewer** except in the crowd that stands in one place, where everyone sees everyone.
- **The server uses about the same processor, or less,** though the tick of the zonelayer is 2 to 4 times longer, since each move works out who comes into sight and who leaves it. The tick stays far below the 50 ms of its period.
- **Whole cells matter for the crowd that stands in one place:** the median tick of `hotspot-500` fell from 8 ms to 2 ms with one processor when a cell that lies wholly inside the sight was taken as it is, and the processor from 0.84 to 0.75 core.
