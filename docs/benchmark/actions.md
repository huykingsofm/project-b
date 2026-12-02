# Benchmarks of the actions

Conventions and how to run: [index](index.md). Behavior: [actions](../action/index.md).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkApplyZoneLayerActions/<action>` | `server/game/sim/action` | one `Apply` of each action of a zonelayer on a copy of a zonelayer with 2 characters and an item on the ground (the registry is new for each run and is emptied after it) |
| `BenchmarkApplyZoneActions/<action>` | `server/game/sim/action` | the same for each action of a zone, on a zone of 10 by 5 tiles with a zonelayer |
| `BenchmarkApplyWorldActions/<action>` | `server/game/sim/action` | the same for each action of the world, on a world with 2 zones |
| `.../the copy of the state` | `server/game/sim/action` | the copy alone (`Clone` of the state), with nothing applied |

- The copy is made for each run, because an action changes the state and the next run needs it as it was; so the number of an action holds the copy, and the table gives the copy and what is left when it is taken away.
- `CharactersRemove` is measured with two characters in the zonelayer, so it takes both out and sends the world two messages.
- `ExitTo`, `ItemPickup`, `Enter`, `SkillCast` and `ShieldGrant` take the path in which they act (they send a message, add a character, add to the plan or set themselves again), not the one in which they find nothing to do.
- The states are small: what an action costs by itself is what it does with the tables, not with the size of the state.

## Results

A zonelayer (the copy: 1,969 ns, 3,184 B, 44 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| Damage | 2,415 | 446 | 3,392 | 48 |
| Enter | 4,059 | 2,090 | 5,400 | 71 |
| ExitTo | 2,201 | 232 | 3,312 | 45 |
| CharactersRemove | 3,754 | 1,785 | 3,760 | 57 |
| ItemPickup | 2,876 | 907 | 3,744 | 57 |
| Move | 2,459 | 490 | 3,344 | 46 |
| MoveReplace | 2,167 | 198 | 3,312 | 45 |
| CommandResolve | 2,311 | 342 | 3,376 | 47 |
| SkillCast | 2,350 | 320 | 3,360 | 48 |
| NormalAttackTrigger | 2,400 | 370 | 3,440 | 49 |
| Regen | 2,158 | 189 | 3,336 | 46 |
| ShieldGrant | 2,148 | 179 | 3,368 | 47 |
| AnnounceToZone | 2,203 | 234 | 3,440 | 49 |
| ChatSend | 2,167 | 198 | 3,392 | 48 |
| ItemEntityAdd | 2,899 | 930 | 4,096 | 59 |
| ItemEntityRemove | 2,497 | 528 | 3,448 | 49 |

A zone (the copy: 248 ns, 456 B, 5 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| CharacterEnter | 475 | 227 | 792 | 10 |
| ChatSend | 522 | 274 | 784 | 13 |
| ExitAdd | 584 | 336 | 896 | 13 |
| ZoneLayerAdd | 406 | 158 | 616 | 8 |

The world (the copy: 156 ns, 336 B, 2 allocations):

| Action | ns/op with the copy | ns/op without it | B/op | allocs/op |
|---|---|---|---|---|
| CharacterItemAdd | 680 | 524 | 1,208 | 15 |
| CharacterForget | 213 | 57 | 448 | 3 |
| ChatPrivateSend | 316 | 160 | 560 | 6 |
| PlayerJoin | 803 | 647 | 1,264 | 20 |
| ZoneAdd | 386 | 230 | 785 | 6 |
| ZoneExitAdd | 316 | 160 | 592 | 7 |
| ZoneLayerAdd | 520 | 364 | 1,072 | 12 |

## Reading

- **An action costs 0.15 to 1 µs** by itself, against the 45 ms of a tick: a tick of 1,000 actions is under 1 ms. The ones that read other engines (`ExitTo`, `Enter`) and that work out where the character can stand (`Move`, `NormalAttackTrigger`, `ItemPickup`) are the dearest.
- **The allocations are the registry and what it sends:** each message and each action sent is a value in an interface, so `Send` of one action is 3 to 6 allocations. `Regen` and `Damage`, which send nothing, allocate the least.
- **The number without the copy is a difference of two numbers** of 1 to 2 µs each: it is good to some 50 ns, and a smaller difference says nothing.
