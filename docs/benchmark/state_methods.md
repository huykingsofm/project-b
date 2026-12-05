# Benchmarks of the methods of the states

Conventions and how to run: [index](index.md). Behavior: [actions](../action/index.md) and [entities](../entity/entity.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkMethods/<method>` | `server/game/sim/state/zonelayer` | each method of a zonelayer that an action calls, on a zonelayer of 150 characters with an item on the ground by each and 20 of their 40 slots full |
| `BenchmarkMethods/<method>` | `server/game/sim/state/zone` | the same on a zone of 200 by 200 tiles with 10 exits and 4 zonelayers |
| `BenchmarkMethods/<method>` | `server/game/sim/state/world` | the same on a world of 2,000 players, 3 zones |
| `BenchmarkView` | `server/game/sim/state/zonelayer`, `zone` | `View(tags)` of each, on the same states: the entities of a zonelayer of 150 characters and the 40 slots of the viewer, the map of 200 by 200 tiles with its 10 exits; the view of the world holds nothing |

- A method that makes something is measured with the one that takes it away, in the same run (`AddCharacterEntity and RemoveCharacterEntityToMove`), so that the state is the same at each run; the number is of both.
- A method that gives back one field, with no work (`CharacterCount`, `EntityCount`, `TileMap`, `ZoneIDs`, ...), is not here: the compiler takes the call out and the benchmark would say 0.5 ns. `AdvanceTick`, `Tick`, `Type`, `Clone`, `TakeEvents`, `Encode` and `Hash` are the ones that every engine calls on every state: the copy and the hash are in [checkpoint](checkpoint.md), the move in [move](move.md).
- `MoveEntity` is in [move](move.md).

## Results

A zonelayer:

| Method | ns/op | B/op | allocs/op |
|---|---|---|---|
| EntityByID | 8.3 | 0 | 0 |
| DamageEntity | 9.5 | 0 | 0 |
| ItemEntityByID | 16.3 | 0 | 0 |
| CharacterEntityByCharacterID | 27.2 | 0 | 0 |
| SetCharacterSkill | 29.0 | 0 | 0 |
| SendMessage | 43.1 | 48 | 2 |
| AddItemToCharacter (to a stack of the kind) | 76.0 | 56 | 3 |
| CharacterByID | 86.3 | 0 | 0 |
| SplitCharacterInventoryItem and DeleteCharacterInventoryItem | 146 | 208 | 6 |
| MoveCharacterInventoryItem there and back | 201 | 240 | 7 |
| AddItemEntity and RemoveItemEntity | 685 | 344 | 9 |
| AddCharacterEntity and RemoveCharacterEntityToMove | 1,687 | 608 | 10 |
| AddCharacterEntity and RemoveCharacterEntityFromWorld | 1,696 | 608 | 10 |
| CharacterIDsWithPlayer (150 characters) | 2,730 | 0 | 0 |
| EntityIDsOfKind | 2,772 | 4,192 | 13 |
| HealAllEntities | 3,134 | 0 | 0 |
| View, sight 1,024 (102 entities of 300) | 35,700 | 92,500 | 124 |
| View, sight 8,192 (all 300) | 114,500 | 342,800 | 326 |

A zone:

| Method | ns/op | B/op | allocs/op |
|---|---|---|---|
| ZoneLayerSlots | 10.9 | 0 | 0 |
| ExitEntityByID | 13.8 | 0 | 0 |
| AddZoneLayer and RemoveZoneLayer | 33.5 | 0 | 0 |
| SendMessage | 43.0 | 48 | 2 |
| AddExit | 181 | 247 | 3 |
| View | 10,894 | 12,000 | 7 |

A world:

| Method | ns/op | B/op | allocs/op |
|---|---|---|---|
| CharacterOfPlayer | 7.6 | 0 | 0 |
| SendPrivateMessage | 53.1 | 64 | 2 |
| JoinPlayer and ForgetCharacter | 242 | 96 | 4 |

## Reading

- **A read by an ID is 8 to 86 ns.** `CharacterByID` is the dearest, since it reads two tables (the character, then the body that holds its health, its maximum and its radius) and gives back the whole `Character`, which is larger with its inventory (86 ns, where it was 54).
- **A change of the inventory is 76 to 200 ns:** it walks the 40 slots of one character, and each slot that changes is an event (an allocation for the value in the interface).
- **`HealAllEntities` walks every entity:** 3.1 µs for 300 entities (150 characters and 150 items), about 10 ns for each, when every character is at full health, so none is changed; each that is healed adds a copy and an event.
- **`EntityIDsOfKind` gives a list that it grows as it walks:** 2.8 µs, 13 allocations and 4.2 KB for the 150 items. The owner of the action that calls it can size the list first.
- **Adding an entity is 300 to 540 ns with its removal:** the table, the index of the kinds and the event that tells the clients.
- **A `View` makes a copy of what the viewer is told:** the 300 entities of a zonelayer are 309 allocations and 39 µs, which is a viewer that enters, not every tick; the walls of a zone are 5,000 bytes of bits, copied twice; the slots of the inventory of the viewer are copied once.
