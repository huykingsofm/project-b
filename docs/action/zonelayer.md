# Zonelayer actions

State: [`state/zonelayer`](../../server/game/sim/state/zonelayer): the entities of one copy of a zone's map ([character](../entity/character.md), [item](../entity/item.md); the [exits](../entity/exit.md) are the zone's), cooldowns, chat. Registry: `sim.ActionRegistry[*zonelayerstate.State]`. Conventions, keys and priorities: [index](index.md).

## Character

### ZoneLayerCharacterMoveToReplaceAction

- Kind: order
- Priority: `PriorityOrder` (runs before every intent)
- Command: `ZoneLayerCharacterMoveToCommand{CharacterID, Points}` makes it first, then the move
- Fields: `CharacterID`
- Finds: the [`ZoneLayerCharacterMoveToAction`](#zonelayercharactermovetoaction) entries of the plan (`FindByID` with `ZoneLayerCharacterMoveToActionID`)
- When busy: does nothing; never sets itself again
- Steps:
  1. Cancels every move of the character that is still to run and has an activity number (it began in an earlier tick and sets itself again for this one).
  2. Of the moves of the character that have none (the moves of the commands that came in this tick), cancels all but the last.
- A move that is not in the plan of this tick (it waits for its zone) is not found: it ends by its activity number, since the new walk breaks the old one (`broken_by_move`).
- Example: the character walks (activity 3) and a `MoveTo` arrives at tick 20. The plan of tick 20 holds the old move, this action and the new move: the old move is cancelled, the new one ends activity 3, starts activity 4 and takes the one step of the tick. Two `MoveTo` in one tick: the last one steps, the first is cancelled.

### ZoneLayerCharacterMoveToAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterMoveToCommand{CharacterID, Points, Seq}`, after [`ZoneLayerCharacterMoveToReplaceAction`](#zonelayercharactermovetoreplaceaction)
- Fields: `CharacterID`, `ActivityNumber` (0 for the first run), `Seq` (the number that the client gave the command, 0 for none), `Walk` (a [`tilemap.Walk`](../tilemap.md#walk): the points to go through, the last is where the move ends, and how far the character is along them)
- Reads: map, from the published zone; if missing, sets itself for the next tick
- When busy: an activity of the character that is `rooted` refuses the walk; a later walk or a skill ends the walk (its activity is `broken_by_move` and `broken_by_skill`), and the run does nothing at its next tick
- Steps:
  1. Nothing if the character is not in the zonelayer, has no health or no speed.
  2. First run (`ActivityNumber` 0): `beginCharacterMove` ([skill activities](../skill.md#activities)): a `rooted` activity refuses the walk, and a `Seq` is told `CommandResolved{Seq, refused by the kind}`; else every `broken_by_move` activity ends, a `WalkActivity` starts and its number is kept, and a `Seq` is told `CommandResolved{Seq}`. Any other run: nothing if the walk does not run any more (`CharacterActivity`).
     - The walk ends (`finished`) when no point is left, a step is blocked, or the character has no health or no speed.
  3. Reads the map.
  4. The step of the tick is the speed of the character in units a second with what the ground at its position adds, over the ticks in a second, rounded (`state.RoundedPerTick`) (`speedPerTickAt`, see [terrain](../tilemap.md#terrain)); `TileMap.StepWalk`: the tick of the walk (see [tilemap](../tilemap.md#walk)); nothing more when the character went nowhere (a step was blocked, or no point is left).
  5. `MoveEntityAlong` the positions of the tick, with the facing of the last stretch (`FacingOf(began, point)`): it turns the body that way and tells one `EntityMoved` with the whole path. `ToSelf` while a point is left.
- The server finds no way: the client works out the points, and a wall in the way of a step ends the move.
- Example: a step of 10 units a tick (200 units a second in a tick of 50 ms), `Points` = (164, 100) then (164, 200), the character at (100, 100): it is at (110, 100) .. (160, 100) in the first six ticks; the seventh tick goes through (164, 100) and ends at (164, 106), one `EntityMoved` with those two positions; then (164, 116), and so on to (164, 200). A new `MoveTo` at the second tick gives order 2: the run of order 1 is cancelled in the tick it arrives.

### ZoneLayerCharacterSkillCastAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterSkillCastCommand{CharacterID, SkillID, TargetCharacterID, TargetPoint, Seq}` (`CastSkill` of the protocol; every skill that is cast goes through it, the normal attack included)
- Fields: `CharacterID`, `SkillID`, and the target: `TargetCharacterID` (a character of the zonelayer) or `TargetPoint` (a place, for a skill that is aimed at one); the skill reads the one it is for
- Config: none; the numbers are the public values `skills.<name>.*` ([skill](../skill.md#numbers))
- Steps:
  1. Nothing if the character is not in the zonelayer, has no health, does not own the skill, or has no body, if the skill is not cast (`SkillCastable` false: a passive skill), or if its target is a townsfolk: no order is given, and a cast with a `Seq` is told `CommandResolved{Seq}` with no entity.
  2. Adds to the plan the action that the definition of the skill gives (`skillDefinitionsByID[SkillID].zoneLayerAction(CastContext{CasterID, TargetCharacterID, TargetPoint, Seq})`): for the normal attack a [`ZoneLayerCharacterNormalAttackTriggerAction`](#zonelayercharacternormalattacktriggeraction), for dragon flight a [`ZoneLayerCharacterDragonFlightTriggerAction`](#zonelayercharacterdragonflighttriggeraction), and so on.
- The action of the skill tells a cast with a `Seq` once what became of it: `CommandResolved{Seq, [the skill entity it made]}`, no entity when it made none, or `RefusedBy` the kind of the activity that refused it.
- What the activities of the character allow is asked by the action of the skill, not here: each skill asks it itself (`beginCharacterSkill`), so a charge can take its own second press.
- Example: a character that owns the normal attack casts it on the character 9: one trigger action of the character on 9 is in the plan. A character that owns no skill, or casts the passive skill: nothing in the plan, and `CommandResolved` with no entity.

### ZoneLayerCharacterNormalAttackTriggerAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `CharacterID`, `TargetID`, `Seq`
- Created by: the definition of the normal attack, from [`ZoneLayerCharacterSkillCastAction`](#zonelayercharacterskillcastaction); found in the plan by ID only (`FindByID` with `ZoneLayerCharacterNormalAttackTriggerActionID`)
- Activities: it is instant and starts none; first it asks `beginCharacterSkill`: a `busy` activity refuses it (a `Seq` is told the kind), else every `broken_by_skill` activity ends (a walk, a channel, a charge)
- Steps:
  1. Reads the normal attack that the character owns now (not a copy from the cast); nothing if it has none, or no body.
  2. Nothing when the target is not in the zonelayer or has no health.
  3. A miss (`StartEntityAttack` with `hit` false) when the body of the target is farther than the range from the middle of the attacker; no cooldown. The range is `skills.normal_attack.min_range_units` plus the `item.<name>.attack_range_units` of the weapon worn ([skill](../skill.md#normal-attack)).
  4. Nothing when the skill is not ready yet (its tick is after this one).
  5. Else `StartEntityAttack` with `hit` true, `SetCharacterSkill` with the skill that is ready again after its cooldown (in ticks, rounded up), and a [`ZoneLayerCharacterDamageAction`](#zonelayercharacterdamageaction) added to the plan.
  6. A `Seq` is told `CommandResolved` with no entity.
- Example: a least range of 48 and a sword of 16: a reach of 64. A target whose body is 56 units from the middle of the attacker is hit; with no weapon it is a miss. A cooldown of 800 ms in ticks of 50 ms: tick 10 hits and the skill is ready at tick 26; tick 12 does nothing.

### ZoneLayerCharacterDamageAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `CasterCharacterID`, `TargetCharacterID`, `SkillID` (the skill whose hit it is, told with the loss of health), `Kind` (`PhysicalDamage` or `MagicDamage`: the attack and the defense that it reads), `DamageScaleBasisPoints` (how much of the attack of the caster the skill asked for)
- Created by: [`ZoneLayerCharacterNormalAttackTriggerAction`](#zonelayercharacternormalattacktriggeraction) (physical), and, with magic damage, [`ZoneLayerSkillEntityDragonFlightMoveAction`](#zonelayerskillentitydragonflightmoveaction), [`ZoneLayerCharacterChargedBlastReleaseAction`](#zonelayercharacterchargedblastreleaseaction), [`ZoneLayerCharacterChannelBeamPulseAction`](#zonelayercharacterchannelbeampulseaction) and the blast of the growing ring ([`ZoneLayerSkillEntityGrowingBlastGrowAction`](#zonelayerskillentitygrowingblastgrowaction), [`ZoneLayerCharacterGrowingBlastTriggerAction`](#zonelayercharactergrowingblasttriggeraction)); found in the plan by ID only (`FindByID` with `ZoneLayerCharacterDamageActionID`)
- Steps:
  1. Finds the caster and the target when it runs; nothing if either is not in the zonelayer, or for a kind that is none.
  2. `DamageOf(attack of the caster, the scale asked for, defense of the target)`, the attack and the defense of the kind (`damageStatsByKind`): [skill](../skill.md#damage); nothing if it is 0.
  3. `DamageEntity` on the body of the target (a [`DamageableEntity`](../entity/entity.md#damageableentity-interface)), with the skill.
  4. Nothing for a townsfolk target: nobody hurts it.
  5. A monster that died stands with no health for the rest of the tick, and `DamageEntity` does nothing more to it, and a [`ZoneLayerCharacterCorpseLayAction`](#zonelayercharactercorpselayaction) is set for the next tick, which lays its corpse and drops its loot; a person that died stays where it is and drops nothing.
  6. A target that lived (whatever the damage was, even 0) gets a [`ZoneLayerCharacterHitTakenAction`](#zonelayercharacterhittakenaction) added to the plan.
- Example: attack 10, scale 8000, defense 3: 10 * 8000 / 10000 = 8, less 3: 5 health taken; if a shield cancelled it earlier in the tick, it never runs.

### ZoneLayerCharacterRunSetAction

The player holding Shift (`Run` true) or letting it go: the character goes in the run gait or the walk gait. A character with stamina that walks starts to run only with `character.run.start_stamina_units` of it. It does nothing for a character that no player plays (a monster takes its gait from its auto mode). Made by `ZoneLayerCharacterRunSetCommand`.

### ZoneLayerCharacterKillRewardGrantAction

What a kill gives the killer ([cultivation](../../plan/en/cultivation.md)): the `SpiritualQi` of the victim's step and the `Experience` of its species, sent in the plan of the Damage action that kills. The qi climbs the ladder of the killer's species (each step takes its `qi_to_go_up` and keeps the rest; the last step goes on adding up) and the experience climbs its levels (5 points of potential for each level). A step that is reached adds its `stats` to the stats, and a major realm its `entry_stats` too.

### ZoneLayerCharacterSeclusionSetAction

The player starting (`On` true) or ending its seclusion, an activity that makes the character take in the spiritual qi of its zone ([ZoneLayerSpiritualQiGrantShareAction](#zonelayerspiritualqigrantshareaction)). A walk, a skill, using, picking up, wearing or taking off an item, or a hit that the character takes ends it; it is refused while the character does something busy. Made by `ZoneLayerCharacterSeclusionSetCommand`.

### ZoneLayerSpiritualQiDemandSendAction

### ZoneLayerCharacterBreakthroughAction

A person trying to go up a step (`Pills`: up to `cultivation.person.breakthrough.pills_at_most` stacks of breakthrough pills, a stack named twice gives two pills). Refused, with the pills kept, when the character is dead, climbs automatically (`<species>.climbs_by` 0), is at the last step, still waits (`BreakthroughReadyTick`), has less qi than `qi_to_go_up`, or a mortal puts in a pill that is not of level 1. Otherwise it takes the pills, ends the seclusion, and rolls `context.Rand.IntN(10000)` against the chance: the step's `breakthrough_base_basis_points` + enlightenment × `enlightenment_basis_points` + the surplus qi over `qi_to_go_up` × `surplus_basis_points` + what each pill adds (see `BreakthroughChanceBasisPoints`), held to `greatest_basis_points`. Success: qi 0 and the next step with its stats. Failure: the surplus qi is halved, and a failure at the last step of a major realm takes `failure_health_basis_points` of the maximum health (it may kill, and the death respawns the person). Either way the step's `breakthrough_cooldown_milliseconds` starts and `CharacterBreakthroughResult` tells the player. Made by `ZoneLayerCharacterBreakthroughCommand`.

### ZoneLayerCharacterRespawnAction

A person that died `player.respawn_seconds` ago coming back at the spawn point of the zone with full health. Everything else a dead person asks is refused. The death tells the character `CharacterRespawnScheduled` (told as `RespawnScheduled`, the milliseconds until it comes back: the client does not read that number from `Welcome`).

### ZoneLayerCharacterDeadBodyHideAction

`player.corpse_seconds` after a person died, its body is taken off the ground (`State.HideDeadBody`): whoever saw it is told `EntityLeftSight` (the character itself and its group included), it is in no view and no spatial query, and `Character.BodyHidden` says so. The sight of a character that died is lost at once, from the death: nothing is seen from where it fell, by it or by its group, and the others are told what only that sight reached. It goes on seeing what the other characters of its group see. The respawn puts the body back with `EntityEnteredSight` and gives the sight back.

Every `zone.spiritual_qi.period_milliseconds`, tells the zone how much spiritual qi the absorbers of the zonelayer want in a period: the enlightenment of each, in qi units a second, over the period (`<species>.absorbs_when`: never, always, or in seclusion).

### ZoneLayerSpiritualQiGrantShareAction

The part of the qi of the zone that the zonelayer is given ([ZoneSpiritualQiShareAction](zone.md#zonespiritualqishareaction)): shared among its absorbers by their enlightenment, the rest to the first. A grant with no absorber is dropped.

### ZoneLayerCharacterPotentialSpendAction

The player putting `Points` of potential in the group `GroupName` (`potential.groups`): each point adds what the group says to the base stats, and what was added is kept in the progress. It does nothing for an unknown group, no points, more points than the character has, or a sight past the farthest. Made by `ZoneLayerCharacterPotentialSpendCommand`.

### ZoneLayerCharacterPotentialResetAction

The player taking back its spent points: what was added is taken off the stats exactly, and the points are given back. Made by `ZoneLayerCharacterPotentialResetCommand`.

### ZoneLayerCharacterHitTakenAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `TargetCharacterID`, `AttackerCharacterID`
- Created by: [`ZoneLayerCharacterDamageAction`](#zonelayercharacterdamageaction), for every target that lived the hit, so a hit that did no damage (a defense as large as the attack) counts too
- Steps:
  1. `RecordCharacterHitTaken` adds 1 to the hits that the character took since it took its form; nothing more if it is not in the zonelayer or has no health.
  2. The transitions of its form (`formDefinition.transitions`) in order: the first whose trigger has come (`formTriggersByKind`: `hits_taken` is the count of the hits having reached `<form>.transform.hits_taken`) puts the character in the form that it leads to (`ChangeCharacterForm`: the template of that form, with the position, the body, the home, the spawner and the inventory kept, the hits back to 0, the focus and the flight dropped; whoever sees the body is told with `CharacterPublicChanged`, which holds the form).
  3. The reaction of the form it is in (`hitReactionsByKind`): `none` does nothing; `flee` alarms the character (`state.AutoMode.FleeFrom`, `AlarmUntilTick`) for `alarm_milliseconds` ([`ZoneLayerCharacterAutoModeRunAction`](#zonelayercharacterautomoderunaction) sets its gait by `run_when` and runs it away); a hit while it is alarmed starts the alarm again from where the attacker is.
- Example: a piglet whose limit is 5: the fifth hit makes it a student where it stands, with the stats of the student and with the flight begun.

### ZoneLayerCharacterDragonFlightTriggerAction

- Kind: made
- Priority: `PriorityIntent`
- Fields: `CharacterID`, `TargetPoint`, `Seq`
- Created by: the definition of dragon flight, from [`ZoneLayerCharacterSkillCastAction`](#zonelayercharacterskillcastaction) with a point. The client sends a cast when the key is pressed (the charge) and a second one when the key is let go or the player clicks (the release)
- Steps:
  1. Nothing if the character is not found, does not own the skill, has no body or no health.
  2. A `dragon_flight` activity runs (the second cast, the release): the charge ends (`finished`), the whole cooldown starts, and the dragons are put in the world (`AddSkillEntity` with a `DragonFlightEntityDetail`) from where the body stands toward the point (toward the point of the charge when the point is where the body stands), with the range charged (`dragonFlightChargedRangeUnits`: from `range_units` to `max_range_units`, evenly over `charge_milliseconds`, the time from the start of the charge to this tick). A [`ZoneLayerSkillEntityDragonFlightMoveAction`](#zonelayerskillentitydragonflightmoveaction) of the dragons is set for the next tick. A `Seq` is told the dragons.
  3. Else nothing when the point is where the body stands or the skill is not ready.
  4. `beginCharacterSkillKeepingWalk`: a `busy` activity refuses it, and a `Seq` is told the kind; else every `broken_by_skill` activity that is not a walk ends: the walk goes on.
  5. Starts a `DragonFlightChargeActivity{Toward, StartTick, HoldEndTick}`, `HoldEndTick` being `hold_milliseconds` after this tick, and sets a [`ZoneLayerCharacterDragonFlightChargeExpireAction`](#zonelayercharacterdragonflightchargeexpireaction) for that tick (at least the next one). A `Seq` is told no entity: nothing is in the world yet.
- The charge slows the walk of the caster to `charge_move_speed_percent` (`activityMoveSpeedPercent`, read by the walk at each step).
- No cooldown starts with the charge; it starts with the release, or a part of it when the charge is broken.
- Example: ticks of 50 ms, a press at tick 10 and a release at tick 30: 1,000 ms of a charge of 2,000 ms from 400 to 665 units, a range of 532 (400 + 265 * 1000 / 2000, rounded toward 0); the skill is ready at tick 90 (3 s). A release at tick 60 or later flies 665 units.

### ZoneLayerCharacterDragonFlightChargeExpireAction

- Kind: made
- Priority: `PriorityIntent`
- Fields: `CharacterID`, `ActivityNumber`
- Created by: [`ZoneLayerCharacterDragonFlightTriggerAction`](#zonelayercharacterdragonflighttriggeraction), set for the end of the hold
- Steps:
  1. Breaks the charge with the number (`breakCharacterActivity`); nothing when it does not run any more (it was released).
  2. The `whenBroken` of the kind sets `broken_cooldown_percent` of the cooldown, as any broken charge does.
- Example: a hold of 3,000 ms in ticks of 50 ms, pressed at tick 10 and never let go: the charge is broken at tick 70, and with a cooldown of 3 s and 50% the skill is ready at tick 100.

### ZoneLayerSkillEntityDragonFlightMoveAction

- Kind: made, standing
- Priority: `PriorityResolve`
- Fields: `EntityID`, `CasterCharacterID`, `DamageScaleBasisPoints`, `HitCharacterIDs` (the characters that the dragons have hit; a copy is made by `Clone`)
- Created by: [`ZoneLayerCharacterDragonFlightTriggerAction`](#zonelayercharacterdragonflighttriggeraction), at the release, and by itself for the next tick
- Standing: `ToSelfAt` the next tick until the dragons reach the end of their range; the hits are in the action, not in the state
- Steps:
  1. Nothing if the skill entity is not in the zonelayer or is not of dragon flight.
  2. `ChangeSkillEntity` with the detail one tick further (`Advanced`: `UnitsPerTick`, and no further than the end of the range); its footprint follows it.
  3. `CharacterIDsTouchedAlong` the stretch, from where it was to where it is, both included: for each character that is not the caster and is not in `HitCharacterIDs`, in the order of the IDs, a [`ZoneLayerCharacterDamageAction`](#zonelayercharacterdamageaction) of magic damage of dragon flight is added to the plan, and the character is kept as hit.
  4. At the end of its range (`Spent`): `RemoveSkillEntity`. Else it sets itself again for the next tick, with the hits.
- Example: 406 units a second in ticks of 50 ms are 20 units a tick (rounded); released with no charge, from 42 to the range of 400 units, 18 ticks, the last one shorter. A character on the line at 100 units from the caster is hit in the third tick, once, and not again in the fourth though the dragons still touch it; one whose body is 46 units from the line, with a radius of 42, is not hit.

### ZoneLayerCharacterShieldGrantAction

- Kind: intent, standing
- Priority: `PriorityModifier` (runs before the damage)
- Command: `ZoneLayerCharacterShieldGrantCommand{CharacterID, Duration}`
- Fields: `CharacterID`, `Duration` (ticks); private: start, end
- Standing: `ToSelf` every tick until its time is up or it blocked a damage; not stored in the state
- Steps:
  1. First run: end = this tick + `Duration`.
  2. Stops when time is up.
  3. `FindByID` damage actions in the plan by ID; cancels the first aimed at its character's entity and stops.
  4. Otherwise `ToSelf`.
- Example: shield for 100 ticks at tick 20; at tick 24 a damage is added; the shield runs first (-50 vs 0), cancels it and ends. Health unchanged; the next damage lands.

### ZoneLayerCharacterRegenAction

- Kind: system
- Priority: `PrioritySystem`
- Fields: `Every`, the ticks between two heals; 0 heals once
- Schedule: it sets itself again at `tick + Every` after each run (`ToSelfAt`); the first is an action that the zonelayer starts with, given by [`ZoneZoneLayerCreateAction`](zone.md#zonezonelayercreateaction) when `RegenEvery` is above 0 (0: never)
- Steps:
  1. `HealAllEntities(1)`: every damageable entity above 0 health gets 1, up to its most; one health-changed event per change.
  2. When `Every` is more than 0, `ToSelfAt(tick + Every, itself)`.
- Example: `RegenEvery: 10`, health 90 of 100: 91 at tick 10, 92 at tick 20.

## Enter and exit

### ZoneLayerCharacterEnterAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `Character` (health and skills included), `At` (position asked for)
- Reads: map, from the published zone; if missing, `ToSelf` and stop
- Sent by: [`ZoneCharacterEnterAction`](zone.md#zonecharacterenteraction); [`ZoneLayerCharacterExitToAction`](#zonelayercharacterexittoaction), and the same action sent back to its own zonelayer as the compensation
- Steps:
  1. Nothing if the character is already in the zonelayer.
  2. Reads the map.
  3. A copy of the character turns its times, which come as the milliseconds left, into ticks of this zonelayer, rounded up (`Character.Arrive`): when each skill is ready again, and when each modifier ends.
  4. If the body does not fit at `At` (`TileMap.FreeForBody`, with the final radius), a monster is not made (its spawner counts it as not made: `DropPendingMonster`) and anything else but a townsfolk uses the map's spawn (a townsfolk stands at the point of its way, which the world file checked).
  5. `AddCharacterEntity` with the copy, whose home is the place (`SetAutoHome`), and a [`ZoneLayerCharacterModifierExpireAction`](#zonelayercharactermodifierexpireaction) at the tick each modifier that ends ends.
  6. A character in auto mode gets a [`ZoneLayerCharacterAutoModeRunAction`](#zonelayercharacterautomoderunaction) for the tick `1 + ID % ReactionTicks` after this one, so the monsters that were made together do not all react at once; a townsfolk whose way walks gets a [`ZoneLayerTownsfolkWalkAction`](#zonelayertownsfolkwalkaction) for the tick `1 + ID % townsfolk.reaction_ticks` after this one.
- Note: a body that does not fit at the spawn either is put there anyway, and cannot move (`Go` does not move a body that does not fit where it is); the map leaves room at its spawn for the bodies that enter.
- Example: a character comes through the east exit of zone 1 asking for tile (1,1) in zone 2; the place is free, so it stands there with its health and skills.
- Example: a buff that ends at A@1200 (50 ms a tick) leaves with the character at A@1100 as 5,000 ms; it enters B (100 ms a tick) at B@300, and the buff ends at B@350.

### ZoneLayerCharacterExitToAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterExitToCommand{CharacterID, ExitEntityID}`
- Fields: `CharacterID`, `ExitEntityID` (exit entity of the zone)
- Reads (published, may be a few ticks old):
  - the zone: the exit entity by ID
  - the zone the exit leads to: its zonelayers and capacity
  - each of those zonelayers: how many characters it holds
- On failure: `onfail.Compensate`: a [`ZoneLayerCharacterEnterAction`](#zonelayercharacterenteraction) with the same character comes back to this zonelayer at the position it left
- Steps:
  1. Nothing if the character is not in the zonelayer or has no health.
  2. Nothing if the zone is not published, the exit entity does not exist, or the character is not inside its `Area`.
  3. Nothing if the target zone is not published.
  4. Picks the first zonelayer of the target zone, in its order, with fewer characters than its capacity (unpublished counts as empty); nothing if none.
  5. `RemoveCharacterEntityToMove`, and the character turns its times into the milliseconds left (`Character.Leave`); a modifier that has ended keeps 1 ms, so it ends where it arrives.
  6. Sends [`ZoneLayerCharacterEnterAction`](#zonelayercharacterenteraction) to the picked zonelayer, asking for the exit's `Arrival`.
- Note: two characters at the same tick may both find room for one; a zonelayer may hold one more than its capacity for a moment.
- Example: east exit of zone 1; zone 2 has one zonelayer of capacity 1, empty: the character leaves and appears at the arrival. If it already holds one, nothing happens. If the zonelayer was removed after it published, the message comes back and the character stays where it was.

### ZoneLayerCharactersRemoveAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharactersRemoveCommand{CharacterIDs}`, sent by the game of the delivery for a temporary account, or a player with no account ([delivery](../delivery.md))
- Fields: `CharacterIDs`
- Steps:
  1. For each ID, in the order given: nothing if the character is not in the zonelayer (it may be on its way to another one).
  2. `RemoveCharacterEntityFromWorld`: the body and the character are gone, and the event says that the character left the world.
  3. Sends [`WorldCharacterForgetAction`](world.md#worldcharacterforgetaction) for the character; dropped if not delivered.
- Example: the connection of the temporary account 1, who stands in the zonelayer, closes; the command comes with `{1}`; at the next tick the body is gone, `CharacterLeft` says that it left the world, its items go with its `Character`, and the world forgets who played it. The command for `{1, 7}` where 7 is in transit takes out 1 and leaves 7 alone; it is sent again to the zonelayer that 7 enters.

### ZoneLayerCharacterHideAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterHideCommand{CharacterID}`, sent by the game of the delivery when the connection of a guest is gone, and at the start of the server ([delivery](../delivery.md))
- Fields: `CharacterID`
- Reads: the published world, for its hidden engine (`HiddenID`); `ToSelf` for the next tick while it has published nothing
- Steps:
  1. Nothing if the character is not in the zonelayer (it may be on its way to another one; it is asked again where it enters).
  2. Nothing, with an error in the log, when the world has no hidden engine: the character stays.
  3. `RemoveCharacterEntityToMove`. A character that is dead (no health) is healed whole and its place is the spawn (the position that is not a tile).
  4. `Leave`: its times become the milliseconds left.
  5. Sends [`HiddenCharacterAddAction`](hidden.md#hiddencharacteraddaction) to the hidden engine with the character, where it stood (`From{ZoneLayerID, Position}`) and the real time of this tick (`UnixMsAt`; 0 for a clock never set), with `onfail.Compensate` that puts it back where it stood ([`ZoneLayerCharacterEnterAction`](#zonelayercharacterenteraction)).
- Example: the connection of the guest 1, who stands at (200, 160), closes; the zonelayer takes it out (`CharacterLeft`, not out of the world) and the hidden engine holds it. When its player is back, it comes back at (200, 160).

## Item

### ZoneLayerCharacterItemPickupAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemPickupCommand{CharacterID, ItemEntityID}`
- Fields: `CharacterID`, `ItemEntityID`
- Config: `zonelayer.pickup.radius` (units; 32 in the world file, half of how far the normal attack reaches; public, so the client checks the reach as the server does); the stack limit of the kind ([item](../entity/item.md#kinds))
- Steps:
  1. Nothing if the character is not in the zonelayer or has no health.
  2. Nothing if no item entity has that ID, or its `ItemID` is no kind.
  3. Nothing if the `BoundingBox` of the character's body does not touch the item's `BoundingBox` grown by the radius on every side (a square).
  4. How much fits is `Inventory.RoomFor`, none when the inventory has no room for one of the kind.
  5. `RemoveItemEntityInto` with the entity of the body (the clients show the stack fly into it), then `AddItemToCharacter` with what fits (nothing when none does): the inventory is in the `Character`, in this zonelayer, so nothing is sent.
  6. What does not fit is appended to the plan as a [`ZoneLayerItemEntityAddAction`](#zonelayeritementityaddaction) with the same kind and place, from where the body stands, and the ticks that the item had left (at least 1): a new entity ID, and the character is told `CharacterInventoryFull`.
- Example: a stack of 20 rabbit furs (99 a slot) at (2500, 2500); character 1 at (1500, 2500) has every slot but one full of swords and 90 furs in the last; it picks up at tick 10: 9 go in the inventory, 11 fall again from the character as a new entity in the same tick, and the character is told its inventory is full. With 99 furs in the last slot, all 20 fall again. Character 3 going for the stack in the same tick finds it gone.

### ZoneLayerItemEntityAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `ItemID`, `Count`, `At`, `From` (where the item came from, told in `ItemAppeared` and not kept: where its monster died for loot, `At` for an item put down where it lies), `Expiry` (0: the item is never removed)
- Made by: [`ZoneLayerCharacterItemPickupAction`](#zonelayercharacteritempickupaction) (what did not fit) and [`ZoneLayerCharacterLootDropAction`](#zonelayercharacterlootdropaction), appended to the plan of the tick
- Steps:
  1. Nothing if `Count` is 0.
  2. `AddItemEntity`.
  3. If `Expiry` is above 0, `ToSelfAt(tick + Expiry)` a [`ZoneLayerItemEntityRemoveAction`](#zonelayeritementityremoveaction) for the new entity.
- Example: `Expiry` 30; a stack added at tick 10 is removed at tick 40. Room for 2 of a stack of 5 picked up at tick 10: 3 are on the ground again at tick 10 and removed at tick 40.

### ZoneLayerItemEntityRemoveAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `EntityID`
- Created by: [`ZoneLayerItemEntityAddAction`](#zonelayeritementityaddaction), set for the end of the item's expiry
- Steps:
  1. `RemoveItemEntity`; nothing if the item is no longer in the state (picked up; an entity ID is never used twice in a zonelayer).
- Example: an item picked up at tick 20 has no removal effect at tick 40; the stack that came back has a new entity and its own removal.


### ZoneLayerCharacterItemDeleteAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemDeleteCommand{CharacterID, InventoryItemID}`
- Fields: `CharacterID`, `InventoryItemID`
- Steps:
  1. `DeleteCharacterInventoryItem`: the whole stack leaves the inventory and is lost, never put on the ground; the character is told the empty slot (`CharacterInventorySlotChanged`). Nothing if the character holds no such stack.
- The client asks the player before it sends the command.
- Example: the stack 4 holds 8 furs in the slot 0; it is deleted at tick 10: the slot 0 is empty, and nothing lies on the ground.

### ZoneLayerCharacterItemSplitAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemSplitCommand{CharacterID, InventoryItemID, Count, ToSlotIndex}`
- Fields: `CharacterID`, `InventoryItemID`, `Count`, `ToSlotIndex`
- Steps:
  1. `SplitCharacterInventoryItem`: `Count` items leave the stack for the empty slot `ToSlotIndex`, as a stack with a new `InventoryItemID`; the character is told both slots. Nothing if the stack is not there, `Count` is 0 or not fewer than the stack, or the slot is not empty.
- Example: the stack 4 holds 8 furs in the slot 0; 3 are split to the slot 5: the slot 0 holds 5 (the stack 4), the slot 5 holds 3 (the stack 9, the next ID of the character).

### ZoneLayerCharacterItemMoveAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemMoveCommand{CharacterID, InventoryItemID, ToSlotIndex}`
- Fields: `CharacterID`, `InventoryItemID`, `ToSlotIndex`
- Steps:
  1. `MoveCharacterInventoryItem`: the stack goes to `ToSlotIndex`, and what that slot held goes to the slot that the stack left (a swap); both keep their IDs; the character is told both slots. Nothing if the stack is not there or `ToSlotIndex` is no other slot.
- Example: the stack 4 (furs) is in the slot 0 and the stack 5 (a sword) in the slot 1; the stack 4 moves to the slot 1: the sword is in the slot 0 and the furs in the slot 1, with their IDs.

### ZoneLayerCharacterItemEquipAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemEquipCommand{CharacterID, InventoryItemID}`
- Fields: `CharacterID`, `InventoryItemID`
- Config: `item.<name>.modifiers` ([item](../entity/item.md#equipment))
- Steps:
  1. Nothing if the character holds no such stack or its kind is no equipment.
  2. `EquipCharacterItem` with the slot of the kind (`action/equipment_slot.go`) and the modifiers of the configuration: the item goes to the slot, and what the slot held goes to the slot of the inventory that the item left, without its modifiers (a swap). The character is told both slots, the modifiers, and its stats; whoever sees it is told the kind of the weapon that it wears.
- Example: a sword (the stack 5, slot 3) is worn: the weapon slot holds the stack 5, the slot 3 is empty, and the physical attack is 10 more. A second sword worn then goes to the weapon slot, and the first to the slot the second left, with its modifier gone.

### ZoneLayerCharacterItemUnequipAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemUnequipCommand{CharacterID, SlotIndex}`
- Fields: `CharacterID`, `SlotIndex` (of the equipment)
- Steps:
  1. `UnequipCharacterItem`: what the slot holds goes to the first empty slot of the inventory, and its modifiers are removed; told as wearing is. Nothing if the slot is empty or no slot, or the inventory has no empty slot (the client does not send it then).
- Example: the weapon slot holds the stack 5 and the inventory is full: nothing; one slot is freed, and the sword goes there.

### ZoneLayerCharacterModifierExpireAction

- Kind: self
- Priority: `PrioritySystem`, so it runs before the actions that read the stats
- Fields: `CharacterID`, `ModifierID`
- Set by: [`ZoneLayerCharacterEnterAction`](#zonelayercharacterenteraction) at the tick of the end, and by whatever gives a modifier that ends (none yet)
- Steps:
  1. `ExpireCharacterModifier`: removes the modifier when it has ended by the tick, and tells it (`CharacterModifierRemoved`, expired) and the stats. Nothing when the character is not there, has no such modifier, or it ends later: the character left and came back, and carries a new end.
- `FinalStats` leaves out a modifier whose tick has come, so the stats are right even before this runs.

### ZoneLayerCharacterSkillLearnAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterSkillLearnCommand{CharacterID, InventoryItemID}`
- Fields: `CharacterID`, `InventoryItemID`
- Config: `item.<name>.modifiers` ([item](../entity/item.md#skills-and-items-that-are-used))
- Steps:
  1. Nothing if the character holds no such stack or its kind teaches no skill (`item_table.go`).
  2. The skill of the kind is made (`NewSkill`: its ID, ready at once); a skill that the game does not have is logged and not learned.
  3. `LearnCharacterSkill` with the modifiers of the item: the skill goes to the first empty slot of the skills, and the stack stays in the inventory. Nothing when the stack already taught a skill that the character has, the character owns a skill of the kind, or no slot is empty (the client does not send it then). The character is told the slot, the modifiers and its stats.
- Example: the passive skill learned from the stack 5: the slot 0 holds the stack 5 and the passive skill, and the magic attack is 10 more.

### ZoneLayerCharacterSkillUnlearnAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterSkillUnlearnCommand{CharacterID, InventoryItemID}`
- Fields: `CharacterID`, `InventoryItemID`
- Steps:
  1. `UnlearnCharacterSkill`: the skill that the stack taught leaves its slot, wherever it was moved, with the modifiers of the stack; the stack can then be learned again or deleted. Nothing when the stack taught no skill that the character has.

### ZoneLayerCharacterSkillSlotMoveAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterSkillSlotMoveCommand{CharacterID, InventoryItemID, ToSlotIndex}`
- Fields: `CharacterID`, `InventoryItemID` (the stack that taught the skill), `ToSlotIndex`
- Steps:
  1. `MoveCharacterSkillSlot`: the skill goes to the slot, and what the slot held to the slot that it left (a swap). Nothing when the stack taught no skill, or the slot is no slot or its own.

### ZoneLayerCharacterUsableItemSlotSetAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterUsableItemSlotSetCommand{CharacterID, SlotIndex, ItemID}`
- Fields: `CharacterID`, `SlotIndex` (1 to 6 on the keys are 0 to 5), `ItemID` (0: none)
- Steps:
  1. Nothing if the kind is not one that is used (`item_table.go`).
  2. `SetCharacterUsableItemSlot`: the slot names the kind; the items stay in the inventory. Nothing for a slot that is none.

### ZoneLayerCharacterItemUseAction

- Kind: intent
- Priority: `PriorityIntent`
- Command: `ZoneLayerCharacterItemUseCommand{CharacterID, InventoryItemID}`
- Fields: `CharacterID`, `InventoryItemID`
- Config: `item.<name>.cooldown_milliseconds`, and what the kind reads (`item.healing_pill.heal`)
- Steps:
  1. Nothing if the character is dead, holds no such stack, or its kind is not one that is used.
  2. `ConsumeCharacterItem`: one item off the stack, and the kind waits its cooldown, in ticks of the zonelayer rounded up. Nothing when the kind is not ready yet.
  3. What the kind does (`itemUse` of its entry): the pill heals the body (`HealEntity`), never above the most health.
- Example: a character of 70 of 100 health uses a pill (heal 50, 5 s): 100, one pill less, and a second pill does nothing for 5 s.

### ZoneLayerCharacterLootDropAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `Species`, `At`
- Made by: [`ZoneLayerCharacterCorpseLayAction`](#zonelayercharactercorpselayaction), appended to the plan of the tick after a monster died, with where it died
- Config: `<species>.loot` (the names of the items), `<species>.loot.<item>.chance_basis_points` (out of 10,000), `<species>.loot.<item>.count`, `zonelayer.item.expiry_milliseconds`, `zonelayer.loot.spread_units` ([monster](../monster.md#loot))
- Steps:
  1. Nothing for a species with no loot.
  2. For each name of `<species>.loot`, in order: a name that is no item is logged and left out; the random number of the engine (`sim.Context.Rand`) is thrown, and below the chance, `count` items go on the ground on the next place through a [`ZoneLayerItemEntityAddAction`](#zonelayeritementityaddaction) appended to the plan, `From` where it died, for the expiry in ticks (rounded up).
- The places: each item lies on the next place of the square rings around it (up to three rings, from the top left corner of each round clockwise, `zonelayer.loot.spread_units` apart) that the walls and the static entities of the map leave free, never on `At` itself, where the corpse lies; one that finds none lies at `At`.
- A replay throws the same numbers and drops the same items on the same places.
- Example: a rabbit dies at (700, 300) with furs at 5,000 and a pill at 2,000, a spread of 24: the numbers are 1,234 and 1,000: 2 furs lie at (676, 276) and the pill at (700, 276), for 60 s.

## Monster

### ZoneLayerCharacterAutoModeRunAction

- Kind: intent, sets itself again
- Priority: `PriorityIntent`
- Fields: `CharacterID`, `Round` (the round of the auto mode that it was made for)
- Reads: the map from the published zone, the occupancy of the zonelayer; if the zone is not published, `ToSelf` for the next tick
- Config: none; the range and the cooldown are those of the normal attack that the character owns
- Steps:
  1. Nothing (and it is not set again) when the character is not in the zonelayer, has no health, is not in auto mode, or its auto mode is in another round than `Round`.
  2. Sets itself again `ReactionTicks` ticks later.
  3. The focus is dropped when it is not a target, is out of the chase range of where the character is, out of its sight, or out of the activity range of its home.
  4. With no focus, the nearest target within the engage range, the sight and the activity range of its home becomes the focus, wherever the character is.
  4b. Not fleeing, with `PickupGroups`: when it has no focus, or `ItemsFirst` is on, the nearest item within its sight and the activity range of its home that it picks up (a group that is chosen; the inventory has room for one of the kind; a skill book that is not skipped, see [monster](../monster.md#auto-mode-of-a-person)) is the item that it goes to. Within `zonelayer.pickup.radius` of it, a [`ZoneLayerCharacterItemPickupAction`](#zonelayercharacteritempickupaction) is added to the plan; else it walks to half the radius from the item by `TileMap.FindPath` at each reaction. With no way to the item it goes on as it would with none. The item comes before steps 5 to 8.
  5. With a focus: a [`ZoneLayerCharacterSkillCastAction`](#zonelayercharacterskillcastaction) is added to the plan for each skill the character owns that has the target within reach and is ready, in the order that it owns them; when there is none, the character goes toward the target, to half the widest reach of its skills from it, by the way that `TileMap.FindPath` works out, and lets the target go when there is no way.
  6. While it is alarmed or a person is within the threat range, it runs away (a flight is planned once: while a walk in the run gait is on, no other is planned). A walk that is on (`WalkActivity`) is never planned again, except the walk to a focus, which is planned at each reaction.
  7. With no focus and no target, no walk on, and out of the patrol range, goes back toward the middle of it.
  8. With no focus, no walk on and within the patrol range, with the chance `PatrolMovePercent` walks to a place within `PatrolMaxDistance` that `TileMap.RandomNearbyPlace` finds, and else stays; with a patrol range of 0 it always stays.
- Example: a rabbit with a patrol range of 192 and a reaction of 20 ticks sees a person 200 units away: it goes after it, one reaction after another, and hits it when it is within the 48 units of its normal attack and the cooldown has passed.

### ZoneLayerCharacterAutoModeSetAction

- Kind: intent
- Priority: `PriorityIntent`
- Fields: `CharacterID`, `On`, `TargetKinds`, `PickupGroups`, `SkipOwnedSkillBooks`, `ItemsFirst` (`On` false turns the mode off; the commands that steer the character send it with the rest at zero)
- Command: `ZoneLayerCharacterAutoModeSetCommand{CharacterID, On, TargetKinds, PickupGroups, SkipOwnedSkillBooks, ItemsFirst}`; the commands that steer the character (a move, a skill, a pick up, an exit) begin with this action turned off, a line of chat does not
- Steps:
  1. Nothing when the character is not in the zonelayer.
  2. Off: nothing when the mode is off; else the mode is off and the focus is dropped.
  3. On, from off: the character has to have a reaction; its home is where it is, it has no focus, the mode goes into the next round, and a [`ZoneLayerCharacterAutoModeRunAction`](#zonelayercharacterautomoderunaction) of the round is set for the next tick.
  4. On, when it is on: only the choices change (the kinds of target and what it picks up); the home, the focus and the round stay.
- Example: a person with the combat mode on at tick 5 gets its first run at tick 6; a move at tick 9 turns the mode off, and the run set for tick 16 ends because the mode is off; the mode turned on at tick 20 is in round 2, and a run of round 1 that is still waiting ends.

### ZoneLayerSpawnerAddAction

- Kind: message
- Priority: `PriorityResolve`
- Fields: `Spawner` (the entity of the zone: [spawner](../entity/spawner.md))
- Sent by: [`ZoneSpawnerAddAction`](zone.md#zonespawneraddaction) and [`ZoneSpawnersSendAction`](zone.md#zonespawnerssendaction)
- Steps:
  1. `AddSpawner`: the zonelayer keeps the spawner with the number the zone gave it (`EntityID`). A spawner that is already there is not added again, and nothing else happens.
  2. A [`ZoneLayerSpawnerSpawnAction`](#zonelayerspawnerspawnaction) with `Fill` is set for the next tick.

### ZoneLayerSpawnerSpawnAction

- Kind: system, sets itself again
- Priority: `PriorityIntent`
- Fields: `SpawnerID`, `Fill`
- Reads: the zone from the published zone, the occupancy of the zonelayer; if either is missing, `ToSelf` for the next tick
- Schedule: every `RefillEveryTicks` ticks of the spawner
- Sent by: [`ZoneLayerSpawnerAddAction`](#zonelayerspawneraddaction), and itself
- Note: `SpawnerID` is the `EntityID` of the spawner in the zone
- Steps:
  1. Sets itself again.
  2. `DropStalePendingMonsters`: the monsters that were asked of the world more than 200 ticks ago and have not come are let go of.
  3. Asks for one monster when the spawner keeps fewer than `MaxAlive` alive and on their way, and for all that it lacks the first time (`Fill`).
  4. Each monster is asked of the world ([`WorldCharacterCreateAction`](world.md#worldcharactercreateaction)) at a place of the circle of the spawner where its body fits, found in 8 tries by the seeded random numbers; `AddPendingMonsters` counts it.
- Example: `MaxAlive` 15 and 4 alive: it asks for one every `RefillEveryTicks` ticks, until 15.

### ZoneLayerCharacterCorpseLayAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `CharacterID`
- Created by: [`ZoneLayerCharacterDamageAction`](#zonelayercharacterdamageaction), set for the tick after a monster died, so the client sees it fall before its corpse and its loot come
- Steps:
  1. Nothing if the character or its body is not in the zonelayer, or the body has health.
  2. `ReplaceMonsterWithCorpse`: the monster leaves the zonelayer and its corpse lies where it died (`CorpseAppeared`, told with `from` at its own place, so the client shows it fall), and a [`ZoneLayerCorpseEntityRemoveAction`](#zonelayercorpseentityremoveaction) is set for the tick that it expires at.
  3. Its loot is appended to the plan of the tick ([`ZoneLayerCharacterLootDropAction`](#zonelayercharacterlootdropaction)), from where it died. The items come after the commands of the tick, so the server lets them be picked up from the tick after.
- Example: a rabbit dies at tick 50: at 50 it stands with 0 health; at 51 its corpse lies and its loot is on the ground; at 52 an item can be picked up.

### ZoneLayerCorpseEntityRemoveAction

- Kind: made
- Priority: `PriorityResolve`
- Fields: `EntityID`
- Created by: [`ZoneLayerCharacterCorpseLayAction`](#zonelayercharactercorpselayaction), for the tick that the corpse expires at
- Steps:
  1. `RemoveCorpseEntity`; nothing when the entity is not a corpse.

## Chat

### ZoneLayerChatSendAction

- Kind: intent, message
- Priority: `PriorityResolve`
- Command: `ZoneLayerChatSendCommand{FromID, Text}`
- Fields: `FromID`, `Text`
- Sent by: [`ZoneChatSendAction`](zone.md#zonechatsendaction), once per zonelayer; dropped if not delivered
- Steps:
  1. `SendMessage`: kept in the chat table (last 100); the events get it with the real time of its tick (`UnixMsAt`, from the clock of the zonelayer; 0 when it has none).
- Note: the sender need not be in this zonelayer (a zone message may come from another).
- Example: tick 5 "hello zonelayer": recorded, its clients told. A zone message at tick 5 reaches zonelayers 1 and 2 at tick 6.

### ZoneLayerClockSyncAction

- Kind: system
- Priority: `PrioritySystem`
- Command: `ZoneLayerClockSyncCommand{UnixMs}`, sent by what is outside the game (`clockgamecluster.ClockSyncer`, [server](../server.md#the-real-time))
- Fields: `UnixMs` (the real time now, in milliseconds since 1970)
- Steps:
  1. `SyncClock`: the clock of the zonelayer is the time sent at the tick the action runs in (`state.Clock{UnixMs, Tick}`). The real time of any tick is worked out from it, in the ticks of the zonelayer (`UnixMsAt`): what a client is told of a time (R9).
- Example: ticks of 50 ms, the time 1,800,000,000,000 at tick 100: a message sent at tick 120 is told as sent at 1,800,000,001,000.

### ZoneLayerPopulateAction

- Kind: system
- Priority: `PriorityResolve`
- Fields: none
- Set by: [`ZoneZoneLayerCreateAction`](zone.md#zonezonelayercreateaction), as an action that the zonelayer starts with, for its first tick
- Steps:
  1. Nothing when the zonelayer is populated already.
  2. Reads the zone of the zonelayer from the stable view (on the next tick again when it is not there yet), tells the zonelayer the size of its map (`PrepareOccupancy`) and puts on it each of the static entities of the zone (`AddStaticEntity`), each with an ID of its own.
  3. Sends the world a [`WorldCharacterCreateAction`](world.md#worldcharactercreateaction) for each townsfolk of the zone (`TownsfolkTemplateOf`: the species townsfolk, its role as its name, its look, its way, health 1, `townsfolk.walk_speed_per_second`, `townsfolk.radius` and `townsfolk.visibility`), at the first point of its way, with this zonelayer as the one it enters; `onfail.Drop`. The world gives it its ID and sends it back as a [`ZoneLayerCharacterEnterAction`](#zonelayercharacterenteraction).
- Example: a zone with 230 static entities and two zonelayers: each zonelayer puts its 230 on its map at its first tick or the next, and blocks the cells of their collision.

### ZoneLayerTownsfolkWalkAction

- Kind: intent, sets itself again
- Priority: `PriorityIntent`
- Fields: `CharacterID`, `Go` (it walks to the next point now, instead of looking whether the townsfolk stands)
- Reads: the map from the published zone, the occupancy of the zonelayer; if the zone is not published, `ToSelf` for the next tick
- Config: `townsfolk.reaction_ticks`, `townsfolk.pause_min_milliseconds`, `townsfolk.pause_max_milliseconds`
- Set by: [`ZoneLayerCharacterEnterAction`](#zonelayercharacterenteraction), for a townsfolk whose way has two points or more
- Steps:
  1. Nothing (and it is not set again) when the character is not in the zonelayer or its way does not walk.
  2. Without `Go`: when the townsfolk still walks, sets itself again `townsfolk.reaction_ticks` ticks later; when it stands, sets itself with `Go` after a pause picked by the random of the engine between the two pauses (in ticks of the zonelayer, at least 1).
  3. With `Go`: sets itself without `Go` `townsfolk.reaction_ticks` ticks later, moves the way on to its next point (`AdvanceCharacterWay`: at an end it turns back), and walks to that point by the way that `TileMap.FindPath` works out (at most 256 points), as a [`ZoneLayerCharacterMoveToReplaceAction`](#zonelayercharactermovetoreplaceaction) and a [`ZoneLayerCharacterMoveToAction`](#zonelayercharactermovetoaction); with no way it stays, and the next `Go` is for the point after.
- Example: a pig with the way (1690, 1810), (1800, 1850), (1740, 1930), a reaction of 10 ticks and pauses of 1,500 to 4,000 ms stands at its first point; 30 to 80 ticks later it walks to the second, then waits again, walks to the third, and comes back by the second.

### ZoneLayerSpawnersRequestAction

- Kind: system
- Priority: `PriorityResolve`
- Fields: none
- Set by: [`ZoneZoneLayerCreateAction`](zone.md#zonezonelayercreateaction), as an action that the zonelayer starts with, for its first tick
- Steps:
  1. Sends [`ZoneSpawnersSendAction`](zone.md#zonespawnerssendaction) to the zone of the zonelayer with its own ID (`Context.Self`); `onfail.Retry`.
- Note: only the zonelayer knows its own ID, which the cluster gave it after the request.

## ZoneLayerCharacterSayAction

The player makes its character say a line over its head: `Kind` (`state.BubbleKind`) and the `Variant` that its client picked; the server holds no text. `State.Say` refuses a character with no body here and a kind that is none, and a character that said a line less than `player.say.min_interval_milliseconds` ago (`Character.sayReadyTick`); a dead character may say. It raises `CharacterSaid`, told to the owners of the sight that see the body and to the owner of the speaker's own sight; for a body that is off the ground the owners are none and only the character is told.
