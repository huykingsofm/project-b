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
| `-addr` | `:8080` | where it listens: the WebSocket is at `/ws` and `GET /healthz` answers `ok`; the server gives no picture: the client reads them from the catalog ([world file](world_file.md#the-catalog)) |
| `-tick` | `50ms` | the tick of the engines whose state says none (the coordinator), and the window in which the commands of a connection are counted, which the clients are told in `Welcome`; the world, the zones and the zonelayers have the ticks that the [world file](world_file.md) gives |
| `-seed` | `1` | the seed of a new cluster; a cluster that is made again has to be started with the seed it was made with, or the replay refuses it |
| `-environment` | `production` | `development` makes temporary accounts too (`Hello.temporary`); `production` refuses them with 4002 ([accounts](../plan/en/accounts.md)); any other value stops the start |
| `-accounts-database` | `<dir>/accounts.sqlite3` | the file of sqlite3 of the accounts (`authsqlite`), made when it is not there |

It prints `listening <address>` on the standard output when it takes connections, and the log on the standard error.

## How it starts

1. It reads the world file and checks it (every declared variable has a value and no other is named), and makes the config store from it.
2. It opens the accounts (`authsqlite.Open`), and makes what the cluster needs before it exists: the store of the published states, the directory of the characters, the sender of the released characters (on the accounts, through `gameAccounts`), the game of the delivery, and the hub (the emitter of every engine).
3. A `-dir` that holds the log of an engine is a cluster that ran: it is cut to the recovery line and replayed (`replay.Recover`), then handed over (`Handover`). One that holds none is a new cluster: the coordinator engine makes the world, and `worldfile.File.Make` makes the world of the file ([world file](world_file.md)). The configuration of the file is loaded first, and it must give every variable: the store, the initial configuration of the cluster and the values that `Welcome` tells the clients all come from it (a `-dir` that holds a cluster is replayed with the same file).
4. The cluster is given to the senders of commands, and `settleWhoWasPlayed` reads the directory from the copies that the engines published: who plays whom, which characters are hidden, and where each character is. Each player is linked to its character again in the accounts (the link may not have been written before the server stopped). No connection holds any player now, so every character that a person played in a zonelayer is hidden when its account is a guest, and removed otherwise. Then every temporary account is deleted.
5. The hub, the gateway, the HTTP server and the cluster run, and the engines are sent the real time ([below](#the-real-time)).

## The real time

An engine has no clock of its own: time inside it is its tick (R9). What it tells a client of a time is real time, worked out from a clock that is sent to it: `clockgamecluster.ClockSyncer` sends every world, zone, zonelayer and hidden engine of the cluster the time now (`WorldClockSyncCommand`, `ZoneClockSyncCommand`, `ZoneLayerClockSyncCommand`, `HiddenClockSyncCommand`, with `UnixMs`) when the server starts, new or made again from its logs, and every hour (`clockSyncPeriod`). The engine keeps it in its state (`state.Clock{UnixMs, Tick}`: the time and the tick it came at), so it is in the event log and a replay reads the same time; the time of a tick is the time of the clock plus the ticks since, times the length of a tick (`UnixMsAt`). An engine that is made between two syncs (a zone, a zonelayer, the hidden engine) is made with the clock of the engine that asked for it. The hidden engine reads the time to take the time that a character was hidden off its cooldowns and its modifiers ([hidden](action/hidden.md)). An engine whose queue is full misses one sync and is logged; it is sent the time again at the next. A sync may move the time by a few milliseconds, when the ticks ran a little slower or faster than the real time, and nothing smooths it.

## How it stops

On SIGINT or SIGTERM, in this order, so that nothing is lost: the HTTP server takes no new connection; the gateway closes every connection with 4005, and the server waits a moment for the close frames; the cluster stops (an engine stops where it is, and is made again from its checkpoint and its log); the hub stops; the event log and the checkpoints are closed. The exit code is 0, and 1 when the cluster or the HTTP server failed.

## Tests

`main_test.go` builds the program and runs it as a process: a player logs in, enters, walks and is told when the server stops, on a directory that the server makes; a guest that leaves and logs in again with its token comes back to its character, at its place; a server that starts again on its directory keeps the world, removes the character of the temporary account of the last run, hides the one of the guest, which comes back at its place when it logs in again, and never gives an ID twice; a server that cannot start says why.
