# Protocol between the client and the server

`proto/`, `server/gateway/frames`, `server/adapters/deliverygame/protobufencoder`. What the client and the server say to each other, as protobuf, in two layers. Design and reasons: [protocol](../plan/en/protocol.md); the delivery that makes the frames: [delivery](delivery.md); the gateway that writes them: [gateway](gateway.md).

## The files

| File | Layer | Holds |
|---|---|---|
| `proto/transport/v1/transport.proto` | a connection, no game | `ClientFrame` and `ServerFrame` (one WebSocket binary message each), `Hello`, `GameCommand` (a game message with the `seq` of the command), `Welcome` (with the public configuration), `Ping`, `Subscribed`, `Unsubscribed`, `EventBatch` (one tick of one engine), `StateRequest`, `StateResponse`, `StateRefusal`, `Refusal` |
| `proto/game/v1/game.proto` | this game | `ClientMessage` (the commands of a player), `RefusalReason` (why the game did not take one), `ServerMessage` (an event that a player is told), `EngineView` (the state of one engine) |

- A game message goes inside a transport frame as `bytes`, so the gateway carries and batches without knowing the game. The `seq` of a command is in the frame (`GameCommand`) and not in the game message, since the gateway, which refuses a command that is too large or too fast, must send it back without reading the game.
- The Go code is made by `make proto` (`buf generate`, with `buf.yaml` and `buf.gen.yaml` at the root) and committed beside the files. `make ci` runs `proto-check`: `buf lint`, and the code of `proto/` must be what `buf generate` makes of the files now.
- `proto/` may be imported by every layer, like `sim`: it is the contract that the gateway and the adapter share ([R1](../plan/rule/r01-layer-dependency.md)).

## A frame of a tick, made once for a channel

The events of a channel at a tick are encoded once (`Encoder.EncodeEvent`), as the entry of a frame: the bytes of a `transport.v1.EventBatch` that holds that event alone, which are the field `events` (number 4) of any `EventBatch`. The hub joins the entries of a block as they are. For a connection, `frames.AppendServerFrame` writes the tag of the `batch` field of `ServerFrame`, the length, the header (the engine, the tick, the generation) and the blocks of the connection as they are, with no event encoded again. That is a valid `ServerFrame` because the bytes of two messages put one after the other are the one message with the repeated fields joined.

| Part | What it does |
|---|---|
| `frames.AppendServerFrame(dst, frame)` | a frame of the delivery (`SubscribedFrame`, `UnsubscribedFrame`, `TickFrame`, `StateReadyFrame`, `StateRefusedFrame`) as the bytes of a `ServerFrame`; an error for another frame |
| `protobufencoder.Encoder` | the `ClientEncoder` of the game: `EncodeEvent` (a `game.v1.ServerMessage` in an entry; no bytes for an event that a client is never told), and `EncodeZoneLayerView`, `EncodeZoneView`, `EncodeWorldView` (a `game.v1.EngineView`; the view of the world holds the character that the viewer plays, `own_character_id` (0: none), and the kinds of item, `ItemKind`: the `ItemID`, its `ItemGroup`, the slot of the equipment it is worn in and the skill it teaches, which `cmd/game` gives the encoder from the table of the items, `action.ItemKinds()`; and the things of the content, `ContentView`, below) |

- The view of the world holds every thing of the content (`ContentView`, a list of `ContentThing`): its kind (`item`, `skill`, `stat`, `equipment_slot`, `damage_kind`, `realm`, `species`), its number, the name that the configuration calls it by, and its properties, each a name, a `TextValue` and whether a description shows it. A client looks up the word of a thing by `<kind>.<name>.name` and writes its description from the properties ([i18n](../plan/en/i18n.md)). `cmd/game` gives the encoder `action.ContentThings(configuration)` and `worldfile.SpeciesContentThings()` once at the start, as the configuration does not change while the server runs. A new number in the configuration is a property more, with no change of the protocol.
- A `TextValue` is one of: `raw` (a word shown as it is), `quantity` (an amount and its unit: `flat`, `basis_points`, `milliseconds`, `units`, `units_per_second`, `health`, `count`), `thing` (a kind and a name, written as the name of that thing) and `text` (a `Text`: a key and its named parameters). `shared/text` holds the same in Go.
- The text of a message is valid UTF-8 (what a player wrote that is not, is written with the replacement character), because a string of the protocol holds nothing else.
- An engine ID is the ID of a state of the platform: the top 8 bits are its type (`state.WorldType`, `ZoneType`, `ZoneLayerType`), so no field says what kind of engine a frame is of.

## What an event is told as

| Event | Message |
|---|---|
| `zonelayer.CharacterEntered`, `ItemAppeared`, `EntityEnteredSight` | `EntityAppeared`, with the whole entity; an `ItemAppeared` whose `From` is not its place (loot) also tells `from` |
| `zonelayer.CorpseAppeared` | `EntityAppeared`, with `from` at its own place: a corpse that was just laid |
| `zonelayer.StaticEntityAppeared` | `EntityAppeared`, with an `Entity` of the kind `STATIC` and a `StaticDetail` (type, size in cells, scale in thousandths, the cells it blocks as `dx, dy, ...`) at its origin |
| `zonelayer.StaticEntityChanged` | `StaticChanged` (the new `StaticDetail`) |
| `zonelayer.ProjectileAppeared` | `EntityAppeared`, with an `Entity` of the kind `PROJECTILE`, its radius and a `ProjectileDetail` (the `origin`, the point it flies `toward`, `start_units`, `range_units` and `distance_units` from the origin, `speed_per_second`: in time, not in ticks, and the `skill_id` that threw it); where it is at a distance is the rule of [projectile](entity/projectile.md#the-line) |
| `zonelayer.ProjectileDisappeared` | `EntityDisappeared`, at the end of its range |
| `zonelayer.CharacterLeft`, `ItemDisappeared`, `StaticEntityRemoved`, `EntityLeftSight` | `EntityDisappeared` |
| `zonelayer.CharacterPublicChanged` | `PublicChanged` (`entity_id`, the public `CharacterStats`, the `energy` and the `weapon_item_id`): told to whoever sees the body |
| `zonelayer.CharacterGroupChanged`, `CharacterGroupLeft` | `GroupChanged` (`character_id`, `group_id`, the shared `CharacterStats`, the `CharacterProgress`), `GroupLeft`: told to the other characters of the group |
| `zonelayer.CharacterOwnChanged` | `OwnChanged` (all the `CharacterStats` and the `CharacterProgress`): told to the character only |
| `zonelayer.CharacterInventorySlotChanged` | `InventorySlotChanged` (`slot_index` and the whole `InventorySlot`: `inventory_item_id`, `item_id`, `count`, a count of 0 for an empty slot): told to the character only, so the same event told twice gives the same slot |
| `zonelayer.CharacterEquipmentSlotChanged` | `EquipmentSlotChanged` (`slot_index` and the whole `InventorySlot`, a count of 1, or 0 for an empty slot): told to the character only |
| `zonelayer.CharacterModifierAdded`, `CharacterModifierRemoved` | `ModifierAdded` (`character_id` and the `Modifier`: its ID, its source, the bit of its stat, the amount, the kind, the milliseconds left before it ends, 0 for never: a time is told in real time, never as a tick), `ModifierRemoved` (`character_id`, `modifier_id`, the reason: expired or removed by its source): told to whom the modifier says (the modifiers of equipment: the character only) |
| `zonelayer.CharacterSkillSlotChanged` | `SkillSlotChanged` (`slot_index` and the whole `SkillSlot`: the `inventory_item_id` of the stack that taught the skill and its `SkillDetail`, none for an empty slot; a `SkillDetail` of a skill that throws a projectile also has `projectile_start_units` and `projectile_speed_per_second`, so the client flies its own throw at once, and one of a skill that hits an area has its `area`: a `line` from `start_units` to `end_units` toward the point, `radius_units` wide, a circle `at_point`, or a circle `around_caster`, which the client draws while it is aimed): told to the character only |
| `zonelayer.CharacterUsableItemSlotChanged` | `UsableItemSlotChanged` (`slot_index`, `item_id`, 0 for none): told to the character only |
| `zonelayer.CharacterItemCooldownStarted` | `ItemCooldownStarted` (an `ItemCooldown`: the `item_id` and the milliseconds left): told to the character only |
| `zonelayer.CharacterSkillCooldownStarted` | `SkillCooldownStarted` (a `SkillCooldown`: the `skill_id` and the milliseconds left), however the skill was cast: told to the character only; the view holds the same of each skill that is not ready, `own_skill_cooldowns` |
| `zonelayer.EntityMoved`, `AttackStarted`, `EntityHealthChanged`, `EntityDied` | `EntityMoved` (`from` and `path`: the positions of one tick, the last is where it is), `AttackStarted`, `HealthChanged` (with the `skill_id` whose hit took the health, 0 for a heal), `EntityDied` |
| `zonelayer.CommandResolved` | `CommandResolved` (`seq` and the `entity_ids` that the command made): private to the character whose command it was; the tick of the frame is the tick the command took effect in; a `CastSkill` with a `seq` is answered once, with the projectile it threw or with no entity when it made nothing |
| `zonelayer.ChatMessageSent`, `zone.ChatMessageSent` | `ChatMessage`, with its scope and `sent_at_unix_ms`: when it was sent, in real time (milliseconds since 1970), which the engine works out from its clock; 0 when it has none |
| `zone.ExitAdded` | `ExitAdded` |
| `world.PrivateChatMessageSent` | `PrivateChatMessage`, with `sent_at_unix_ms` as for `ChatMessage` |
| `world.PlayerCharacterCreated` | `PlayerCharacterCreated`: the character that was made for the player, told to that player alone (the answer to `CreateCharacter`, after which the client sends `JoinWorld`) |
| `world.PlayerLeft` | none, on purpose: only the adapter is told |

## Tests and benchmarks

- `frames_test`: the header and the blocks joined as they are equal the `EventBatch` that the library makes of the same events (random blocks); a beat; every other frame; the reason of a refused state; no frame is an error.
- `protobufencoder`: every event that a client is told is its message; entries put one after the other are one `EventBatch`; an event with no form gives no bytes; text that is not UTF-8; the three views; and a real world with a running hub, whose frames, written by `frames`, are read back as the state of the three engines and the moves of a character.
- Benchmarks: [protocol](benchmark/protocol.md).

## Not built yet

The generated code for TypeScript comes with the client.
