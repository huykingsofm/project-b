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
- `ExitTo`, `ItemPickup`, `Enter`, `SkillCast`, `ShieldGrant`, `LootDrop`, `SkillLearn`, `ItemUse`, `DragonFlightTrigger` (the press and the release), `SkillEntityDragonFlightMove`, `ChargedBlastTrigger`, `ChargedBlastRelease`, `ChannelBeamTrigger`, `ChannelBeamPulse`, `GrowingBlastTrigger` and `SkillEntityGrowingBlastGrow` take the path in which they act (they send a message, add a character, add to the plan or set themselves again), not the one in which they find nothing to do.
- `LootDrop` reads four numbers of the configuration by their names (`config.Lazy`, a text parsed at each read) and throws two random numbers: most of its 0.9 µs.
- The states are small: what an action costs by itself is what it does with the tables, not with the size of the state.

## Results

A zonelayer (the copy: 3,335 ns, 5,736 B, 67 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| Damage | 3,890 | 555 | 6,008 | 72 |
| Enter | 7,053 | 3,718 | 10,904 | 108 |
| ExitTo | 3,567 | 232 | 5,864 | 68 |
| CharacterHide | 5,436 | 2,101 | 7,096 | 80 |
| CharactersRemove | 6,020 | 2,685 | 6,344 | 82 |
| ItemPickup | 4,704 | 1,369 | 6,512 | 79 |
| Move | 4,623 | 1,288 | 6,504 | 82 |
| MoveReplace | 3,765 | 430 | 5,864 | 68 |
| SkillCast | 3,954 | 619 | 5,920 | 71 |
| NormalAttackTrigger | 4,334 | 999 | 6,104 | 75 |
| Regen | 3,625 | 290 | 5,888 | 69 |
| ShieldGrant | 3,640 | 305 | 5,920 | 70 |
| SpawnersRequest | 3,632 | 297 | 5,984 | 72 |
| ChatSend | 3,623 | 288 | 5,944 | 71 |
| ItemDelete | 3,616 | 281 | 5,912 | 70 |
| ItemSplit | 3,701 | 366 | 5,976 | 72 |
| ItemMove | 3,679 | 344 | 5,976 | 72 |
| LootDrop | 4,473 | 1,138 | 6,272 | 79 |
| ItemEquip | 6,452 | 3,117 | 7,375 | 91 |
| ItemUnequip | 5,094 | 1,759 | 6,848 | 85 |
| ModifierExpire | 4,927 | 1,592 | 6,656 | 82 |
| SkillLearn | 6,834 | 3,499 | 7,392 | 96 |
| ItemUse | 4,517 | 1,182 | 6,568 | 80 |
| UsableItemSlotSet | 3,630 | 295 | 5,896 | 70 |
| SkillUnlearn | 4,831 | 1,496 | 6,704 | 84 |
| SkillSlotMove | 3,830 | 495 | 6,072 | 73 |
| DragonFlightTrigger (the press) | 4,328 | 993 | 6,432 | 82 |
| DragonFlightTrigger (the release) | 6,084 | 2,749 | 8,296 | 105 |
| SkillEntityDragonFlightMove | 4,763 | 1,428 | 6,672 | 88 |
| ItemEntityAdd | 4,682 | 1,347 | 7,384 | 84 |
| ItemEntityRemove | 3,992 | 657 | 6,088 | 74 |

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

- **The skill entities and the footprints** (2026-12-06, every row of the zonelayer run again on the same machine): the copy of the state takes 15 allocations and 872 B more than before (5,736 B, 67 allocations; its time, 2.7 to 3.5 µs on the code before on the same machine, moves too much to compare), because the grid of the entities now keeps the footprint of each entity in every cell that it touches (`spatialgrid.Boxes`), and a copy copies the lists of the cells and the boxes of each key. An event of an entity carries its footprint (one allocation). `DragonFlightTrigger` is a press (1.0 µs: a charge started and its end set) and a release (2.7 µs: the charge ended, the dragons put in the world with their footprint, the flight set); `SkillEntityDragonFlightMove` (1.4 µs) moves the dragons, which refiles them in place when they stay in their cells; `ChannelBeamTrigger` (3.4 µs) puts the band in the world, a box for each stretch of 64 units; `GrowingBlastTrigger` (2.4 µs) puts the ring in the world and starts the charge; `SkillEntityGrowingBlastGrow` (0.9 µs) grows it.

- **The activities** (2026-12-06, the rows of `Move`, `MoveReplace`, `SkillCast`, `NormalAttackTrigger`, `DragonFlightTrigger` were run again; "without" takes away the copy of the table): the first run of a walk now starts its activity and tells its `seq` itself (`CommandResolve` is gone), about 0.6 µs and 9 allocations more.

- **An action costs 0.2 to 3.3 µs** by itself, against the 45 ms of a tick: a tick of 1,000 actions is under 3.5 ms. The ones that read other engines (`ExitTo`, `Enter`) and that work out where the character can stand (`Move`, `NormalAttackTrigger`, `ItemPickup`) are the dearest, with `LootDrop`, which reads its configuration by name, and `ItemEquip`, `ItemUnequip` and `ModifierExpire` (1.5 to 2.9 µs), which tell the stats that change as `SetCharacterStats` does and read the modifiers of an item by name. `ItemUnequip` and `ModifierExpire` run on a copy whose character wears a sword and has a modifier that ends; `SkillLearn`, `ItemUse` and `UsableItemSlotSet` on a copy whose character holds the item of the passive skill and pills and has lost health, and `SkillUnlearn` and `SkillSlotMove` on one that has learned the skill. `SkillLearn` (2.9 µs) makes the skill and reads the modifiers of the item by name, and tells the stats; `SkillUnlearn` and `ItemUse` (1.3 to 1.7 µs) tell the stats or the health.
- **`DragonFlightTrigger` and `SkillEntityDragonFlightMove`** run on a copy whose character 1 has learned dragon flight (and, for the release, charges it), and on one with the dragons thrown from it through the body of the character 2: a tick of flight moves them, walks the stretch against the bodies, and adds a hit and sets itself again.
- **The allocations are the registry and what it sends:** each message and each action sent is a value in an interface, so `Send` of one action is 3 to 6 allocations. `Regen` and `Damage`, which send nothing, allocate the least.
- **`PlayerJoin` makes the character and writes it in the message to the zone:** 1.7 µs. The inventory is made when the character is made, in the zonelayer, from the number of slots of its template.
- **The number without the copy is a difference of two numbers** of 1 to 2 µs each: it is good to some 50 ns, and a smaller difference says nothing.
