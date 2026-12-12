# Protocol between the client and the server

Status: agreed (owner, 2026-11-29), and the files are built: [proto/](../../proto), described in [docs/protocol.md](../../docs/protocol.md). What is not built is marked below. The protocol belongs to phase 2 ([phases.md](phases.md)); the parts around it (the gateway, the delivery of events, the client) are in [proposed-designs.md](proposed-designs.md#early-playable-slice-phase-2).

## What is decided already, and what the protocol must be

- Protobuf with `buf`, binary frames over WebSocket, events batched per tick, code generated for Go and TypeScript ([decisions.md](decisions.md)).
- Fast and light: a client sends intents, never positions or results; a tick of an engine is one frame to a viewer; nothing a viewer may not see is on the wire (the no-leak test of phase 3).
- It is not frozen before the first release: a breaking change is made as it is, and `buf breaking` is not run ([R15](../rule/r15-versioned-data-formats.md)).
- It is generic where the platform is, and the game's where the game is ([R2](../rule/r02-business-in-own-layer.md)): the gateway must not know what a monster or an item is.

## Two layers

| Layer | Package | Knows | Changes when |
|---|---|---|---|
| Transport | `transport.v1` | a connection: hello, welcome, ping, a batch of what happened in one engine at one tick, a refusal, a close | the platform changes |
| Game | `game.v1` | this game: the commands of a player, and the events and the states a player is told | the game changes |

A game message goes inside a transport frame as `bytes` (the serialized `game.v1.ClientMessage` or `ServerMessage`). So the gateway carries and batches without knowing the game, and the adapter of the game is the only code that makes and reads game messages. An event is serialized once and the same bytes go to every viewer of its channel: the response of a channel is built once ([decisions.md](decisions.md)). A new feature of the game adds a case to a `oneof` of `game.v1` and touches nothing of `transport.v1`.

## The connection

| Step | What happens |
|---|---|
| 1 | the client opens a WebSocket (`wss` in production); the server waits for the first frame for a short time and closes the connection when none comes |
| 2 | the client sends `Hello`: the protocol version, the name of the client build, and one of two credentials: a temporary account (a name, development only) or a guest (the token its browser keeps) ([accounts](accounts.md)) |
| 3 | the server answers `Welcome`: the version, the length of a tick, the limits of the connection, the public variables of the configuration (the range and the cooldown of the attack, the speed of a character, the sizes of a tile and a cell), and whether the account has a character; or closes with a code (below). **This is the only authentication:** a later frame carries no credential |
| 4 | the gateway took what the player holds for the connection when it logged in (`Hub.Takeover`, so a newer connection of the same player closes the older one with 4006), so the client sends `CreateCharacter` (when `Welcome.has_character` is false) and `JoinWorld` as commands like the others, and the adapter makes and brings in the character ([accounts](accounts.md)); the server tells `Subscribed` for each engine that the connection subscribes to and from then on sends a frame for each tick of each of them; the client asks for a state of each engine and syncs ([the method](#entering-and-the-state-how-a-client-syncs)) |
| 5 | `Ping` and `Pong` carry the time of the client back, for the round trip; a connection that sends nothing for two periods of the heartbeat is closed (4008) |

Every frame is one WebSocket binary message, at most the size that `Welcome` says. Compression of the message is off: a batch is small, and the cost of the compression is paid on the goroutine of the gateway for every connection.

| Close code | Meaning |
|---|---|
| 1000 | normal |
| 4000 | the frame is not a valid frame, or arrived in the wrong state |
| 4001 | the version is not the one of the server (the answer carries the version it wants) |
| 4002 | the credentials are refused |
| 4003 | the connection does not read and its queue is full |
| 4007 | the connection did not finish syncing an engine in time |
| 4004 | too many commands |
| 4005 | the server is stopping |
| 4006 | what the connection held (the player or the character) was taken by a newer connection |
| 4008 | the connection sent nothing for two periods of the heartbeat |

## What a client says

A command is an intent. The acting character is never in it: the session holds the character, and the adapter puts it in the command of the simulation, so a client cannot act as another character. Each command has `seq`, a number that the client counts up, which comes back in a refusal. It is in the frame of the transport (`GameCommand{seq, message}`) and not in the game message: it only pairs an answer with a command, so it belongs to the transport, and the gateway, which refuses a command that is too large or too fast and does not read the bytes of the game, must know it.

| Message | Fields | Becomes |
|---|---|---|
| `CreateCharacter` | the name of the character, its group, its look and the zone it starts in (one of `player.start_zones`) | `WorldPlayerCharacterCreateCommand`: the world makes the character of a player that has none and keeps it in the hidden engine; the player is told with `PlayerCharacterCreated`; refused with `HAS_CHARACTER` when it has one |
| `JoinWorld` | nothing | `WorldPlayerJoinCommand`: the character of the player comes out of the hidden engine, at the spawn of the first zone or at its place; refused with `NO_CHARACTER` when it has none |
| `MoveTo` | the points, in units (1 to 512) | `ZoneLayerCharacterMoveToCommand`: the character goes through the points in order, at its speed, a step straight toward each; the client works out the way, and a wall in the way of a step ends the move; it replaces any order the character has |
| `CastSkill` | the skill, and the character or the point that it is cast on | `ZoneLayerCharacterSkillCastCommand`: every skill that is cast, the normal attack (1) included; it replaces any order the character has, and the server ignores it when the character does not own the skill, the skill is passive, or the target is out of range |
| `PickUp` | the entity ID of the item | `ZoneLayerCharacterItemPickupCommand` |
| `TakeExit` | the entity ID of the exit | `ZoneLayerCharacterExitToCommand` |
| `Chat` | the scope (zonelayer or zone) and the text | `ZoneLayerChatSendCommand` or `ZoneChatSendCommand` |
| `DeleteItem` | the `InventoryItemID` of the stack | `ZoneLayerCharacterItemDeleteCommand`: the whole stack is lost ([items.md](items.md)) |
| `SplitItem` | the `InventoryItemID` of the stack, the count, the empty slot | `ZoneLayerCharacterItemSplitCommand`: a new stack with a new ID |
| `MoveItem` | the `InventoryItemID` of the stack, the slot | `ZoneLayerCharacterItemMoveCommand`: a swap with what the slot holds; both keep their IDs |
| `EquipItem` | the `InventoryItemID` of the stack | `ZoneLayerCharacterItemEquipCommand`: to the slot of equipment of its kind, a swap with what the slot holds |
| `UnequipItem` | the slot of the equipment | `ZoneLayerCharacterItemUnequipCommand`: to the first empty slot of the inventory, refused when there is none |
| `LearnSkill`, `UnlearnSkill` | the `InventoryItemID` of the stack that teaches the skill | `ZoneLayerCharacterSkillLearnCommand` (to the first empty slot of the skills; the stack stays), `ZoneLayerCharacterSkillUnlearnCommand` |
| `MoveSkillSlot` | the `InventoryItemID` of the stack, the slot | `ZoneLayerCharacterSkillSlotMoveCommand`: a swap with what the slot holds |
| `SetUsableItemSlot` | the slot (1 to 6 on the keys), the kind of item, 0 for none | `ZoneLayerCharacterUsableItemSlotSetCommand` |
| `UseItem` | the `InventoryItemID` of the stack | `ZoneLayerCharacterItemUseCommand`: one item is used, and its kind waits its cooldown |

The abilities of the game (the shield is the only one built, as a sample) are not in this table: each will be a case of its own in `game.v1` when the game makes it, and none is on the wire before.

## What the server tells

**One frame for one tick of one engine.** A viewer may subscribe to several engines (its zonelayer, its zone, the world), and they tick at their own pace, so there is no clock for the whole connection. A frame `EventBatch` holds the engine (its ID carries its type in the top 8 bits, so no field says whether it is the world, a zone or a zonelayer: the client reads it from the ID, as a 64-bit integer), the tick, the generation of the connection for that engine, and the events of that tick that the connection may see, each as bytes with its number in the tick of the engine (the same for every viewer, so the client puts events of different channels in order and drops one that came twice). A frame with no event is the beat: the server sends one at every tick, to every connection that subscribes to the engine, so the client always knows where the engine is. The frame is made of blocks that are built once for a channel and shared ([decisions.md](decisions.md#how-events-reach-clients)): a protobuf message that is the bytes of another message put one after the other has the repeated fields joined, so the gateway writes a small header for the connection and then the shared blocks, with no encoding again. The entry of an event is the bytes of an `EventBatch` that holds that event alone, which is the field `events` (number 4) of any `EventBatch`: the encoder of the game makes it with the library, and `frames.AppendServerFrame` joins the blocks as they are.

Besides the events of the game, the transport has frames of its own: `Subscribed` (the connection started to subscribe to an engine, with its generation), `Unsubscribed` (it stopped), `StateRequest` (the client), `StateResponse` (the server) and `StateRefusal` (the server: a request that was not taken or not answered, with the reason: a generation that is not the current one, a tick too far ahead, a state not ready in time, a state that could not be made).

| Event | Fields | Comes from |
|---|---|---|
| `EntityAppeared` | the whole entity: ID, kind, position, radius, and for a character its ID, name, health and maximum health, and for an item its ID and count | `CharacterEntered`, `ItemAppeared` |
| `EntityDisappeared` | entity ID, where it was, and for an item the entity of the character that picked it up | `CharacterLeft`, `ItemDisappeared` |
| `InventoryFull` | what the character picked up did not all fit (private to the character) | `CharacterInventoryFull` |
| `EntityMoved` | entity ID, from, the path (the positions it went through in the tick, the last is where it is), the facing | `EntityMoved` |
| `CommandResolved` | the number the client gave a command, the entities it made (private to the character whose command it was; the tick of the frame is the tick it took effect in) | `CommandResolved` |
| `HealthChanged` | entity ID, the change, the health now | `EntityHealthChanged` |
| `EntityDied` | entity ID, where | `EntityDied` |
| `ChatMessage` | the scope (zonelayer or zone), the character that said it, the text, when it was sent in real time (`sent_at_unix_ms`, from the clock of the engine) | `ChatMessageSent` of a zonelayer or a zone |
| `PrivateChatMessage` | the player who sent it, the one it is for, the text, when it was sent in real time | `PrivateChatMessageSent` of the world |
| `InventorySlotChanged` | the index of a slot of the inventory and the whole slot: the `InventoryItemID`, the item, the count, 0 for an empty slot (private to the character) | `CharacterInventorySlotChanged` of the zonelayer |
| `EquipmentSlotChanged` | the index of a slot of the equipment and the whole slot (private to the character) | `CharacterEquipmentSlotChanged` of the zonelayer |
| `SkillSlotChanged` | the index of a slot of the skills and the whole slot: the stack that taught the skill and the skill (private to the character) | `CharacterSkillSlotChanged` of the zonelayer |
| `UsableItemSlotChanged` | the index of a slot of the items used and the kind it names (private to the character) | `CharacterUsableItemSlotChanged` of the zonelayer |
| `ItemCooldownStarted` | the kind of item and the milliseconds before it can be used again (private to the character) | `CharacterItemCooldownStarted` of the zonelayer |
| `SkillCooldownStarted` | the skill and the milliseconds before it can be used again, however it was cast (private to the character) | `CharacterSkillCooldownStarted` of the zonelayer |
| `ModifierAdded`, `ModifierRemoved` | the character, and the modifier (its ID, its source, its stat, the amount, the kind, the milliseconds left before it ends, 0 for never) or its ID and why it was removed; told to whom the modifier says | `CharacterModifierAdded`, `CharacterModifierRemoved` of the zonelayer |
| `PlayerCharacterCreated` | the character that was made for the player, and its name (private to the player: the answer to `CreateCharacter`; the state of the world tells it too, `own_character_id`) | `PlayerCharacterCreated` of the world |
| `ExitAdded` | the exit: entity ID, the area, the zone it leads to, where it arrives | `ExitAdded` |

A `Refusal` frame (not an event of the game) is the gateway's own refusal of a command that is too fast (a frame that is too large closes the connection with 4000), and the game's refusal of a command it does not take, with the `seq` of the command (the codes from 100 are the game's); a refusal by the simulation is told when the actions are given a way to say it.

Every event that the game emits has a message or is left out on purpose: the encoder gives no bytes for an event that a client is never told, and the hub leaves it out of the block. An event that appears must carry all that a viewer is told of what it shows (`CharacterEntered` carries the health), because it is how a viewer comes to know it.

- **Units:** positions and radii are in units, `sint32` (a tile is 64 units); health and its changes are `int32`; IDs are `uint64`; the way a character looks is a number from 0 to 15 (0 east, clockwise on the screen). Nothing is a float, so the client and the server cannot differ by rounding.
- **A move is one `EntityMoved` for an entity in a tick**, with the position it was at and the positions it went through, one for each point of its way that it reached and the one it ended at; a client draws it along them at one speed.
- **The audience is not on the wire.** The server uses it to choose the channels of a frame, and a client is sent only what it may see.

## Entering, and the state: how a client syncs

The server does not stop the stream to make a snapshot. The client keeps the frames it gets, asks for a state of each engine, and applies what comes after the state. The rules of the client, for each engine:

1. On `Subscribed(engine, generation)`: a record with no state and an empty list of kept frames.
2. A frame of the engine while there is no state: keep it, and check that its tick is one above the one before (a jump is a lost frame: the client closes and enters again).
3. Ask once `StateRequest(engine, generation, min_tick)`, with `min_tick` the tick of the first kept frame, minus one. The server may take some time to answer: it waits for the stable tick of the engine, and answers a few requests in each period.
4. On `StateResponse(engine, generation, tick T, view)`: build the state; drop the kept frames with a tick up to `T`; apply the others in the order of tick and number; then apply each live frame as it comes, and drop a live frame with a tick up to `T` (the state may come before the frames of the ticks it holds). The engine is synced when the client has caught up with the live frames. Until then the client may show a loading state for it, or nothing.
5. On a new `Subscribed` of an engine with a higher generation (a channel with content was added): what the client has of the engine stays as it was at the tick before the change; the frames of the new generation are kept, and it asks again; the new state replaces the old one and the kept frames above its tick are applied.
6. A session that goes to another zonelayer gets `Subscribed` for the new engine, and syncs with it as any other; for the old engine it gets `Unsubscribed`, and the client drops its state and its kept frames.

The server side, and why no event is lost, is in [decisions.md](decisions.md#how-events-reach-clients): the frames the connection did not get are those before its first frame; a state at the tick of the first frame minus one or later holds them; and every frame from the first one up is kept by the client.

**Why the server does not keep the events of a tick until a copy of a higher tick is published.** A reader that is slower than one tick would find the events gone. To make it sure, the engine would need a lease for each reader (the events kept until each reader says it has them). Here the client keeps the frames, and the server keeps nothing for it.

## The map

`TileMap` never changes. The state of a zone (the map belongs to the zone, not to its zonelayers) carries its size in tiles and its walls as one bit for each tile (200 by 200 tiles is 5 KB, 1,000 by 1,000 is 125 KB); the client keeps it for the zone. Where the map is a file the client fetches (phase 3), the state carries the name and the hash of the map instead; the choice is below.

## Time and the move of the client

The client applies the move rule itself and moves at once, as [R8](../rule/r08-player-first.md) says; the server sends the position that is real in `EntityMoved`, and the client corrects when its own character is not where the server says. For this the client needs only the `from` and the path of each move of its entity, and the tick of the frame; it interpolates the others between the ticks it receives. The length of a tick is in `Welcome`. The step rule of the client is tested against the same vectors as `TileMap.Step`.

## Size and speed

- A beat is a header of about ten bytes for each engine that a connection subscribes to, at every tick. If the beats cost too much when measured, a beat may be sent only to a connection that has not finished syncing, and every few ticks to the others.
- A frame `EventBatch` of one tick is the sum of its events. An `EntityMoved` is about 15 bytes; with 150 entities that move, about 2.3 KB for a tick and a viewer, before the grid of phase 3 takes it down. This is an estimate, to be measured with the bots.
- The limits are config variables sent in `Welcome`: the largest frame, the commands for each tick, the queue of a connection, the length of a chat text, the points of a move. The client follows them and the public variables of the configuration, and keeps no number of the server of its own: it keeps the algorithm of the rules (tested against the walks of the server), and the numbers come in `Welcome`.
- A viewer that cannot keep up is closed (4003), never slowed: the engine only appends to a bounded queue.

## The files

The two layers are `proto/transport/v1/transport.proto` and `proto/game/v1/game.proto`, with the Go code that `buf generate` makes beside them (`make proto`; `make ci` checks that it is up to date and that `buf lint` passes). What each message holds is in the files, which are the reference; [docs/protocol.md](../../docs/protocol.md) says what is built on them. Not built: the generated code for TypeScript (it comes with the client). The turning of a `ClientMessage` into a command of the simulation is built (`server/adapters/gatewaygame`, [docs/gateway.md](../../docs/gateway.md)); the reasons the game refuses a command are `game.v1.RefusalReason`.

## What it needs from the simulation (the owner decides, [R5](../rule/r05-pattern-exemplar.md))

Built: 1, 2, 3, 4 (with the health in `CharacterEntered`) and 5. Not built: 6.

1. **`View(tags)` of `zonelayer.State`, `zone.State` and `world.State`, and the read methods it needs:** the entities of a zonelayer (kind, position, radius, and for a character its ID, name, health and maximum), its zone and its map; the exits of a zone; the items of a character. A `View` is a plain Go value of what a viewer with those tags may see; the state decides what it shows. The type `Tags` is the game's. Today the read-only interface of a zonelayer has only `CharacterCount`.
2. **How a guest becomes a character** and which zone it starts in (built, 2026-11-29; since 2026-12-05 a character is made with `CreateCharacter` and brought in with `JoinWorld`, through the hidden engine: [accounts](accounts.md)): `WorldPlayerJoinCommand{PlayerID, Name}` and its action. The world is the one that gives the ID of a character, since it keeps what a character holds (R12), and it gives a player the one it has when the player joins again, so a client that says `EnterWorld` twice has one character; the character is made with the defaults of a sample (R2: `player.*` of the config) and sent to the first zone of the world. `PlayerJoined` and `PlayerLeft` are the events of the world that tell who plays whom: the first goes to the player (it is the answer to `EnterWorld`), and the second only to the adapter. A `Character` has a `PlayerID`, 0 when no person plays it.
3. **`Emit` at every tick:** `Engine.Step` calls the emitter at the end of each tick, with no events as well (today only when there is one), so the dispatcher has a beat. The order of publish and emit is not a condition of the protocol: the gateway waits for the stable tick, so the engine may make them asynchronous.
4. **`CharacterLeft` carries the `CharacterID`,** beside the `EntityID`, which the client needs to remove the body; **`CharacterEntered` carries the `ZoneID`,** so the delivery learns the zone of a layer from the event.
5. **An action that makes the character of a guest leave the world,** for when its connection is released; the hidden engine of the game replaces it later ([decisions.md](decisions.md#how-events-reach-clients)).
6. **A way for an action to refuse in a way a session can be told:** an action does not fail ([R10](../rule/r10-errors.md)) but may say a refusal through the state; the protocol has `Refusal` for the gateway's own refusals, and the refusals of the simulation come when an event for them exists.

## Choices of the owner

Decided (owner, 2026-11-29), as proposed unless said.

| Choice | Decided |
|---|---|
| Where the game's bytes go | `bytes`: the gateway stays generic and an event is serialized once for every viewer |
| One frame for what | one for each tick of each engine: it follows the channels, and no clock is invented |
| Which engine | the ID of the engine alone: its top 8 bits are its type (a 64-bit integer for the client), so there is no `scope` field |
| Ack of a command | none now; add the `ack` if the correction of the client needs it, which needs the engine to report it |
| The map in the state | inline for phase 2 (small maps), the file with the map reader of phase 3 |
| Reconnect | a guest comes back with the token that its browser keeps, to the character that it plays ([accounts](accounts.md)) |
| Generated code | committed to the repository, with a check that it is up to date (`make proto-check`, in `make ci`) |
| Place of the files | `proto/` at the root, which every layer may import ([R1](../rule/r01-layer-dependency.md)): `proto/transport/v1`, `proto/game/v1` |
| The entry of an event | made with the library (an `EventBatch` of one event); a hand-written one only if a benchmark asks for it |
| Who writes the frames | `server/gateway/frames`, with no WebSocket, so the join of the blocks is tested before the gateway exists |
| Where `seq` is (2026-11-29) | `GameCommand{seq, message}` in `ClientFrame`; `ClientMessage` has no `seq`: it is the id of a command for the transport, and the gateway needs it to refuse |
