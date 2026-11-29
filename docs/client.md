# The client

`client/`. The web client of the game: it logs in as a guest, enters the world, and shows what the server tells it. It is a demo of what the server does today (moving to a point, the normal attack, chat); the design and its limits are in [plan/en/client.md](../plan/en/client.md). The server is in [server](server.md), the protocol in [protocol](protocol.md).

## Run it

```
go run ./server/cmd/game -dir /tmp/game -world world.json  # the server, on :8080
cd client && npm ci && npm run dev               # the client, on http://localhost:5173
```

Open the address that Vite prints, give a name, and enter. Open it again in another window to see two players. `GAME_SERVER=http://host:port npm run dev` points `/ws` at another server.

| Input | Does |
|---|---|
| right mouse on the ground | works out the way to the point and sends it (`MoveTo` with the points of the way) |
| right mouse on another character | the normal attack (`Attack`) when it is in range; out of range, goes to the nearest point from which the attack reaches (`MoveTo`) and attacks when it is there; a new `MoveTo` is sent when the target has moved far |
| A, then left mouse on another character | the same attack, with the circle of its range shown while A is aimed; Esc ends the aim |
| Enter, then text, Enter | chat in the zonelayer; `/z text` chats in the zone |

## The layers

```
app        main.ts wires everything; session.ts makes a player that is logged in and in the world; intent.ts turns what the player does into commands
 ├─ ui         DOM: login, status line, chat
 ├─ render     PixiJS: the scene, the art, the projection of the ground
 └─ input      the mouse and the keys on the screen, as they happen
game       Decoder (a state or an event into the model), commands (the messages a player gives), the range of the attack, the facing, the skills of the key map
world      the model: entities of each zonelayer, the zones with their walls, the chat
sync       Sync: a state and the frames after it as one stream, for each engine
net        Connection (login, seq, ping, frames), Transport (the port), the close codes
proto      the TypeScript that buf makes from proto/ (make client-proto)
```

- `net`, `sync`, `world` and `game` know nothing of the browser. A `Transport` is given to `Connection`: a `WebSocket` in the browser (`net/webSocketTransport.ts`), the `ws` package in the tests.
- `Connection.listen` is called after `login`, and the frames that came in between wait for it: the server sends the first `Subscribed` right after `Welcome`.
- The player's character is read from the state of the zonelayer (`viewer_character_id`), not from the event `PlayerJoined`: when what the player subscribes to in the world changes, the client drops the frames that came before the new state, and the event with them.
- A position is the one the server last said, with the one before it; the scene shows the move over one tick. There is no prediction of the move yet.
- The facing of a character is the one the server says (in the state, in `EntityMoved` and in `AttackStarted`); the client works it out only for the swing of its own attack, which it plays when it sends the attack. The swing of another character is played on `AttackStarted`; the hit and the damage are shown when `HealthChanged` comes.
- The numbers of the game that the client needs (the range and the cooldown of the attack; the sizes of the tile and the cell, which it checks against the ones it is built for) are in `Welcome` (`game/settings.ts`); the rules that use them are in `game/combat.ts`, tested against the same vectors as Go. The attack is one hit for each click; a skill is an entry of `game/skills.ts`.
- The cooldown of the attack is the server's word: the skill goes on cooldown when the `AttackStarted` of the player's own attack says `cooldown`, and not for a miss. When `hit` is true, every client shows the effect of the hit on the target; the damage shows when `HealthChanged` comes.
- The walls come as cells of 16 units (`ZoneView.width_cells`, `walls`); the scene draws a tree on every tile that is all walls.
- The client finds the way: `game/pathfinding.ts` (A* on the tiles, then the points that are not needed are left out) on the walls of the zone, with the collision rules of the server in `world/collision.ts`, tested against the same vectors as Go. The server steps straight toward each point and stops at a wall.
- The ground is drawn tilted: `render/projection.ts` is the only place that knows the ratio (0.625) between a unit of y and a unit of x.

## The art

`public/assets/` holds the images that the demo draws, copied from the draft of the owner: nine views of the bodies (a sheet of 5 by 4 cells of 96 pixels each; the demo uses the first row, a base for each `character_id % 5`), and `tiles.webp` (a tree stands on each wall tile). The effect of the normal attack is drawn on a canvas by `render/magic.ts`.

## Tests

`npm test` (vitest): `sync` (the cases of the protocol), `decoder`, `projection`, `facing`, `combat`, `collision`, `pathfinding`, `intent`, and `server.test.ts`, which builds `server/cmd/game`, runs it, and logs two clients in: they enter, walk, attack and chat, a bad command is refused, and the server is stopped. `make client-ci` runs the packages, the check that the TypeScript of the protocol is what `buf` makes, the type check, the tests and the build; it is not part of `make ci`.
