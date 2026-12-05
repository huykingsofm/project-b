# Benchmarks of the actions

Conventions and how to run: [index](index.md). Behavior: [actions](../action/index.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkApplyZoneLayerActions/<action>` | `server/game/sim/action` | one `Apply` of each action of a zonelayer on a copy of a zonelayer with 2 characters, each with 20 slots of inventory, the first with half of them full, and an item on the ground (the registry is new for each run and is emptied after it); the configuration of a test world, with a rabbit that always drops two kinds |
| `BenchmarkApplyZoneActions/<action>` | `server/game/sim/action` | the same for each action of a zone, on a zone of 10 by 5 tiles with a zonelayer |
| `BenchmarkApplyWorldActions/<action>` | `server/game/sim/action` | the same for each action of the world, on a world with 2 zones |
| `.../the copy of the state` | `server/game/sim/action` | the copy alone (`Clone` of the state), with nothing applied |

- The copy is made for each run, because an action changes the state and the next run needs it as it was; so the number of an action holds the copy, and the table gives the copy and what is left when it is taken away.
- `CharactersRemove` is measured with two characters in the zonelayer, so it takes both out and sends the world two messages.
- `ExitTo`, `ItemPickup`, `Enter`, `SkillCast`, `ShieldGrant` and `LootDrop` take the path in which they act (they send a message, add a character, add to the plan or set themselves again), not the one in which they find nothing to do.
- `LootDrop` reads four numbers of the configuration by their names (`config.Lazy`, a text parsed at each read) and throws two random numbers: most of its 0.9 µs.
- The states are small: what an action costs by itself is what it does with the tables, not with the size of the state.

## Results

A zonelayer (the copy: 2,267 ns, 4,048 B, 46 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| Damage | 2,741 | 474 | 4,272 | 50 |
| Enter | 4,661 | 2,394 | 7,192 | 75 |
| ExitTo | 2,499 | 232 | 4,176 | 47 |
| CharactersRemove | 4,047 | 1,780 | 4,624 | 59 |
| ItemPickup | 3,372 | 1,105 | 4,736 | 56 |
| Move | 2,675 | 408 | 4,240 | 48 |
| MoveReplace | 2,454 | 187 | 4,176 | 47 |
| CommandResolve | 2,587 | 320 | 4,240 | 49 |
| SkillCast | 2,666 | 399 | 4,224 | 50 |
| NormalAttackTrigger | 2,752 | 485 | 4,288 | 50 |
| Regen | 2,473 | 206 | 4,200 | 48 |
| ShieldGrant | 2,481 | 214 | 4,232 | 49 |
| SpawnersRequest | 2,490 | 223 | 4,296 | 51 |
| ChatSend | 2,492 | 225 | 4,256 | 50 |
| ItemDelete | 2,486 | 219 | 4,224 | 49 |
| ItemSplit | 2,555 | 288 | 4,288 | 51 |
| ItemMove | 2,547 | 280 | 4,288 | 51 |
| LootDrop | 3,187 | 920 | 4,568 | 58 |
| ItemEntityAdd | 3,185 | 918 | 4,960 | 61 |
| ItemEntityRemove | 2,850 | 583 | 4,312 | 51 |

A zone (the copy: 271 ns, 504 B, 5 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| CharacterEnter | 557 | 286 | 1,032 | 10 |
| ChatSend | 537 | 266 | 848 | 13 |
| ExitAdd | 343 | 72 | 632 | 6 |
| ZoneLayerCreate | 931 | 660 | 1,760 | 20 |

The world (the copy: 140 ns, 304 B, 2 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| CharacterForget | 213 | 72 | 432 | 3 |
| ChatPrivateSend | 302 | 162 | 544 | 6 |
| PlayerJoin | 1,703 | 1,563 | 2,200 | 31 |
| ZoneAdd | 360 | 219 | 817 | 6 |
| ZoneExitAdd | 311 | 171 | 576 | 7 |

## Reading

- **An action costs 0.1 to 1.1 µs** by itself, against the 45 ms of a tick: a tick of 1,000 actions is under 1 ms. The ones that read other engines (`ExitTo`, `Enter`) and that work out where the character can stand (`Move`, `NormalAttackTrigger`, `ItemPickup`) are the dearest, with `LootDrop`, which reads its configuration by name.
- **The allocations are the registry and what it sends:** each message and each action sent is a value in an interface, so `Send` of one action is 3 to 6 allocations. `Regen` and `Damage`, which send nothing, allocate the least.
- **`PlayerJoin` makes the character and writes it in the message to the zone:** 1.7 µs. The inventory is made when the character is made, in the zonelayer, from the number of slots of its template.
- **The number without the copy is a difference of two numbers** of 1 to 2 µs each: it is good to some 50 ns, and a smaller difference says nothing.
