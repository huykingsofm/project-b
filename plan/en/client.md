# The client

Status: the demo is built (2026-11-29); [docs/client.md](../../docs/client.md) says how it runs. What is built differs from the design in two places, which are marked below. It is the design of the web client of phase 2, and of its first piece: a demo that shows what the server has today. The stack is the one that [phases.md](phases.md) agreed: TypeScript, PixiJS and Vite. The code is in `client/`.

## Scope of the demo

The demo draws the art that the owner made, which is kept outside the repository and which the server gives to the client with the world. It shows only what the server does now, and no more:

| Shows | Server side it uses |
|---|---|
| a login as a guest, then entering the world | `Hello`, `CreateCharacter` and `PlayerCharacterCreated` when the account has no character, `JoinWorld` ([accounts](accounts.md)) |
| the map of the zone, the character of the player and of the others, each in its direction | the states and events of the zonelayer, the zone and the world |
| going to a point by the right mouse | `MoveTo`; `EntityMoved` |
| the normal attack on another character (the right mouse, or A and the left mouse), with its health bar | `CastSkill` (the skill 1 on the character); `AttackStarted`, `HealthChanged`, `EntityDied` |
| chat in the zonelayer and in the zone | `Chat`; `ChatMessage` |
| the refusals of the server, as a line of text | `Refusal`, `RefusalReason` |

It does not show monsters, drops, items, skills or the exits between zones: the server has none of them yet (the first monster is yet to come), and each is added when the server has it. Prediction of the move (R8) is not in the demo either: the player is moved by what the server says, and the rule of the move, tested against the vectors of Go, is the next step.

## The shape

Layers depend on each other in one direction, and a layer uses the one below through a type that it defines itself, as on the server (R1). The three layers at the bottom know nothing of the browser, so they run and are tested in Node.

```
app        wires everything; the only place that knows all the others
 ├─ ui         DOM: the login, the chat, the line of refusals, the health of the player
 ├─ render     PixiJS: the scene, the camera, the sprites and their animation
 └─ input      keyboard and mouse into intents (a direction, a target, a line of chat)
game       what this game says: the commands a player gives and the events it is told, as plain values
world      the model: for each engine, its entities by ID; changed only by applying an event or a state
sync       for each engine, the state machine that makes a state and the frames after it one stream
net        the connection: the WebSocket, the frames, the heartbeat, the `seq` of a command
proto      the code that buf generates from proto/
```

| Layer | Holds | Knows nothing of |
|---|---|---|
| `proto` | the generated messages of `transport.v1` and `game.v1` | everything else |
| `net` | `Connection`: opens a socket, says `Hello`, reads `Welcome`, answers the heartbeat, counts `seq`, gives each `ServerFrame` as a typed value, and tells why it closed (the codes of the protocol) | the game, the model |
| `sync` | for each engine: `Subscribed` makes a record, frames are kept and their ticks checked (a jump is a lost frame), a state is asked for once (`min_tick` is the first kept tick minus one), the frames up to the tick of the state are dropped, the others are applied in order of tick and number, a new generation asks again, `Unsubscribed` forgets | what an event means |
| `world` | the entities of each engine: ID, kind, position, radius, health, name; applies the events and the states that `game` decodes | the network, the screen |
| `game` | decoders of `ServerMessage` and `EngineView` into the values of `world`; builders of `ClientMessage` (`createCharacter`, `joinWorld`, `moveTo`, `attack`, `chat`); the range of the attack, the facing and the skills of the key map | the screen, the socket |
| `render` | reads the model and the time, and draws: it is a function of them | the network; it changes nothing of the model |
| `input` | reports the clicks and the keys as they happen | the game, the network |
| `ui` | the DOM around the canvas | the model, except what it shows |
| `app` | makes each piece, gives it what it needs, starts the loop; `Intent` turns the clicks and keys into commands (the attack, the chase of a target, the aim of a skill) | |

## Data flow

```
socket ─► net ─► sync ─► game (decode) ─► world ─► render (each frame of the browser)
  ▲                                                     
  └──────── net ◄── game (encode) ◄── input / ui
```

- **One direction for the state.** The model changes only when `sync` hands it a state or an ordered event. The screen and the input never write to it.
- **The model does not move by itself.** A position is the last one the server said, with the one before it and the tick they are at; `render` interpolates between the two, with the time since the frame arrived, and holds still when no frame comes. The length of a tick is in `Welcome`.
- **A port by the one that needs it.** `net` takes a `Transport` (open, send bytes, close, and the events of those), so that a test gives it a fake socket; `render` takes a `Clock`; `sync` takes the `Connection` as a small interface. The browser gives the real ones in `app`.

## The ground and the screen

The server measures the ground as it is, in units (a tile is 64), and knows nothing of the angle of the view. The client draws it as the map of the art is drawn, from above: a single module, `render/projection`, turns a ground position into a screen position (`x` as it is, `y` times a ratio that is 1, then the camera and the zoom), so a tile is a square and a circle on the ground is a circle. Nothing else in the client knows the ratio. The zoom is the player's (the wheel, the buttons and the keys `+` and `-`), from 0.45 to 1.65 and 1 at the start; the camera follows the character.

## The art

The images that the client draws are found by their IDs in the catalog that the client reads from the CDN ([art storage](art-storage.md)), and each has a typed description in `render/`: the ID, the size of a cell, the frames of each clip, the foot of the sprite, and for a character the table that says which of the nine drawn views a direction uses and whether it is mirrored (the sixteen directions are nine drawn views and seven mirrors). A character is drawn as layers composed with colors for the school (`render/characterRig.ts`): a body of the nine views, a cape, a crown and a weapon from the sheet of gear, put together by a pose that the code works out (`render/pose.ts`: how far apart the feet are, how high the body is lifted, how far it leans, the angle of the weapon). The server knows no look, so the client works it out from the ID of the character (`render/appearance.ts`: a style, a school for the base, tint and weapon, and a realm for the size, the ring, the cape and the crown).

## The protocol code

`buf` makes TypeScript with `protoc-gen-es` (`@bufbuild/protobuf` v2) beside the Go code. The plugin is a development dependency of `client/`, so `make client-proto` needs `npm install` first, and the generated files are committed and checked by `make client-ci`. `make ci`, which is the Go code, still needs no Node.

## Tools and tests

- `client/` is an npm package: TypeScript with `strict`, Vite, PixiJS 8, Vitest. `npm run dev` serves the client and passes `/ws` to the Go server (so the browser is on one origin and the server needs no check of it yet), `npm run build` makes the files, `npm test` and `npm run typecheck` check them.
- `make client-ci` runs the generation check, the type check, the tests and the build; it is not part of `make ci`.
- Tests are of `net`, `sync`, `world`, `game`, `input` and `render/projection`, all in Node. `sync` has the cases of [protocol.md](protocol.md): a state that comes before the frames it holds, a lost frame, a new generation, a refused state. One more test starts the real server (the binary of `server/cmd/game`) and runs a client of `net`, `sync`, `world` and `game` against it: it logs in, enters, walks and attacks, and the model ends with what the server says.
- The walks of the server are replayed: `server/game/worldfile/testdata/walk_vectors.json` holds random walks that Go made with its own rule (`go test ./server/game/worldfile -run WalkVectors -update`), and `test/walkVectors.test.ts` checks that the client's `world/walk.ts` gives every tick of them, so the client and the server cannot differ unseen. The integration tests (`test/integration/`, `npm run integration`) run the logic of the client in Node against the real server over a WebSocket, with no browser: 480 walks on world 1, and with a slow connection (`npm run integration-latency`).

## Order of the work

1. The package, the generation of the protocol code, `net` and its tests.
2. `sync`, `world`, `game`, and the test against the real server.
3. `render` and `input` and the assets: the map, the characters in their directions, the walk.
4. `ui`: the login, the chat, the health, the refusals; the normal attack with its effect.
5. `make client-ci`, the docs, and a page that says how to run the demo.

## What building it showed

- **`Connection.listen`.** The server sends frames right after `Welcome`, before the caller has built what takes them, so a login returns a connection whose frames wait until `listen` is called.
- **The player's character is read from the state.** `PlayerCharacterCreated` is an event of the world, and a new generation of the world (made by the same event, since the character changes what the player subscribes to) drops the frames before it. So the state of the world tells the character too (`own_character_id`), which is what the client waits for before `JoinWorld`; in the world, it takes its character from `viewer_character_id` of the zonelayer.

## Choices of the owner

| Choice | Proposed |
|---|---|
| The code of the client | new, in `client/`, by the layers above; the images come from the catalog of the client ([art storage](art-storage.md)) |
| The ratio of the view | a constant of the client, 1 (from above, as the art), in one module; the server never sees it |
| Prediction (R8) | not in the demo; the next step, with the vectors of Go |
| The character | one atlas for each look, tier and heading, with a clip for each thing that it does, and the sword over it; the look and the realm from the server |
| The UI | the DOM around the canvas, plain TypeScript, no framework |
| Where the files of the client are served | by Vite in the demo; the server serves none yet |
