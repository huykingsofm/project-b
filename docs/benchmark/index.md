# Benchmarks

The results of the benchmarks, as of the code now. Rule: [ways of working](../../plan/rule/ways-of-working.md).

## Files

| File | Benchmarks | Code |
|---|---|---|
| [move.md](move.md) | the path of a move: `TileMap.Reach` and `State.MoveEntity` | `sim/tilemap`, `sim/state/zonelayer` |
| [path.md](path.md) | the way that the server works out for a character that moves by itself, in a window and in the whole map | `sim/tilemap` |
| [monster.md](monster.md) | one tick of the cluster with rabbits that patrol, alone and among people | `server/game` |
| [client_pathfinding.md](client_pathfinding.md) | the way that the client works out on the map of world 1 | `client/src/game/pathfinding.ts` |
| [client_predict.md](client_predict.md) | the character that the client draws from what the player did | `client/src/predict/` |
| [logging.md](logging.md) | a log call and the encoding of a batch | `shared/logging` |
| [sight.md](sight.md) | one tick of a crowd through the delivery with and without sight, and the view of a viewer | `server/adapters/deliverygame/protobufencoder`, `sim/state/zonelayer` |
| [load.md](load.md) | the server and the client under a crowd of players, for two versions, on 1, 2 and 4 processors | `tools/loadbench`, `client/bench` |
| [bitset.md](bitset.md) | `bitset.Array` against `[]bool` | `shared/bitset` |
| [segmentlog.md](segmentlog.md) | appending to and reading the segment log | `shared/segmentlog` |
| [eventlog.md](eventlog.md) | recording and reading the event log in files | `platform/journal/eventlog` |
| [plan.md](plan.md) | filling a plan and finding actions in it | `platform/sim` |
| [codec.md](codec.md) | writing and reading a message with its actions | `platform/sim` |
| [replay.md](replay.md) | replaying a whole cluster run against its log, the recovery line with and without its cache, and the replay from tick 0 and from the checkpoints | `server/game` |
| [checkpoint.md](checkpoint.md) | writing, reading and hashing the checkpoint of an engine, taking it at a tick, and its file | `engine`, `platform/journal/checkpoint` |
| [actions.md](actions.md) | one `Apply` of each action of the world, a zone and a zonelayer | `server/game/sim/action` |
| [state_methods.md](state_methods.md) | each method of the three states that an action calls | `server/game/sim/state/*` |
| [router.md](router.md) | the send and the return of a message, and the send from many engines | `platform/runtime/router` |
| [channels.md](channels.md) | a send to a queue with no limit, from one and from many goroutines | `shared/channels` |
| [deliverygame.md](deliverygame.md) | the calls that the hub of the delivery makes to the game for an event and for a connection | `server/adapters/deliverygame` |
| [delivery.md](delivery.md) | one tick of one engine through the hub of the delivery, for 150 and 2,000 connections | `platform/runtime/delivery` |
| [protocol.md](protocol.md) | the bytes of an event and of a state, and the frame of a tick for a connection | `server/adapters/deliverygame/protobufencoder`, `server/gateway/frames` |
| [gateway.md](gateway.md) | one tick through the gateway for 150 and 2,000 connections, and the four WebSocket libraries as its server (the numbers that chose `gws`; the tool that measured them was removed) | `server/gateway` |
| [cores.md](cores.md) | zonelayers in parallel on 1, 2 and 4 CPUs, and the single-goroutine benchmarks on 1 and 2 | `server/game` |

## Run

- Command: `go test -run xxx -bench <pattern> -benchmem -count 3 ./...`; for the benchmarks on more than one core add `-cpu 1,2,4`, and `taskset -c 0,1` before `go test` to leave the program two cores
- Directory to run it in:

| Benchmarks of | Directory |
|---|---|
| the simulation, the codec of messages | `platform/sim`, `server/game/sim` |
| logging | `shared/logging` |
| the bitset | `shared/bitset` |
| the segment log | `shared/segmentlog` |
| the event log | `platform/journal/eventlog` |
| the checkpoint | `server/game`, `platform/journal/checkpoint` |
| the replay and the recovery, the zonelayers in parallel | `server/game` |
| the actions | `server/game/sim/action` |
| the methods of the states | `server/game/sim/state/world`, `zone`, `zonelayer` |
| the router | `platform/runtime/router` |
| the delivery | `platform/runtime/delivery` |
| the adapter of the game | `server/adapters/deliverygame` |
| the protocol | `server/adapters/deliverygame/protobufencoder`, `server/gateway/frames` |
| the queue with no limit | `shared/channels` |
| the gateway | `server/gateway` |

- Record the median of the runs.

## Record

- Every file has the same sections: Benchmarks, Results.
- Benchmarks: name, the package it is in, what it measures.
- Results: the numbers of the latest run of every benchmark of the file, with `ns/op`, `B/op` and `allocs/op`.
- A change that could affect a benchmark runs it again and replaces the numbers in place. The history is in git.

## Environment

| Key | Value |
|---|---|
| CPU | AMD Ryzen 7 5800H, 12 threads |
| OS | Linux (WSL2) |
| Go | 1.27.4 |
