# The server

`server/cmd/game`. The program that runs the game: it makes the engines, connects the delivery of events and the gateway to them, and listens for clients. It is the only code that imports the adapters and wires the pieces (R1).

```
go run ./server/cmd/game -dir /var/lib/game -world test/world-test-small.json -addr :8080
```

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `-dir` | (required) | the directory of the event log and the checkpoints of the engines |
| `-world` | (required) | the file that defines the world: the configuration, and the zones of a new cluster ([world file](world_file.md)) |
| `-addr` | `:8080` | where it listens: the WebSocket is at `/ws`, `GET /healthz` answers `ok`, and the clients are given the art of the world at `GET /world/art.json` and its pictures at `GET /world/assets/<path>` (none when the art has a `baseUrl`: the clients are told the address of the store) ([world file](world_file.md)) |
| `-tick` | `50ms` | the tick of the engines whose state says none (the coordinator), and the window in which the commands of a connection are counted, which the clients are told in `Welcome`; the world, the zones and the zonelayers have the ticks that the [world file](world_file.md) gives |
| `-seed` | `1` | the seed of a new cluster; a cluster that is made again has to be started with the seed it was made with, or the replay refuses it |

It prints `listening <address>` on the standard output when it takes connections, and the log on the standard error.

## How it starts

1. It reads the world file and checks it (every declared variable has a value and no other is named), and makes the config store from it.
2. It makes what the cluster needs before it exists: the store of the published states, the directory of the characters, the game of the delivery, the hub (the emitter of every engine), and the remover of guest characters.
3. A `-dir` that holds the log of an engine is a cluster that ran: it is cut to the recovery line and replayed (`replay.Recover`), then handed over (`Handover`). One that holds none is a new cluster: the coordinator engine makes the world, and `worldfile.File.Make` makes the world of the file ([world file](world_file.md)). The configuration of the file is loaded first, and it must give every variable: the store, the initial configuration of the cluster and the values that `Welcome` tells the clients all come from it (a `-dir` that holds a cluster is replayed with the same file).
4. The cluster is given to the senders of commands, and the directory is read from the copies that the engines published: who plays whom, and where each character is. Every character that a person played is asked to leave the world, since no connection holds any now.
5. The hub, the gateway, the HTTP server and the cluster run.

## How it stops

On SIGINT or SIGTERM, in this order, so that nothing is lost: the HTTP server takes no new connection; the gateway closes every connection with 4005, and the server waits a moment for the close frames; the cluster stops (an engine stops where it is, and is made again from its checkpoint and its log); the hub stops; the event log and the checkpoints are closed. The exit code is 0, and 1 when the cluster or the HTTP server failed.

## Tests

`main_test.go` builds the program and runs it as a process: a player logs in, enters, walks and is told when the server stops; a server that starts again on its directory keeps the world and takes out the character of the last run (the next character is not 1); a server with no `-dir` refuses to start.
