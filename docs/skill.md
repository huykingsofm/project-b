# Stats and skills

Each character has stats of its own (`state.Stats`) and owns the skills that it was given (`state.Skills`). Both are values that are kept in the `Character` of the zonelayer ([character](entity/character.md)) and travel with it; what a species starts with is in the configuration.

## Stats

| Stat | Meaning |
|---|---|
| `MaxHealth` | how much health the character has at most, and has when it is made; the health that it has now is on its body |
| `Attack` | what its skills scale |
| `Defense` | taken away from the damage that hits it |

## Skills

- A character can use a skill only when it owns it: the action of a skill does nothing for a character that does not.
- A skill is `state.Skill`: `ID` (a kind, in `state/skill.go`: 1 is the normal attack), `RangeUnits` (from the middle of the caster to the nearest unit of the body of the target) and `DamageScaleBasisPoints`.
- The scale is a whole number of basis points: 10,000 is 100 percent, so it has two decimals of a percent. The normal attack of a person deals 10,000, the one of a rabbit 8,000.
- The client is told the skills of each character (`CharacterDetail.skills`) and acts on the range of its own.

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
| `<species>.starting_skills` | the names of the skills that it owns when it is made (`normal_attack`) |
| `<species>.skill.<name>.range_units` | how far that skill reaches for the species |
| `<species>.skill.<name>.damage_scale_basis_points` | how much of the attack it deals for the species |

A new skill is a new name in `skillIDsByName` and its numbers for each species in `characterDefinitionsBySpecies` (`sim/action/character_config.go`); a name that is none is refused with the configuration. The cooldown of the normal attack is still `zonelayer.normal_attack.cooldown_ms`.
