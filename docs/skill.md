# Stats and skills

Each character has stats of its own (`state.CharacterStats`) and owns the skills that it was given (`state.Skills`; the kinds of skill are in package [`sim/action`](../server/game/sim/action), next to their actions). Both are kept in the `Character` of the zonelayer ([character](entity/character.md)) and travel with it; what a species starts with is in the configuration.

## Stats

| Stat | Meaning |
|---|---|
| `MaxHealth` | how much health the character has at most, and has when it is made; the health that it has now is on its body |
| `Attack` | what its skills scale |
| `Defense` | taken away from the damage that hits it |

## Skills

- A skill is a value (`state.Skill`, R13) that the character owns, one of each kind at most: `ID`, `Clone`, `Encode` and `Hash`. The package `state` knows only this small interface, `state.Skills`, `state.SkillID` and `state.SkillDecoder`, so it imports nothing of skills or actions.
- A character can use a skill only when it owns it: the cast action does nothing for a character that does not.
- The kinds of skill are in `action`, each with the actions that it makes (`skill_normal_attack.go`). The number of each is in `skill_id.go` (1 is the normal attack, never reused) and its name in the configuration (`normal_attack`).
- A skill that works in an engine has a method for it, and the cast action asks for it through a small interface that the cast action defines (R1): `ZoneLayerAction(CastContext) sim.Action[*zonelayerstate.State]` for the zonelayer. A skill that moves to the zone later gets a `ZoneAction` the same way. The skill is made of ordinary actions; if the kinds show a pattern, it is refactored then.
- The caster keeps its skill. What the skill remembers is in the skill (a cooldown is the tick at which it is ready again), and the action that uses it writes the new skill back (`SetCharacterSkill`).
- The auto mode and the protocol read a reach or a cooldown by small interfaces of their own (`RangeUnits()`, `CooldownMilliseconds()`).
- A new kind of skill is a new type in `action`, an entry in `skillConstructorsByName` and one in `skillDecodersByID` (`skill_table.go`), and its actions. `SkillDecoder` is given to every decode of a character, a template or a state (`DecodeSkills`, `DecodeCharacter`, `DecodeState`), and `action.DecodeZoneLayerState` is the one registered for the state.
- The client is told the skills of each character (`CharacterDetail.skills`: the number, the reach and the cooldown in milliseconds) and acts on its own.

### Normal attack

| Number | Meaning |
|---|---|
| `range_units` | from the middle of the caster to the nearest unit of the body of the target (default 64) |
| `damage_scale_basis_points` | how much of the attack it deals: 10,000 is 100 percent (default 10,000) |
| `cooldown_milliseconds` | how long after a hit it cannot be used again (default 1,000); the cooldown is worked out in ticks of the zonelayer at the hit, rounded up |

- Out of reach: the attack is told as a miss (`hit` false) and costs no cooldown.
- In reach and ready: told as a hit that begins the cooldown, and a damage is added to the plan ([`ZoneLayerCharacterNormalAttackTriggerAction`](action/zonelayer.md#zonelayercharacternormalattacktriggeraction)).
- In reach and not ready: nothing is told.

## Damage

`state.DamageOf(attack, scale, defense)`:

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

For each species (`world.join` for a person, `monster.rabbit` for a rabbit):

| Variable | Meaning |
|---|---|
| `<species>.max_health`, `.attack`, `.defense` | the stats |
| `<species>.skills` | the names of the skills that it owns when it is made (`normal_attack`); a name that is no skill is left out and logged |
| `<species>.skill.<name>.<number>` | the numbers of that skill for the species |

The numbers of a skill are not declared: the skill reads them when it is made (`config.Lazy`), and a number that the document leaves out or spoils is the default of the skill, with one line in the log. They are kept in the snapshot all the same, so a replay reads the same numbers. A change of the configuration does not change a character or a spawner that exists: each holds its own skills.
