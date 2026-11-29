# The client

`client/`. The web client of the game: it logs in as a guest, enters the world, and shows what the server tells it. It is a demo of what the server does today (walking, the normal attack, chat); the design and its limits are in [plan/en/client.md](../plan/en/client.md). The server is in [server](server.md), the protocol in [protocol](protocol.md).

## Run it

```
go run ./server/cmd/game -dir /tmp/game          # the server, on :8080
cd client && npm ci && npm run dev               # the client, on http://localhost:5173
```

Open the address that Vite prints, give a name, and enter. Open it again in another window to see two players. `GAME_SERVER=http://host:port npm run dev` points `/ws` at another server.

| Input | Does |
|---|---|
| WASD or the arrows | walks, in the eight directions (a `Move` of 2 ticks, sent again while the key is held) |
| click on another character | the normal attack on it (`Attack`) |
| Enter, then text, Enter | chat in the zonelayer; `/z text` chats in the zone |

## The layers

```
app        main.ts wires everything; session.ts makes a player that is logged in and in the world
 ├─ ui         DOM: login, status line, chat
 ├─ render     PixiJS: the scene, the art, the projection of the ground
 └─ input      keys into Move commands at the pace of the server
game       Decoder (a state or an event into the model), commands (the messages a player gives)
world      the model: entities of each zonelayer, the zones with their walls, the chat
sync       Sync: a state and the frames after it as one stream, for each engine
net        Connection (login, seq, ping, frames), Transport (the port), the close codes
proto      the TypeScript that buf makes from proto/ (make client-proto)
```

- `net`, `sync`, `world` and `game` know nothing of the browser. A `Transport` is given to `Connection`: a `WebSocket` in the browser (`net/webSocketTransport.ts`), the `ws` package in the tests.
- `Connection.listen` is called after `login`, and the frames that came in between wait for it: the server sends the first `Subscribed` right after `Welcome`.
- The player's character is read from the state of the zonelayer (`viewer_character_id`), not from the event `PlayerJoined`: when what the player subscribes to in the world changes, the client drops the frames that came before the new state, and the event with them.
- A position is the one the server last said, with the one before it; the scene shows the move over one tick. There is no prediction yet.
- The ground is drawn tilted: `render/projection.ts` is the only place that knows the ratio (0.625) between a unit of y and a unit of x.

## The art

`public/assets/` holds the images that the demo draws, copied from the draft of the owner: nine views of the bodies (a sheet of 5 by 4 cells of 96 pixels each; the demo uses the first row, a base for each `character_id % 5`), and `tiles.webp` (a tree stands on each wall tile). The effect of the normal attack is drawn on a canvas by `render/magic.ts`.

## Tests

`npm test` (vitest): `sync` (the cases of the protocol), `decoder`, `projection`, `moves`, and `server.test.ts`, which builds `server/cmd/game`, runs it, and logs two clients in: they enter, walk, attack and chat, a bad command is refused, and the server is stopped. `make client-ci` runs the packages, the check that the TypeScript of the protocol is what `buf` makes, the type check, the tests and the build; it is not part of `make ci`.
