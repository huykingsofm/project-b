# Gateway

`server/gateway`, with the login in `server/service/auth`. The network face of the server: it takes a WebSocket from a client, logs it in, gives the game the commands it sends, and writes what the delivery gives its connection as frames. It knows nothing of the game: a command or an event is bytes. Design and reasons: [decisions](../plan/en/decisions.md#how-events-reach-clients), [protocol](../plan/en/protocol.md); the frames: [protocol](protocol.md); the hub that gives them: [delivery](delivery.md).

## Entry points

| Call | What it does |
|---|---|
| `gateway.New(config, hub, accounts, world)` | makes a `Server`; the hub is a `gateway.Hub` (a `*delivery.Hub` is one), the accounts are `*auth.Service`, the world is a `gateway.World` |
| `server.ServeHTTP(w, r)` | makes a WebSocket of the request (the library is `gws`) and serves it until it ends; mount it at a path of the server |
| `server.Run(ctx)` | closes the connections that are silent, and when the context ends closes every connection with `CloseStopping` |
| `auth.New(store)`, `service.LoginGuest(name)`, `service.LoginToken(token)` | a player from the name of a guest or from a token; `ErrBadName`, `ErrBadToken`; `authmemory.New()` keeps them in memory |

## What the game gives (`gateway.World`)

| Method | Called |
|---|---|
| `ClaimsOf(player) []ClaimKey` | once for a connection, when it has logged in: the claims it takes with `hub.Takeover`, so a connection of a player that is held by an older one closes it (4006) and the game is told nothing of the claims taken |
| `Command(claims, message) RefusalCode` | for each command that is within the limits: the bytes of a `game.v1.ClientMessage` and the claims of the connection; 0 takes it, and any other code is sent to the client as a `Refusal` with the `seq` of the command (the codes from `RefusalGameFrom` are the game's) |

## A connection

| Step | What happens |
|---|---|
| 1 | a socket opens; the client has `HelloTimeout` to say `Hello`, or it is closed with 4000 |
| 2 | `Hello`: another version is 4001, credentials that `auth` refuses are 4002; a good one makes the connection of the hub, takes its claims and answers `Welcome` (the version, `TickPeriod`, the token and the limits) |
| 3 | a frame that is not valid, too large, or comes before `Hello`, or a second `Hello`, is 4000 |
| 4 | `Ping` is answered with `Pong`; `StateRequest` goes to `hub.RequestState`; a `GameCommand` is counted in the window of a tick: over `MaxCommandsPerTick` it is refused (`RefusalTooFast`, with its `seq`), and a client that is over the limit in 5 windows in a row is closed with 4004 |
| 5 | a goroutine of the session reads what the hub gives the connection and writes each frame with `WriteAsync` (`frames.AppendServerFrame`); more than `MaxPendingFrames` frames waiting to be written is 4003 |
| 6 | the clock of a sync: `SubscribedFrame` starts it for an engine and `StateReadyFrame`, `StateRefusedFrame` or `UnsubscribedFrame` stops it; `SyncTimeout` is 4007 |
| 7 | a connection that sends nothing for two `HeartbeatPeriod` is closed with 4008 |
| 8 | the close of a connection that the hub closed has the code of its reason: `ErrQueueFull` 4003, `ErrReplaced` 4006, `ErrHubStopped` 4005; a close frame that the client does not answer in `CloseGrace` is followed by the close of the socket |

## Tests

`gatewaytest` is a gateway for tests: a hub of the toy game of the delivery, the accounts in memory, a `World` that records the commands and refuses as it is told, and a `Client` that follows the protocol (it keeps the frames of the server, and can stop reading). The tests dial a server of `httptest` with it.

- Benchmarks: [gateway](benchmark/gateway.md).
