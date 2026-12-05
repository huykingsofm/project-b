# Monsters

A monster is a character that no person plays: it has a species, a spawner makes it, and what it does by itself is its auto mode. Each action has its own entry in [docs/action](action/index.md): [`WorldCharacterCreateAction`](action/world.md#worldcharactercreateaction), [`ZoneLayerCharacterAutoModeRunAction`](action/zonelayer.md#zonelayercharacterautomoderunaction), [`ZoneLayerSpawnerAddAction`](action/zonelayer.md#zonelayerspawneraddaction), [`ZoneLayerSpawnerSpawnAction`](action/zonelayer.md#zonelayerspawnerspawnaction), [`ZoneLayerCorpseEntityRemoveAction`](action/zonelayer.md#zonelayercorpseentityremoveaction).

## Code

| Where | What |
|---|---|
| `sim/state` | `Species`, `AutoMode`, `AutoTargetKinds`, `CharacterTemplate`, `SpawnerPlace`, `SpawnerSpec` |
| `sim/state/zonelayer` | `Spawner`, the corpse ([corpse](entity/corpse.md)), the species, spawner and auto mode of a [character](entity/character.md) |
| `sim/action` | `character_config.go`: the variables and the table of definitions by species (`characterDefinitionsBySpecies`) |
| `sim/tilemap` | `FindPath`, `RandomNearbyPlace` ([tilemap](tilemap.md)) |
| `worldfile` | the spawners of the world file ([world file](world_file.md)) |

## Species

- `Character.Species()`: 0 is a person, 1 a rabbit.
- A monster has no name (`Name()` is empty): a client names it by its species, the word `species.<name>.name` in the language of the player, from the species that the view of the world tells (`worldfile.SpeciesContentThings()`).
- Only a monster is a target of the target `monsters`, and only a monster has a corpse.
- A new species is an entry in `characterDefinitionsBySpecies` and in `corpseKindsBySpecies`.

## Configuration

| Variable | Meaning |
|---|---|
| `monster.rabbit.stats.*` | the stats of a rabbit: health, attacks, defenses, speed, sight, radius, visibility and the rest ([skill](skill.md)) |
| `monster.rabbit.skills`, `monster.rabbit.skill.normal_attack.range_units`, `.damage_scale_basis_points`, `.cooldown_milliseconds` | the skills that it owns when it is made, and the numbers that they have for it (the normal attack: 48 units, 80 percent, 1,500 ms) |
| `monster.rabbit.stats.speed_per_second` | units a second; how far that is in a tick is rounded (`state.RoundedPerTick`) |
| `monster.rabbit.stats.visibility` | who is told of a rabbit and of its corpse: `"sight"` for the ones whose sight reaches it, `"all"` for everyone who watches the zonelayer, wherever they are and whatever their group ([sight](sight.md)) |
| `monster.rabbit.corpse_ms` | how long the corpse lies, in milliseconds |
| `monster.rabbit.stats.sight_units` | how far a rabbit sees, in units: it goes after nothing beyond it ([sight](sight.md)) |
| `monster.rabbit.auto.patrol_range`, `.activity_range`, `.engage_range`, `.chase_range` | the ranges of its auto mode, in units |
| `monster.rabbit.auto.reaction_ticks` | ticks between two reactions |
| `monster.rabbit.auto.target_kinds_bitmask` | whom it goes after, as a sum of bits: 1 the characters of another group, 2 the monsters, 4 the people |
| `monster.rabbit.spawner.max_alive` | how many rabbits a spawner keeps alive at most |
| `monster.rabbit.spawner.refill_every_milliseconds` | how often a spawner that has fewer makes one; a whole number of ticks of the zone |
| `monster.rabbit.loot`, `monster.rabbit.loot.<item>.chance_basis_points`, `.count` | the names of the items that a rabbit may drop, and for each the chance out of 10,000 and how many ([loot](#loot)) |

## Auto mode

- `state.AutoMode`: the ranges, the targets, the reaction in ticks and the round.
- A target must be within the sight of the character as well as its engage range, and is let go when it is out of it.
- Group 0 is the group of no one: a character in no group is a target of another that is in none.
- Home is where the character enters; the patrol range and the activity range are round it, the chase range is round where the character is.

## Auto mode of a person

- The same action and data as a monster's, turned on and off by [`ZoneLayerCharacterAutoModeSetAction`](action/zonelayer.md#zonelayercharacterautomodesetaction), from the client message `SetAuto` of an `AutoKind`:

| Kind | `state.AutoTargetKinds` | Goes after |
|---|---|---|
| `AUTO_KIND_NORMAL` | `AutoTargetsNormal` | monsters |
| `AUTO_KIND_COMBAT` | `AutoTargetsCombat` | every enemy: monsters, and people of another group or of none |
| `AUTO_KIND_AGGRESSIVE` | `AutoTargetsAggressive` | anyone, people of its own group too |
| `AUTO_KIND_OFF` | none | the mode is off |

- It has no patrol range, so it stays where it was turned on (its home) and goes back there when it has no target.
- Its ranges and its reaction are `player.auto.activity_range`, `.engage_range`, `.chase_range` (units) and `.reaction_ticks`.
- It uses each skill that it owns that is ready and in reach.
- Any command that steers the character turns the mode off.

## Death

- A monster that dies stands with no health for the rest of the tick; in the next tick ([`ZoneLayerCharacterCorpseLayAction`](action/zonelayer.md#zonelayercharactercorpselayaction)) it is taken out of the zonelayer (`CharacterLeft`) and its corpse lies where it died for `CorpseTicks` (`CorpseAppeared`, `CorpseDisappeared`).
- The spawner counts the one that is gone and makes another when its turn comes.
- A person that dies stays where it is.

## Loot

- A monster that dies drops its loot around where it died: [`ZoneLayerCharacterLootDropAction`](action/zonelayer.md#zonelayercharacterlootdropaction), appended to the plan of the tick after it died, when its corpse is laid; each item flies from where it died to its place, on the client.
- Each item of `<species>.loot` is thrown on its own with the random number of the engine, so a monster drops several, one or none, and a replay drops the same.
- The items lie on the ground for `zonelayer.item.expiry_milliseconds` ([item](entity/item.md)), each on its own place: the free places of up to three square rings around where the monster died, in order, `zonelayer.loot.spread_units` apart (a place a wall or a static entity blocks is skipped); the point itself is left to the corpse, and an item that finds no free place lies there.
- A species with no `loot` in `characterDefinitionsBySpecies` drops nothing; a person never does.

## Not built

- The reaction of a character that is hit (it goes after whom hits it).
- Skills other than the normal attack (`zoneLayerCharacterCanNormalAttack` is the one place that reads them).
- A way that goes round farther than the window of `FindPath`.
