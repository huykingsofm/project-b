# Character body

`entity.CharacterEntity`. Implements `state.Entity` and `state.DamageableEntity`. Held in the state of a zonelayer; which character it belongs to is kept there, not in the entity.

## Data and methods

The fields are private; the body is a value, and a method that changes it returns a changed copy. It is made with `NewCharacterEntity(id, pos, radius, health, maxHealth)`.

| Method | Returns | Meaning |
|---|---|---|
| `ID()` | `EntityID` | the number the zonelayer counted |
| `KindID()` | `KindID` | `CharacterKindID` |
| `Position()` | `Vec` | position, in units |
| `Radius()` | `int32` | radius, in units; the body is a square that reaches `Radius` units from `Position` on every side, of any size (a boss may cover many cells). Only a body has one: the interface `Entity` has none, and `state.ReachOf` is how far any entity reaches |
| `BoundingBox()` | `Rect` | the square of side `2*Radius` around `Position` |
| `Health()`, `MaxHealth()` | `int32` | health, and most health |
| `OnDamage(amount)`, `OnHeal(amount)` | `DamageableEntity` | the same body with the health clamped to `[0, MaxHealth()]` |
| `Facing()` | `state.Facing` | where the body looks: one of 16 directions, 0 east and clockwise on the screen (4 south, 8 west, 12 north); south when the body is made |
| `MovedTo(pos)` | `Entity` | the same body at another position |
| `FacedTo(facing)` | `CharacterEntity` | the same body looking another way |
| `WithStats(stats)` | `CharacterEntity` | the same body with the radius, the most health and the most energy (the health and the energy held to them) and the visibility of the stats |
| `Energy()`, `MaxEnergy()` | `int32` | the energy, which lives on the body like the health |
| `SeenBy(visibility)`, `Visibility()` | `CharacterEntity`, `state.Visibility` | the same body seen by those that the visibility says (`VisibleToAll`: everyone who watches the zonelayer; the default is the ones in sight); the body is `state.Visible` ([sight](../sight.md)) |

- Hash: common part, then the facing, the visibility, the health, most health.
- Written as the number the zonelayer counted, the position, the radius, the health, the most health, the facing and the visibility.

## Character (the data beside the body)

`zonelayer.Character`, one per character in the zonelayer, found by `CharacterID`.

Its fields are private too:

| Method | Meaning |
|---|---|
| `CharacterID()` | the character |
| `Name()` | the name of a person; empty for a monster, which a client names by its form |
| `PlayerID()`, `SetPlayerID(id)` | the person who plays the character, 0 when none does |
| `FinalStats(tick)` | the stats that the rules read: the stats with the modifiers that have not ended by the tick ([equipment and modifiers](#equipment-and-modifiers)) |
| `Stats()`, `SetStats(stats)` | the stats as given, without the modifiers ([skill](../skill.md)), the speed, the sight, the radius and who is told of its body among them (the template gives them; the corpse of a monster is seen as the body was); `SetStats` is for a character that is not in a zonelayer, and inside one `SetCharacterStats` sets them, makes the body follow (the radius, the most health with the health held to it, the visibility) and tells whoever sees it ([sight](../sight.md)) |
| `Health()` | health; the most health is `Stats().MaxHealth`; the radius, not negative (`NewCharacter` returns an error otherwise), is `Stats().Radius` |
| `Skills()`, `SkillByID(id)`, `SetSkills(skills)` | the skills that it owns, each with what it remembers (its cooldown): a character uses only those |
| `Species()` | what the character is: a person or a monster ([monster](../monster.md)) |
| `FormID()`, `HitsTaken()` | the form of its species that it is in, and the hits it took since it took the form ([monster](../monster.md#forms)) |
| `SpawnerID()` | the spawner that made the monster, 0 for a person |
| `CorpseTicks()` | how many ticks the corpse of a monster lies |
| `Auto()`, `SetAutoHome(at)` | what the character does by itself; the home is set when the body enters, and only for a character in auto mode |
| `Group()`, `SetGroup(group)` | the group of the character |
| `Inventory()` | a copy of its inventory: the slots, each a stack with its `InventoryItemID` or empty ([item](item.md#inventory)); the template gives the number of slots, and it travels with the character |
| `Equipment()`, `WeaponItemID()`, `LookID()` | a copy of the slots of its equipment; the kind of the weapon that it wears, which everyone who sees it is told (0 for none); the look that its player chose (0 for none) |
| `Modifiers()` | a copy of its modifiers |
| `SkillSlots()`, `UsableItemSlots()`, `ItemReadyAtTick(itemID)` | a copy of the slots of its skills (each the stack that taught the skill and its kind), of the kinds of item named in the slots of the items that it uses, and the tick at which it can use an item of a kind again ([item](item.md#skills-and-items-that-are-used)) |
| `Leave(tick, ms)`, `Arrive(tick, ms)` | turn its times (when each skill and each kind of item used is ready, when each modifier ends) into the milliseconds left, and back into the ticks of the zonelayer it enters |
| `Elapse(ms)` | takes the real time that passed while it was in no zonelayer (hidden) off the milliseconds left: a cooldown down to 0, a modifier that ended to 1 ms |
| `Hash(hasher)` | works the character into a hash, but for its health and energy, which in a zonelayer are those of its body |

`Health` of a `Character` read from the state is the one of the body; the other stats are the ones that the state keeps, and the body repeats the final ones (the radius, the most health and energy, the visibility).

## Equipment and modifiers

- **Equipment:** the template gives the number of slots (`EquipmentSlotCount`, 8 for a person) and the slot of the weapon (`WeaponEquipmentSlot`), which everyone who sees the character is told of; the slots are in `action/equipment_slot.go`. The look that the player chose (`LookID`, set with `SetLookID` when the world makes the character) is kept with the character, in its encoding and its hash. A slot holds a stack of the inventory with its `InventoryItemID`, or nothing.
- **A modifier** (`state.Modifier`) changes one stat for as long as the character has it: `ID` (counted by the character, never given again), `Source` (the `InventoryItemID` of what made it, 0 for none), `Stat` (one bit of `StatSet`), `Amount`, `Kind` (flat, or basis points), `ExpiresAtTick` (0 for never; a client is told the milliseconds left instead, in `CharacterModifierAdded` and in the view, `ModifierView`) and `Audience` (the character, its group with it, or whoever sees it: a table, `modifierAudiences`).
- **The final stats** (`CharacterStats.Modified`): each stat, plus its flat amounts, times one plus its shares, rounded down, from 0 to the largest `int32`; the sight is held to `MaxSightUnits`. A modifier whose tick has come is left out. The damage, the speed, the sight, the radius and what each viewer is told read the final stats.
- **Through an exit**, a tick of one zonelayer means nothing in another: `Leave` turns the ends of the modifiers and the readiness of the skills and of the items used into the milliseconds left (`state.MillisecondsLeft`), and `Arrive` back into ticks, rounded up (`state.TickAfter`). A modifier that has ended keeps 1 ms.
- **While hidden**, the real time runs on: `Elapse` takes the milliseconds that passed (the clock of the hidden engine when it is shown, less the real time it was hidden at) off each cooldown, down to 0, and off each modifier that ends. A modifier that ended meanwhile keeps 1 ms, as `Leave` does, so it ends at the first tick where the character arrives and is told as `CharacterModifierRemoved{Reason: expired}`: `Arrive` reads 0 as a modifier that never ends ([hidden](../action/hidden.md)).

## State methods (zonelayer)

| Method | Effect | Events |
|---|---|---|
| `AddCharacterEntity(character, at)` | gives the character a new body at `at`; returns its ID | `CharacterEntered` (the entity, the character, the zone of the zonelayer, the name, the place, the health) |
| `RemoveCharacterEntityToMove(characterID)` | takes the character and its body out, on its way to another zonelayer, whole | `CharacterLeft` (the entity and the character, where the body was, and that it did not leave the world) |
| `RemoveCharacterEntityFromWorld(characterID)` | takes the character and its body out for good, whole | `CharacterLeft`, with `LeftTheWorld` |
| `CharacterIDsWithPlayer()` | the characters that a person plays | |
| `CharacterEntityByCharacterID(characterID)` | the body of a character | |
| `CharacterByID(characterID)` | the character, health taken from the body | |
| `MoveEntityAlong(id, path, facing)` | moves any entity through the positions that the action found it can reach in a tick (`TileMap.StepWalk`), the last of which is where it ends, and turns a character body the way the action says: the facing of the last stretch, since the facing of one rounded step flickers between two directions | one `EntityMoved` (the position it was at, the path, the facing) |
| `ResolveCharacterCommand(characterID, seq, entityIDs, refusedBy)` | tells the character that its command with the number `seq` took effect in this tick, and which entities it made, or the kind of its activity that refused it | `CommandResolved` (private to the character) |
| `StartEntityAttack(attackerID, targetID, hit)` | turns the attacker toward the target | `AttackStarted` (the attacker, the target, the facing, whether it hit) |
| `SetCharacterSkill(characterID, skill)` | puts the skill, as it is after a use, in the place of the one of its kind | `CharacterSkillCooldownStarted` (the skill and the milliseconds before it is ready, told to the character only) when it is ready at a later tick than before |
| `StartCharacterActivity(characterID, activity)` | numbers an activity of the character (`lastActivityNumber`, which travels with the character), keeps it, turns the body toward its point, and returns the number; 0 when it is not in the zonelayer | `ActivityStarted` (seen by whoever sees the body) |
| `StartCharacterActivityInPlace(characterID, activity)` | the same for an activity that leaves the body looking the way it looks (the seclusion) | `ActivityStarted` |
| `CharacterActivity(characterID, number)`, `CharacterActivities(characterID)` | the activity that runs with the number, and a copy of all that run ([skill](../skill.md#activities)) | |
| `SetCharacterActivity(characterID, number, activity)` | keeps the new data of an activity that runs | |
| `EndCharacterActivity(characterID, number, reason)` | ends it, `finished` or `broken`; a character that dies ends all of its own, and one that leaves takes none | `ActivityEnded` |
| `DamageEntity(id, amount, skillID)` | `OnDamage` on a damageable entity, by the hit of the skill | `EntityHealthChanged` (with the skill; a heal has none), `EntityDied` at 0 |
| `HealAllEntities(amount)` | `HealEntity` on every entity | `EntityHealthChanged` for each that changed |
| `HealEntity(id, amount)` | `OnHeal` on a damageable entity above 0 health that has less than its most; false and nothing otherwise | `EntityHealthChanged` |
| `AddItemToCharacter`, `DeleteCharacterInventoryItem`, `SplitCharacterInventoryItem`, `MoveCharacterInventoryItem` | change the inventory of the character ([item](item.md#inventory)) | `CharacterInventorySlotChanged` for each slot that changed (private to the character) |
| `EquipCharacterItem(characterID, id, slotIndex, modifiers)` | puts the stack in the slot of equipment with its modifiers (their IDs and source set here), and what the slot held in the slot of the inventory it left, without its modifiers; false and nothing for no such stack or slot | `CharacterInventorySlotChanged`, `CharacterEquipmentSlotChanged` (private), `CharacterModifierRemoved` and `CharacterModifierAdded`, and the stats as `SetCharacterStats` tells them, with the weapon |
| `UnequipCharacterItem(characterID, slotIndex)` | puts what the slot holds in the first empty slot of the inventory and removes its modifiers; false and nothing for an empty slot or a full inventory | the same |
| `AddCharacterModifier(characterID, modifier)` | gives a modifier with the next ID, and returns it; the caller sets the action that ends it | `CharacterModifierAdded`, and the stats |
| `LearnCharacterSkill(characterID, id, skill, modifiers)` | gives the skill that the stack teaches in the first empty slot of the skills, with its modifiers (source the stack); false and nothing when the stack is not held or already taught, a skill of the kind is owned, or no slot is empty | `CharacterSkillSlotChanged` (private), `CharacterModifierAdded`, and the stats when there are modifiers |
| `UnlearnCharacterSkill(characterID, id)` | takes the skill that the stack taught, its slot and the modifiers of the stack | `CharacterSkillSlotChanged`, `CharacterModifierRemoved`, the stats |
| `MoveCharacterSkillSlot(characterID, id, toSlotIndex)` | swaps the slot of the skill that the stack taught with another | `CharacterSkillSlotChanged` for both |
| `SetCharacterUsableItemSlot(characterID, slotIndex, itemID)` | names a kind in a slot of the items used, 0 for none | `CharacterUsableItemSlotChanged` (private) |
| `ConsumeCharacterItem(characterID, id, cooldownMs)` | takes one item off the stack and starts the cooldown of its kind; false and nothing when the stack is not held or the kind is not ready | `CharacterInventorySlotChanged`, `CharacterItemCooldownStarted` (private) |
| `ExpireCharacterModifier(characterID, id)` | removes a modifier that has ended by the tick; false and nothing otherwise | `CharacterModifierRemoved` (expired), and the stats |

## Gait and stamina

A character goes in one of two gaits (`state.Gait`): the walk, or the run, in which it goes `run_speed_bonus_per_second` faster than its walk speed (`walk_speed_per_second`; the modifiers of an item change the walk speed only). The server says the gait to whoever sees the body (`GaitChanged`, and `gait` of `CharacterDetail`), so the client draws the run clip in the run gait and the walk clip when the sheet has none.

A player holds Shift to run: the client sends `SetRun` (`ZoneLayerCharacterRunSetCommand`, then [`ZoneLayerCharacterRunSetAction`](../action/zonelayer.md)). A character with stamina (`max_stamina` above 0, a person) needs `character.run.start_stamina_units` (1,000) to start, pays `character.run.stamina_units_per_tick` (10) in each tick of its move in the run gait (`ZoneLayerCharacterMoveToAction`), and walks when it has none. A character that walks gets `zonelayer.regen.stamina_units` back in each `zonelayer.regen.period_milliseconds` (`ZoneLayerCharacterRegenAction`, in units for the tick, rounded up). A monster has no stamina (`max_stamina` 0) and pays nothing. The stamina is public (`StaminaChanged`, told only when the whole points that a client shows change). The command has the number of the message, and the action tells the player the tick it took effect in (`CommandResolved`); the client predicts it (`predict/log.ts`, `Predictor.sentGait`): its moves are worked out with the speed of the gait of each tick, not with the one that held when they were sent.

Health, energy and stamina, and the attacks and the defenses, are counted in units of 1/100 of a point (`state.PointUnits`); the client divides by 100, rounding up, to show them (`ui/points.ts`).

## Cultivation

A species cultivates by its ladder `cultivation.<species>.ladder` (major realms, each with minor steps that need `qi_to_go_up` of spiritual qi, counted in hundredths) and its levels `cultivation.<species>.levels` (`experience_to_go_up` for each level, `points_per_level` points of potential for each). A kill gives the killer qi and experience; a person also takes in the qi of its zone while it is in seclusion (`absorbs_when`: 0 never, 1 always, 2 in seclusion). Changing the major realm tells the others of the character ([`CharacterPublicChanged`](../server/game/sim/state/zonelayer/event/character_public_changed.go) has `MajorRealm`). A monster climbs by itself when its qi reaches `qi_to_go_up` (`<species>.climbs_by` 0); a person climbs only by a [breakthrough](../action/zonelayer.md#zonelayercharacterbreakthroughaction) (`climbs_by` 1). A character below `cultivation.<species>.qi_from_major_realm` (a person: 1, so a mortal) has no energy and takes in no qi by any way (`HoldsNoQi`). The client reads the ladder, the breakthrough numbers, the levels and `potential.groups` in `Welcome`.
