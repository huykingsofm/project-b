# Monsters

A monster is a character that no person plays: it has a species, a spawner makes it, and what it does by itself is its auto mode. Each action has its own entry in [docs/action](action/index.md): [`WorldCharacterCreateAction`](action/world.md#worldcharactercreateaction), [`ZoneLayerCharacterAutoModeRunAction`](action/zonelayer.md#zonelayercharacterautomoderunaction), [`ZoneLayerSpawnerAddAction`](action/zonelayer.md#zonelayerspawneraddaction), [`ZoneLayerSpawnerSpawnAction`](action/zonelayer.md#zonelayerspawnerspawnaction), [`ZoneLayerCorpseEntityRemoveAction`](action/zonelayer.md#zonelayercorpseentityremoveaction).

## Code

| Where | What |
|---|---|
| `sim/state` | `Species`, `AutoMode`, `AutoTargetKinds`, `CharacterTemplate`, `SpawnerPlace`, `SpawnerSpec` |
| `sim/state/zonelayer` | `Spawner`, the corpse ([corpse](entity/corpse.md)), the species, spawner and auto mode of a [character](entity/character.md) |
| `sim/action` | `monster_config.go`: the variables and the table of definitions by species |
| `sim/tilemap` | `FindPath`, `RandomNearbyPlace` ([tilemap](tilemap.md)) |
| `worldfile` | the spawners of a map ([world file](world_file.md#the-map-file)) |

## Species

- `Character.Species()`: 0 is a person, 1 a rabbit.
- Only a monster is a target of the target `monsters`, and only a monster has a corpse.
- A new species is an entry in `monsterDefinitionsBySpecies` and in `corpseKindsBySpecies`.

## Configuration

| Variable | Meaning |
|---|---|
| `monster.rabbit.max_health`, `monster.rabbit.radius` | health and radius of the body, in units |
| `monster.rabbit.attack`, `monster.rabbit.defense` | the other stats ([skill](skill.md)) |
| `monster.rabbit.skills`, `monster.rabbit.skill.normal_attack.range_units`, `.damage_scale_basis_points`, `.cooldown_milliseconds` | the skills that it owns when it is made, and the numbers that they have for it (the normal attack: 48 units, 80 percent, 1,500 ms) |
| `monster.rabbit.speed_per_second` | units a second; the world file is refused when it is not a whole number of units in the tick of a zone that has a spawner of rabbits |
| `monster.rabbit.visibility` | who is told of a rabbit and of its corpse: `"sight"` for the ones whose sight reaches it, `"all"` for everyone who watches the zonelayer, wherever they are and whatever their group ([sight](sight.md)) |
| `monster.rabbit.corpse_ms` | how long the corpse lies, in milliseconds |
| `monster.rabbit.auto.patrol_range`, `.activity_range`, `.engage_range`, `.chase_range` | the ranges of its auto mode, in units |
| `monster.rabbit.auto.reaction_ticks` | ticks between two reactions |
| `monster.rabbit.auto.target_kinds_bitmask` | whom it goes after, as a sum of bits: 1 the characters of another group, 2 the monsters, 4 the people |
| `monster.rabbit.spawner.max_alive` | how many rabbits a spawner keeps alive at most |
| `monster.rabbit.spawner.refill_every_milliseconds` | how often a spawner that has fewer makes one; a whole number of ticks of the zone |

## Auto mode

- `state.AutoMode`: the ranges, the targets and the reaction in ticks.
- Group 0 is the group of no one: a character in no group is a target of another that is in none.
- Home is where the character enters; the patrol range and the activity range are round it, the chase range is round where the character is.

## Death

- A monster that dies is taken out of the zonelayer (`CharacterLeft`) and its corpse lies where it died for `CorpseTicks` (`CorpseAppeared`, `CorpseDisappeared`).
- The spawner counts the one that is gone and makes another when its turn comes.
- A person that dies stays where it is.

## Not built

- The reaction of a character that is hit (it goes after whom hits it).
- Skills other than the normal attack (`zoneLayerCharacterCanNormalAttack` is the one place that reads them).
- A way that goes round farther than the window of `FindPath`.
- Auto mode for people: it is the same action and the same data, and a command that turns it on is not made.
- The loot.
