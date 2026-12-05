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

A zonelayer (the copy: 2,416 ns, 4,432 B, 48 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| Damage | 2,931 | 515 | 4,656 | 52 |
| Enter | 5,036 | 2,620 | 8,000 | 79 |
| ExitTo | 2,659 | 243 | 4,560 | 49 |
| CharactersRemove | 4,230 | 1,814 | 5,008 | 61 |
| ItemPickup | 3,516 | 1,100 | 5,120 | 58 |
| Move | 2,898 | 482 | 4,624 | 50 |
| MoveReplace | 2,679 | 263 | 4,560 | 49 |
| CommandResolve | 2,688 | 272 | 4,624 | 51 |
| SkillCast | 2,986 | 570 | 4,608 | 52 |
| NormalAttackTrigger | 3,094 | 678 | 4,672 | 52 |
| Regen | 2,675 | 259 | 4,584 | 50 |
| ShieldGrant | 2,671 | 255 | 4,616 | 51 |
| SpawnersRequest | 2,610 | 194 | 4,680 | 53 |
| ChatSend | 2,641 | 225 | 4,640 | 52 |
| ItemDelete | 2,663 | 247 | 4,608 | 51 |
| ItemSplit | 2,741 | 325 | 4,672 | 53 |
| ItemMove | 2,712 | 296 | 4,672 | 53 |
| LootDrop | 3,352 | 936 | 4,952 | 60 |
| ItemEquip | 5,302 | 2,886 | 5,964 | 70 |
| ItemUnequip | 4,094 | 1,678 | 5,456 | 64 |
| ModifierExpire | 3,947 | 1,531 | 5,264 | 61 |
| ItemEntityAdd | 3,292 | 876 | 5,344 | 63 |
| ItemEntityRemove | 2,979 | 563 | 4,696 | 53 |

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

- **An action costs 0.2 to 2.9 µs** by itself, against the 45 ms of a tick: a tick of 1,000 actions is under 3 ms. The ones that read other engines (`ExitTo`, `Enter`) and that work out where the character can stand (`Move`, `NormalAttackTrigger`, `ItemPickup`) are the dearest, with `LootDrop`, which reads its configuration by name, and `ItemEquip`, `ItemUnequip` and `ModifierExpire` (1.5 to 2.9 µs), which tell the stats that change as `SetCharacterStats` does and read the modifiers of an item by name. `ItemUnequip` and `ModifierExpire` run on a copy whose character wears a sword and has a modifier that ends.
- **The allocations are the registry and what it sends:** each message and each action sent is a value in an interface, so `Send` of one action is 3 to 6 allocations. `Regen` and `Damage`, which send nothing, allocate the least.
- **`PlayerJoin` makes the character and writes it in the message to the zone:** 1.7 µs. The inventory is made when the character is made, in the zonelayer, from the number of slots of its template.
- **The number without the copy is a difference of two numbers** of 1 to 2 µs each: it is good to some 50 ns, and a smaller difference says nothing.
