# Benchmarks of the checkpoint

Conventions and how to run: [index](index.md). Behavior: [checkpoint](../checkpoint.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkTakeCheckpointZoneLayer`, `BenchmarkEncodeCheckpointZoneLayer`, `BenchmarkRestoreZoneLayer` | `server/game` | taking the checkpoint of a zonelayer with 150 characters with an inventory of 20 slots each, 150 items on the ground and 150 actions that wait for a later tick between two ticks (`Engine.Checkpoint`: a clone of all of it), encoding it, and reading it and making an engine from it |
| `BenchmarkTakeCheckpointWorld`, `BenchmarkEncodeCheckpointWorld`, `BenchmarkRestoreWorld` | `server/game` | the same for the world with 2,000 players, and the 1,000 private messages it keeps |
| `BenchmarkHashZoneLayerWithWhatItWaitsFor`, `BenchmarkHashZoneLayerState` | `server/game` | the hash of the engine (its state and what it waits for), and of the state alone |
| `BenchmarkHashWorld` | `server/game` | the hash of the engine of that world |
| `BenchmarkCloneZoneLayer`, `BenchmarkCloneWorld` | `server/game` | the clone that every engine publishes at the end of every tick, for comparison |
| `BenchmarkStepZoneLayer`, `BenchmarkStepZoneLayerTakingACheckpoint` | `server/game` | a tick of that zonelayer with nothing sent to it, without a checkpoint and with one taken at the tick and handed to a writer that writes nothing: the difference is what the goroutine of the engine pays for a checkpoint |
| `BenchmarkStepWorld`, `BenchmarkStepWorldTakingACheckpoint` | `server/game` | the same for that world |
| `BenchmarkWriteFileZoneLayer`, `BenchmarkWriteFileWorld` | `platform/journal/checkpoint` | writing the file of a checkpoint of 8.3 KB and of 122 KB, synced to the disk: what the writer pays for each besides encoding it |

## Results

| Benchmark | ns/op | B/op | allocs/op | Size written |
|---|---|---|---|---|
| TakeCheckpointZoneLayer | 66,500 | 155,500 | 510 | |
| EncodeCheckpointZoneLayer | 53,000 | 63,000 | 18 | 16.2 KB |
| RestoreZoneLayer | 348,000 | 443,300 | 1,372 | |
| CloneZoneLayer | 56,100 | 142,700 | 350 | |
| HashZoneLayerWithWhatItWaitsFor | 33,400 | 14,500 | 308 | |
| HashZoneLayerState | 30,100 | 14,400 | 301 | |
| TakeCheckpointWorld | 128,000 | 427,000 | 42 | |
| EncodeCheckpointWorld | 135,000 | 293,700 | 24 | 50.4 KB |
| RestoreWorld | 724,000 | 895,400 | 3,186 | |
| CloneWorld | 133,000 | 426,900 | 39 | |
| HashWorld | 4,900 | 96 | 6 | |
| StepZoneLayer | 58,000 | 120,500 | 365 | |
| StepZoneLayerTakingACheckpoint | 88,000 | 137,000 | 608 | |
| StepWorld | 156,000 | 427,400 | 42 | |
| StepWorldTakingACheckpoint | 155,000 | 428,000 | 54 | |
| WriteFileZoneLayer | 2,770,000 | 1,542 | 19 | 8.3 KB |
| WriteFileWorld | 3,103,000 | 1,510 | 19 | 122 KB |

## Reading

- **The tick a checkpoint is taken at:** 30 µs more for the zonelayer (88 against 58 µs) and nothing to see for the world (155 against 156 µs). Most of it is the hash of the engine, which the log has at that tick (30 µs for the zonelayer with the slots of its characters, 5 µs for the world); the rest is the clone of the scheduler (150 actions for the zonelayer: one allocation each), of the random numbers and of what the peer knows. The state is the clone that is published anyway. Once a period (600 ticks), so at most 0.3 percent of a tick of 45 ms on the tick it is taken at, and nothing on the others.
- **Taking a checkpoint between two ticks** (`Engine.Checkpoint`) is a clone of the state and of the rest: 56 µs for the zonelayer, 128 µs for the world, about what the clone of the state costs alone. It is done once, at the handover of a recovery, not on a tick.
- **Encoding is on the goroutine of the writer:** 48 µs and 15.7 KB for the zonelayer, 0.13 ms and 50 KB for the world; 0.1 and 0.3 percent of a tick of 45 ms, on no tick. The inventories are in the zonelayer now: 20 slots of each of its 150 characters are about 8 KB of it (and 4 bytes each say they wear nothing and have no modifier), and the world, which held 2,000 inventories, went from 123 KB to 50 KB. The zonelayer was 8.5 KB before an entity ID was written as a small number: the 150 actions that remove an item wait with the ID of the item entity, which was 9 bytes with the type of its state in it and is 1 byte now, so the scheduler is 780 bytes where it was 2,130.
- **Writing a file is 2.8 to 3.1 ms, nearly all of it the two syncs** (the file, then the directory), on WSL2: the size changes little. One writer for a cluster of 2,000 players (14 engines) spends some 40 ms in a period of 600 ticks, off the ticks of the engines; the queue holds what comes while it waits. A run of this table once found 8.4 to 9 ms on the same code; it was the disk of the machine at that time, and the run was done again.
- **A tick of the world is 156 µs with nothing sent to it,** most of it the clone it publishes (133 µs). The hash of the engine is worked out only at the ticks the log records it at (every 20 ticks, and at a checkpoint), so a tick pays it once in 20 on average.
- **The clone is the cost to look at, not the checkpoint.** Every engine clones its state at the end of every tick to publish it, and a checkpoint is about one such clone a period of ticks apart. A zonelayer clones the inventory of each of its characters at every tick; the owner of the published copy can make it cheaper (copy only what changed, or share the inventories that did not).
- **Encoding is 315 to 375 MB/s:** about 65 ns for each value, in line with small numbers in varints and one call through an interface for each entity and action. A buffer of the size that is written would take 10 percent off the world and nothing off a zonelayer (tried: a zonelayer got slower, because a large buffer must be cleared); it is not worth doing before a measured need.
- **Reading is 4 to 7 times slower than encoding** and allocates a value for each entity, character and action. It happens once, at startup: about 3 ms for the whole cluster.
- **The hash:** what the engine waits for and what only it and its peer know add about 2 µs to a zonelayer, and the hash is taken every 20 ticks. The scheduler hashes its ticks in the order it keeps them, with no sort. The hash of the state allocates once for each entity (301): the hasher is given to each entity through an interface and goes to the heap; the owner of the hash of the state can take it off.
- **Storage, which the archive job will see:** one checkpoint of every engine of this cluster is about 220 KB. Nothing is deleted, so a period of 600 ticks at 10 ticks a second is about 13 MB an hour, 0.3 GB a day, before any compression.
