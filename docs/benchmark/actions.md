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
- `ExitTo`, `ItemPickup`, `Enter`, `SkillCast`, `ShieldGrant`, `LootDrop`, `SkillLearn`, `ItemUse`, `DragonFlightTrigger` and `ProjectileEntityMove` take the path in which they act (they send a message, add a character, add to the plan or set themselves again), not the one in which they find nothing to do.
- `LootDrop` reads four numbers of the configuration by their names (`config.Lazy`, a text parsed at each read) and throws two random numbers: most of its 0.9 µs.
- The states are small: what an action costs by itself is what it does with the tables, not with the size of the state.

## Results

A zonelayer (the copy: 2,554 ns, 4,864 B, 52 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| Damage | 3,055 | 501 | 5,088 | 56 |
| Enter | 5,281 | 2,727 | 8,936 | 85 |
| ExitTo | 2,801 | 247 | 4,992 | 53 |
| CharactersRemove | 4,373 | 1,819 | 5,440 | 65 |
| ItemPickup | 3,656 | 1,102 | 5,552 | 62 |
| Move | 3,062 | 508 | 5,056 | 54 |
| MoveReplace | 2,858 | 304 | 4,992 | 53 |
| CommandResolve | 2,853 | 299 | 5,056 | 55 |
| SkillCast | 3,088 | 534 | 5,040 | 56 |
| NormalAttackTrigger | 3,128 | 574 | 5,104 | 56 |
| Regen | 2,930 | 376 | 5,016 | 54 |
| ShieldGrant | 2,891 | 337 | 5,048 | 55 |
| SpawnersRequest | 2,921 | 367 | 5,112 | 57 |
| ChatSend | 2,816 | 262 | 5,072 | 56 |
| ItemDelete | 2,864 | 310 | 5,040 | 55 |
| ItemSplit | 2,905 | 351 | 5,104 | 57 |
| ItemMove | 2,837 | 283 | 5,104 | 57 |
| LootDrop | 3,513 | 959 | 5,384 | 64 |
| ItemEquip | 5,504 | 2,950 | 6,397 | 74 |
| ItemUnequip | 4,272 | 1,718 | 5,888 | 68 |
| ModifierExpire | 4,095 | 1,541 | 5,696 | 65 |
| SkillLearn | 5,809 | 3,255 | 6,325 | 74 |
| SkillUnlearn | 4,228 | 1,674 | 5,744 | 67 |
| SkillSlotMove | 2,956 | 402 | 5,200 | 58 |
| UsableItemSlotSet | 2,841 | 287 | 5,024 | 55 |
| ItemUse | 3,837 | 1,283 | 5,648 | 64 |
| DragonFlightTrigger | 3,736 | 1,166 | 5,936 | 70 |
| ProjectileEntityMove | 4,817 | 2,247 | 5,728 | 72 |
| ItemEntityAdd | 3,485 | 931 | 5,776 | 67 |
| ItemEntityRemove | 3,153 | 599 | 5,128 | 57 |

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

- **An action costs 0.2 to 3.3 µs** by itself, against the 45 ms of a tick: a tick of 1,000 actions is under 3.5 ms. The ones that read other engines (`ExitTo`, `Enter`) and that work out where the character can stand (`Move`, `NormalAttackTrigger`, `ItemPickup`) are the dearest, with `LootDrop`, which reads its configuration by name, and `ItemEquip`, `ItemUnequip` and `ModifierExpire` (1.5 to 2.9 µs), which tell the stats that change as `SetCharacterStats` does and read the modifiers of an item by name. `ItemUnequip` and `ModifierExpire` run on a copy whose character wears a sword and has a modifier that ends; `SkillLearn`, `ItemUse` and `UsableItemSlotSet` on a copy whose character holds the item of the passive skill and pills and has lost health, and `SkillUnlearn` and `SkillSlotMove` on one that has learned the skill. `SkillLearn` (2.9 µs) makes the skill and reads the modifiers of the item by name, and tells the stats; `SkillUnlearn` and `ItemUse` (1.3 to 1.7 µs) tell the stats or the health.
- **`DragonFlightTrigger` and `ProjectileEntityMove`** run on a copy whose character 1 has learned dragon flight, and on one with a projectile thrown from it through the body of the character 2 (copy 2,570 ns in that run): the throw (1.2 µs) adds the entity and sets the flight; a tick of flight (2.2 µs) moves it, walks the points of the stretch against the bodies, and adds a hit and sets itself again.
- **The allocations are the registry and what it sends:** each message and each action sent is a value in an interface, so `Send` of one action is 3 to 6 allocations. `Regen` and `Damage`, which send nothing, allocate the least.
- **`PlayerJoin` makes the character and writes it in the message to the zone:** 1.7 µs. The inventory is made when the character is made, in the zonelayer, from the number of slots of its template.
- **The number without the copy is a difference of two numbers** of 1 to 2 µs each: it is good to some 50 ns, and a smaller difference says nothing.
