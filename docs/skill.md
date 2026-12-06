# Stats and skills

Each character has stats of its own (`state.CharacterStats`) and owns the skills that it was given (`state.Skills`; the kinds of skill are in package [`sim/action`](../server/game/sim/action), next to their actions). Both are kept in the `Character` of the zonelayer ([character](entity/character.md)) and travel with it; what a species starts with is in the configuration.

## Stats

Every stat is a whole number, and anything can change it while the character plays (`SetCharacterStats`, [character](entity/character.md)). The speed, the sight, the radius and the visibility are stats too, and the body follows them.

The rules read the final stats (`Character.FinalStats(tick)`): the stats with the modifiers of what the character wears and of what else gives one ([character](entity/character.md#equipment-and-modifiers)). What every event and view tells of the stats is the final ones; the stats themselves change only for good (a level, not built).

| Stat | Meaning |
|---|---|
| `MaxHealth` | how much health the character has at most, and has when it is made; the health that it has now is on its body |
| `MaxEnergy` | how much energy it has at most, and has when it is made, like the health: the energy it has now is on its body. No rule spends it yet |
| `PhysicalAttack`, `MagicAttack` | what its skills scale, by the kind of damage ([damage](#damage)) |
| `PhysicalDefense`, `MagicDefense` | taken away from the damage of the same kind that hits it |
| `CriticalRateBasisPoints`, `CriticalDamageBasisPoints` | how often a hit is critical and how much more it deals; 10,000 is the whole |
| `Accuracy`, `Dodge` | how well it hits and how well it avoids a hit |
| `SpeedPerSecond` | how far it goes in a second, in units; a zonelayer works out how far that is in a tick, rounded to the nearest unit with a half up (`state.RoundedPerTick`) |
| `SightUnits` | how far it sees, in units, at most `MaxSightUnits` ([sight](sight.md)) |
| `Radius` | how far its body reaches from its middle, in units |
| `Visibility` | who is told of its body: `VisibleInSight` or `VisibleToAll` ([sight](sight.md)) |
| `Enlightenment`, `Luck` | no rule reads them yet |

## Progress and who knows what

`state.CharacterProgress` is how far a character has come: `SpiritualQi` and `Experience` (32 bits), `MajorRealm` and `MinorRealm` (the cultivation: a major realm and the minor one in it, each at most 100) and `Level` (at most 100,000,000). It is not a stat: it grows as the character plays (`SetCharacterProgress`), and no rule raises it yet.

What is known of a character depends on who asks, and each kind of information has its own event (`zonelayer/event`):

| Who knows | What | Event |
|---|---|---|
| everyone who sees its body | the public stats (`state.PublicStats`: the most health, the most energy, the radius, the visibility), the health and the energy | `CharacterEntered`, `CharacterPublicChanged`, `EntityHealthChanged` |
| the other characters of its group in the zonelayer, in sight or not | the shared stats (`Group.SharedStats()`: the public ones, `Group.ShareStats`, and the sight when the group shares its sight) and its progress | `CharacterGroupChanged`, `CharacterGroupLeft` |
| the character itself | all of it | `CharacterOwnChanged` |

`ZoneLayerView` holds the same three: the entities with the public stats, `OwnStats` and `OwnProgress` of the viewer, and `GroupMembers`; and the slots of the inventory of the viewer, `OwnInventory` ([item](entity/item.md#inventory)), of its equipment, `OwnEquipment`, its modifiers, `OwnModifiers`, the slots of its skills and of the items that it uses, `OwnSkillSlots` and `OwnUsableItemSlots`, and the milliseconds left of the kinds of item and of the skills that it cannot use yet, `OwnItemCooldowns` and `OwnSkillCooldowns`. Everyone who sees a body is also told the look that its player chose (`LookID`), its major realm (`MajorRealm`), which with the look give its body, and the kind of the weapon that it wears (`WeaponItemID`), the only thing that it wears that is drawn. `SetCharacterStats` and `SetCharacterProgress` tell all three.

## Skills

- A skill is a value (`state.Skill`, R13) that the character owns, one of each kind at most: `ID`, `Castable` (false for a passive skill, which works by being owned), `ReadyAtTick` and `WithReadyAtTick`, `Clone`, `Encode` and `Hash`. The package `state` knows only this small interface, `state.Skills`, `state.SkillID` and `state.SkillDecoder`, so it imports nothing of skills or actions.
- A character can use a skill only when it owns it: the cast action does nothing for a character that does not.
- The kinds of skill are in `action`, each with the actions that it makes (`skill_normal_attack.go`, `skill_magic_focus.go`, `skill_dragon_flight.go`). The number of each is in `skill_id.go` (1 is the normal attack, 2 the passive `magic_focus`, 3 `dragon_flight`, never reused) and its name in the configuration (`normal_attack`, `magic_focus`, `dragon_flight`).
- A character owns the skills of its species (`<species>.skills`) and the ones that it learns from an item, each in a slot of its skills ([item](entity/item.md#skills-and-items-that-are-used)); the normal attack is in no slot and is never unlearned.
- Every skill that is cast goes through `ZoneLayerCharacterSkillCastAction` (`CastSkill` of the protocol), on a character or on a point; the skill reads the target it is for (`CastContext{CasterID, TargetCharacterID, TargetPoint, Seq}`). A cast with a number (`Seq`) is told once what it made, whatever the skill: `CommandResolved` with the projectile it threw, or with none, so the client mends what it showed.
- A skill that works in an engine has a method for it, and the cast action asks for it through a small interface that the cast action defines (R1): `ZoneLayerAction(CastContext) sim.Action[*zonelayerstate.State]` for the zonelayer. A skill that moves to the zone later gets a `ZoneAction` the same way. The skill is made of ordinary actions; if the kinds show a pattern, it is refactored then.
- The caster keeps its skill. What the skill remembers is in the skill (a cooldown is the tick at which it is ready again, `ReadyAtTick`), and the action that uses it writes the new skill back (`SetCharacterSkill`). Through an exit the tick is carried as the milliseconds left and comes back in ticks of the zonelayer entered, rounded up (`WithReadyAtTick`, [character](entity/character.md#equipment-and-modifiers)).
- The auto mode and the protocol read a reach or a cooldown by small interfaces of their own (`RangeUnits()`, `CooldownMilliseconds()`).
- A new kind of skill is a new type in `action`, an entry in `skillConstructorsByName` and one in `skillDecodersByID` (`skill_table.go`), and its actions. `SkillDecoder` is given to every decode of a character, a template or a state (`DecodeSkills`, `DecodeCharacter`, `DecodeState`), and `action.DecodeZoneLayerState` is the one registered for the state.
- The client is told the skills of each character (`CharacterDetail.skills`: the number, whether it is cast, the reach, the cooldown in milliseconds, and for a skill that throws a projectile where it starts and how fast it flies) and acts on its own.

### Normal attack

| Number | Meaning |
|---|---|
| `range_units` | from the middle of the caster to the nearest unit of the body of the target (default 64) |
| `damage_scale_basis_points` | how much of the attack it deals: 10,000 is 100 percent (default 10,000) |
| `cooldown_milliseconds` | how long after a hit it cannot be used again (default 1,000); the cooldown is worked out in ticks of the zonelayer at the hit, rounded up |

- Out of reach: the attack is told as a miss (`hit` false) and costs no cooldown.
- In reach and ready: told as a hit that begins the cooldown, and a damage is added to the plan ([`ZoneLayerCharacterNormalAttackTriggerAction`](action/zonelayer.md#zonelayercharacternormalattacktriggeraction)).
- In reach and not ready: nothing is told.

### Dragon flight

A projectile cast at a point ([projectile](entity/projectile.md)): it starts `start_units` from the caster on the line toward the point, flies `speed_per_second` until it is `range_units` from where the caster stood, goes through every character that it passes (the caster aside), and hits each once with magic damage of the scale. The art draws two dragons; they are one projectile.

| Number | Meaning |
|---|---|
| `range_units` | how far from the caster it flies (default 443) |
| `start_units` | how far from the caster it starts (default 42) |
| `radius_units` | how far from its middle it hits a body: the nearest unit of the body (default 42) |
| `speed_per_second` | units a second, worked out in units a tick of the zonelayer, rounded with a half up (default 406) |
| `damage_scale_basis_points` | how much of the magic attack it deals (default 15,000) |
| `cooldown_milliseconds` | how long after a cast it cannot be cast again (default 3,000), in ticks of the zonelayer at the cast, rounded up |

- A cast at the point where the caster stands, by a caster that is dead or has no body, or before the skill is ready: nothing ([`ZoneLayerCharacterDragonFlightTriggerAction`](action/zonelayer.md#zonelayercharacterdragonflighttriggeraction)).
- Each tick the projectile flies a stretch and hits the characters whose body the stretch touches for the first time ([`ZoneLayerProjectileEntityMoveAction`](action/zonelayer.md#zonelayerprojectileentitymoveaction)); at the end of its range it is gone.
- The default numbers come from the art of the effect (from 42 to 443 units in about a second, with a radius of 42).

## Damage

A hit has a kind (`DamageKind` in `action/damage_kind.go`), which says the attack of the caster that it scales and the defense of the target that is taken away from it, a table (`damageStatsByKind`): `PhysicalDamage` (1: the physical attack and defense; the normal attack) and `MagicDamage` (2: the magic attack and defense; dragon flight). A hit of no kind does nothing.

`state.DamageOf(attack, scale, defense)`, with the final attack of the caster and the final defense of the target of the kind:

1. `attack * scale / 10000` in 64 bits, the rest dropped.
2. Less the defense.
3. Never less than 0, and never more than the largest health.

| Attack | Scale | Defense | Damage |
|---|---|---|---|
| 10 | 10000 | 3 | 7 |
| 6 | 8000 | 0 | 4 |
| 10 | 8000 | 3 | 5 |
| 5 | 10000 | 9 | 0 |

A damage of 0 changes nothing and tells nothing.

## Configuration

For each species (`player` for a person, `monster.rabbit` for a rabbit; the file of each is `player_config.go`, `monster_rabbit_config.go`):

| Variable | Meaning |
|---|---|
| `<species>.stats.max_health`, `.max_energy`, `.physical_attack`, `.magic_attack`, `.physical_defense`, `.magic_defense`, `.critical_rate_basis_points`, `.critical_damage_basis_points`, `.accuracy`, `.dodge`, `.speed_per_second`, `.sight_units`, `.radius`, `.enlightenment`, `.luck` | the stats, each a whole number from 0 to 100,000,000 |
| `<species>.stats.visibility` | `"sight"` or `"all"` |
| `<species>.progress.spiritual_qi`, `.experience` | the progress when it is made, each from 0 to 4,294,967,295 |
| `<species>.progress.major_realm`, `.minor_realm` | from 0 to 100 |
| `<species>.progress.level` | from 0 to 100,000,000 |
| `<species>.skills` | the names of the skills that it owns when it is made (`normal_attack`); a name that is no skill is left out and logged |
| `<species>.skill.<name>.<number>` | the numbers of that skill for the species |

The numbers of a skill are not declared: the skill reads them when it is made (`config.Lazy`), and a number that the document leaves out or spoils is the default of the skill, with one line in the log. They are kept in the snapshot all the same, so a replay reads the same numbers. A change of the configuration does not change a character or a spawner that exists: each holds its own skills.
