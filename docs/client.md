# The client

`client/`. The web client of the game: it logs in as a guest, enters the world, and shows what the server tells it. It is a demo of what the server does today (moving to a point, the normal attack, chat); the design and its limits are in [plan/en/client.md](../plan/en/client.md). The server is in [server](server.md), the protocol in [protocol](protocol.md).

## Run it

```
go run ./server/cmd/game -dir /tmp/game -world test/world-test-small.json  # the server, on :8080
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
- The walls come as cells of 16 units (`ZoneView.width_cells`, `walls`); the scene draws no wall: the look of the map is the art below.
- The client finds the way: `game/pathfinding.ts` (A* on the places a cell apart, with `world/zoneGrid.ts` telling where a body fits and which places are in the same piece of the map, then the points that are not needed are left out). The way keeps no margin from walls, as near to them as the body fits; a stretch is taken when the body sees it and the rule of the server walks it to its end (`world/walk.ts`: `walkThrough`, with the points that are put on the stretch, one every `WAYPOINT_SPACING` = 64 units, and the speed that is left of the tick that the stretch before it ended in). A point clicked where the body does not fit is moved to the nearest place where it does (within 192 units). The rule of the walk is in `world/walk.ts` and the collision rules in `world/collision.ts`, tested against the walks that Go makes (`test/walkVectors.test.ts`). The server steps straight toward each point and stops at a wall.
- What the way finder needs of a zone (the grid and the pieces of the map for the body of the character, about 150 ms) is made as the zone is loaded, by `app/zoneReady.ts`, once for each zone, so the first click does not wait for it.
- A character that is walking is followed by `app/walking.ts`: the client records where the way ends, and the server tells a step in every tick until the character is there, so a character that is not there and has been quiet for four ticks (and the longest time the first step of a way took to come, which is how the connection is measured) was stopped; `Intent` then works out the way again from where the server last said the character was, to the same place. After a way is sent again it waits twice as long for the first step to come back before it deals with the course again, since the answer takes a round trip. It gives up after six times, or when the character is where it was the last time. Another order (an attack) ends it.
- What the player did is predicted (`predict/`, [prediction design](../plan/en/prediction.md)): `Clock` says the tick the server is at (from the frames and the round trip that `Pong` measures), the rules of the kinds of command are a table (`moveRule.ts`, `standRule.ts`; a new kind is a new entry), and `Predictor` makes the character that is drawn: the truth that the server told for the ticks it told of, then the last command in effect, worked out with the rule of the server. A command starts in the tick it is predicted to reach the server in, and when `CommandResolved` says the tick it did, it is worked out again from the truth before it; the jump that this makes is eased out over 3 ticks, or the character snaps when it is more than 64 units. The way of a new move is worked out from where the character will be when the command arrives (`startOfNext`), so the server begins it where the client did.
- A move is drawn along the positions that `EntityMoved` tells for the tick (`world/motion.ts`), at one speed whatever its corners.
- The ground is drawn from above, as the map of the art: `render/projection.ts` is the only place that knows the ratio (1) between a unit of y and a unit of x. The zoom (`render/zoom.ts`) goes from 0.45 to 1.65, starts at 1, and is changed by the wheel, the buttons and the keys `+` and `-`; the camera follows the character. A character is drawn a tile (64 units) wide.

## The art

`public/assets/` holds the images that the demo draws, copied from the draft of the owner: nine views of the bodies (a sheet of 5 by 4 cells of 96 pixels each) and the sheet of gear (4 columns: weapons 0 to 3, capes 4 and 5, crowns 6 and 7), and the map in `public/assets/map/` (`thanh-khe.json`, `terrain.webp`, `props/`), made with the world file by `clientdraft/tools/bundle-to-world.py`: `render/mapArt.ts` loads it, and the scene draws a sprite for each tile of each layer (a tile is 64 pixels wide, drawn with the height of the ratio of the view) and a sprite for each prop. A prop a character walks over (a bridge) is part of the ground; any other is sorted with the characters by its foot. The map is one file for now, whatever the zone. The effect of the normal attack is drawn on a canvas by `render/magic.ts`.

## The character

- `render/characterRig.ts` puts a character together from layers, in the pixels of the 96 by 96 cell with the feet at (48, 82): a cape behind the body (in front of it when the character looks north), the two legs and the torso cut from the body (the legs move apart by the pose), a crown and a weapon in the hand of the view (`GRIPS`). The view and the mirror come from `render/directions.ts` (nine drawn views, seven mirrored).
- `render/pose.ts`: the pose is `sweep`, `lift`, `lean`, `swing`. The attack (7 poses over 380 ms from the `swungAt` of the character) comes first, then the walk (8 poses for each `STRIDE` of 96 units of the way gone, counted by the scene) and the breath (4 poses, 1.3 a second).
- `render/appearance.ts`: the look is worked out from the ID of the character: a school (9: base, tint, ring color, weapon), a style (4 rows) and a realm (3: size of the body, ring, cape and crown).

## Tests

`npm test` (vitest): `sync` (the cases of the protocol), `decoder`, `projection`, `facing`, `combat`, `collision`, `walk`, `walkVectors` (the walks of the server, below), `motion`, `pathfinding`, `intent`, and `server.test.ts`, which builds `server/cmd/game`, runs it, and logs two clients in: they enter, walk, attack and chat, a bad command is refused, and the server is stopped. `make client-ci` runs the packages, the check that the TypeScript of the protocol is what `buf` makes, the type check, the tests, the integration tests and the build; it is not part of `make ci`.

`test/integration/` holds the integration tests: the logic of the client in Node, against the real server over a WebSocket, with no browser. `npm run integration` runs `walks.test.ts`, which runs the real server on `test/world-test-big.json` with a tick of 5 ms and 24 clients, and plays 480 scenarios on the real map (the helpers are in `test/integration/`): `scenarios.ts` makes the clicks from a seed (near, far, on a prop, by a prop, on deep water, at the edge, tiny, the places of the map, the bridges, a click before the move before it ended, a chain of clicks); `run.ts` works out the way with `findPath` as the game does, sends it, and records every step that the server tells (`player.ts`); `reach.ts` says which places a body can walk between by the rules of the server. The failures: a character that stops before the end of its way (`stuck`), a step that differs from the client's own simulation (`divergence`), a move that makes no step (`no-motion`), a refusal, a way that is empty or ends short to a place that can be reached (`planner-failed`), and a warning or an error in the log of the server. A way round where a straight line is clear (`detour`) is counted and not a failure. `FIELD_REPORT=<file>` writes the counts and every finding as JSON. The game sends a way with a point every 64 units (`withWaypoints`, `WAYPOINT_SPACING`: a character that begins a few steps off the way is on it again at the first point), and so does this test.

`test/integration/latency.test.ts` (`npm run integration-latency`, about 25 minutes; the numbers are written to `latency-report.json`, or the file that `LATENCY_REPORT` names) plays the clicks that are given while the character is on its way, with a connection that is slow (a round trip of 0 to 800 ms, varying by half, the messages in order as TCP keeps them, the times scaled to the tick of the test) and with the way sent as its turns alone and with a point every 64 and every 32 units; it counts the moves that end before the end of their way. The players prepare their zone as the game does (`app/zoneReady.ts`) and a character that stops before its destination is sent again by `app/walking.ts`, as the game does: a move counts as ended short only when it is still short after that, and the report holds how many times the client sent a way again (`resends`, `scenariosThatResent`). `LATENCY_SCENARIOS` sets how many scenarios are made (2,400 by default, a fifth of them of the kinds that are run). For each move that ended short the report holds the cause, worked out again with the rule of the server (`explain.ts`): where the server began the way, how far that is from where the client read the character, how long the client took to plan it, the commands and the steps around it. The cause is one of: the server began the way from another place than the client planned it from (`stale-start`), the way is blocked from both places (`blocked-from-both`), steps of the way were told and differ from the walk of the client (`model-mismatch`), or no step of the way was told, because the server made none or they have not come yet (`no-step`). After the last word of the server the test goes on looking for twice the round trip and 100 ms, for a step that is still on its way. `lat-cases.json` next to the report holds each of them.

