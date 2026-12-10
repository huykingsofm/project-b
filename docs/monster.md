# Monsters

A monster is a character that no person plays: it has a species, a spawner makes it, and what it does by itself is its auto mode. Each action has its own entry in [docs/action](action/index.md): [`WorldCharacterCreateAction`](action/world.md#worldcharactercreateaction), [`ZoneLayerCharacterAutoModeRunAction`](action/zonelayer.md#zonelayercharacterautomoderunaction), [`ZoneLayerSpawnerAddAction`](action/zonelayer.md#zonelayerspawneraddaction), [`ZoneLayerSpawnerSpawnAction`](action/zonelayer.md#zonelayerspawnerspawnaction), [`ZoneLayerCorpseEntityRemoveAction`](action/zonelayer.md#zonelayercorpseentityremoveaction).

## Code

| Where | What |
|---|---|
| `sim/state` | `Species`, `FormID`, `HitReactionKind`, `AutoMode`, `AutoTargetKinds`, `CharacterTemplate`, `SpawnerPlace`, `SpawnerSpec` |
| `sim/state/zonelayer` | `Spawner`, the corpse ([corpse](entity/corpse.md)), the species, spawner and auto mode of a [character](entity/character.md) |
| `sim/action` | `character_config.go`: the table of definitions by species and form (`characterDefinitionsBySpecies`); `monster_form_config.go`: the variables of a form; `form_transition.go` and `hit_reaction_table.go`: the tables of the triggers and of the reactions |
| `sim/tilemap` | `FindPath`, `RandomNearbyPlace` ([tilemap](tilemap.md)) |
| `worldfile` | the spawners of the world file ([world file](world_file.md)) |

## Species

- `Character.Species()`: 0 is a person, 1 a rabbit, 2 a pig, 3 a deer.
- A monster has no name (`Name()` is empty): a client names it by its form, the word `form.<name>.name` in the language of the player, from the forms that the view of the world tells (`worldfile.FormContentThings()`, the number of a form being `species << 8 | form`).
- Only a monster is a target of the target `monsters`, and only a monster has a corpse; a species with no entry in `corpseKindsBySpecies` (the pig) leaves none; the rabbit leaves `RabbitCorpseKindID` and the deer `DeerCorpseKindID`.
- A new species is an entry in `characterDefinitionsBySpecies` and in `corpseKindsBySpecies`; one that leaves a corpse also has a kind of corpse (`state.*CorpseKindID`, its decoder, its `EntityKind` in the protocol and the species that the client draws it as).

## The deer

- `monster.deer.*` has the variables of the rabbit (stats, skills, auto mode, loot, corpse, spawner) and `cultivation.deer.*`: it goes after people and monsters of other groups (`auto.target_kinds_bitmask` 5) and hits with the normal attack, leaves a corpse and its loot (the equipment, the books and the pill, no fur). Its picture is the atlas `character/monster/deer` (clips `idle`, `walk`, `run`, `attack`; no `hurt`). The world has one spawner of ten in the forest east of the village (zone 1, center (5500, 3700), radius 700).

## Forms

- A character may change its shape where it stands. `Character.FormID()` is the number of its form in its species, from 0 and never reused; a rabbit has the form 0 only, a pig the forms `piglet` (0) and `student` (1).
- A form is a whole template (stats, skills, auto mode, name, picture): `formDefinition` in `characterDefinitionsBySpecies[species].forms`, with its `transitions` (a trigger kind, the limit read from the configuration, the form it leads to).
- `Character.HitsTaken()` counts the hits taken since the form was taken, whatever damage they did ([`ZoneLayerCharacterHitTakenAction`](action/zonelayer.md#zonelayercharacterhittakenaction)).
- `formTriggersByKind` and `hitReactionsByKind` are tables: a new kind is an entry, and a test fails for a kind with none.
- A spawner always makes the form 0; a character that changed form still counts as alive for its spawner.

## The pig

- The piglet and the student have a very high health and defense, no skill, `auto.target_kinds_bitmask` 0 and `auto.engage_range` 0: they go after nothing and use nothing, so no range of 0 for an attack is needed.
- `auto.hit_reaction` 1 (`flee`): a hit alarms the pig for `auto.alarm_milliseconds` (`AutoMode.AlarmUntilTick`, with `FleeFrom`, where the attacker was). While it is alarmed, or a person is within `auto.threat_range`, it runs (`auto.run_when` 2, `runRulesByKind`) away from that place: at each reaction it goes along the line away, as far as it goes in 3 reactions and within the activity range of its home; when that way is shorter than `auto.flee_min_distance` it goes the other way. A rabbit has `auto.run_when` 1: it runs while it has a target. A character with 0 (`never`) walks always. The gait is set by `SetCharacterGait`, and the run adds `run_speed_bonus_per_second` to the walk speed.
- Any character in auto mode (not the pig only) plans a walk only when none is on: the way back to the patrol range and a walk about are not planned again while one is on. A flight and a walk to a target that it goes after are planned at each reaction: a flight is three reactions long, so one that went to its end would leave the character standing until the next reaction (`TestAPigThatIsNearAPersonRunsAwayEveryTickWithNoStop`).
- The activity range and the patrol range of a pig are the whole map (32000 units, from where it is made). At a reaction with nothing else to do it walks about with the chance of `auto.patrol_move_percent` (10), to a place no farther than `auto.patrol_max_distance` (300 units) from where it is, and stays where it is the rest of the time.
- A pig that dies leaves no corpse and no loot, and the spawner makes another.

## Configuration

| Variable | Meaning |
|---|---|
| `monster.rabbit.stats.*` | the stats of a rabbit: health, attacks, defenses, speed, sight, radius, visibility and the rest ([skill](skill.md)) |
| `monster.rabbit.skills` | the skills that it owns when it is made; their numbers are those of every owner (`skills.<name>.*`, [skill](skill.md#numbers)) |
| `monster.rabbit.stats.walk_speed_per_second` | units a second; how far that is in a tick is rounded (`state.RoundedPerTick`) |
| `monster.rabbit.stats.visibility` | who is told of a rabbit and of its corpse: `"sight"` for the ones whose sight reaches it, `"all"` for everyone who watches the zonelayer, wherever they are and whatever their group ([sight](sight.md)) |
| `monster.rabbit.corpse_ms` | how long the corpse lies, in milliseconds |
| `monster.rabbit.stats.sight_units` | how far a rabbit sees, in units: it goes after nothing beyond it ([sight](sight.md)) |
| `monster.rabbit.auto.patrol_range`, `.patrol_move_percent`, `.patrol_max_distance`, `.activity_range`, `.engage_range`, `.chase_range` | the ranges of its auto mode, in units, and the chance in percent that it walks about at a reaction and how far it goes at most |
| `monster.rabbit.auto.reaction_ticks` | ticks between two reactions |
| `monster.rabbit.auto.target_kinds_bitmask` | whom it goes after, as a sum of bits: 1 the people of another group or of none, 2 the monsters, 4 the people of its own group |
| `monster.<species>.<form>.auto.hit_reaction`, `.alarm_milliseconds`, `.run_when`, `.threat_range`, `.flee_min_distance` | for every form (`monster.pig.piglet.*`, `monster.pig.student.*`, and the form 0 of the rabbit at `monster.rabbit.*`): what a hit makes it do (0 none, 1 flee), how long the alarm lasts, when it runs (0 never, 1 while it has a target, 2 while alarmed or a person is near), how near a person is a threat, and the shortest way that it runs away along, in units |
| `monster.pig.piglet.transform.hits_taken` | how many hits make a piglet a student |
| `monster.rabbit.spawner.max_alive` | how many rabbits a spawner keeps alive at most |
| `monster.rabbit.spawner.refill_every_milliseconds` | how often a spawner that has fewer makes one; a whole number of ticks of the zone |
| `monster.rabbit.loot`, `monster.rabbit.loot.<item>.chance_basis_points`, `.count` | the names of the items that a rabbit may drop, and for each the chance out of 10,000 and how many ([loot](#loot)) |

## Auto mode

- `state.AutoMode`: the ranges, the targets, the reaction in ticks, the round, and the reaction to a hit with the flight (`HitReaction`, `AlarmTicks`, `RunWhen`, `ThreatRange`, `FleeMinDistance`, `FleeFrom`, `AlarmUntilTick`).
- A target must be within the sight of the character as well as its engage range, and is let go when it is out of it.
- Group 0 is the group of no one: a character in no group is a target of another that is in none.
- Home is where the character enters; the patrol range and the activity range are round it, the chase range is round where the character is.

## Auto mode of a person

- The same action and data as a monster's, turned on and off by [`ZoneLayerCharacterAutoModeSetAction`](action/zonelayer.md#zonelayercharacterautomodesetaction), from the client message `SetAuto {on, target_kinds, pickup_groups, skip_owned_skill_books, items_first}`. A number with a bit that is no kind is refused as a bad message.
- `target_kinds` (`state.AutoTargetKinds`) is the sum of the kinds that it goes after: `TargetOtherGroupPlayers` (1, a person of another group or of none), `TargetMonsters` (2) and `TargetOwnGroupPlayers` (4). A character is a target when the kind that it is to the one that looks is chosen.
- `pickup_groups` (`state.AutoPickupGroups`) is the sum of the groups of item that it picks up: `PickupEquipment` (1), `PickupSkillBooks` (2, the active and the passive skills), `PickupUsable` (4) and `PickupMaterial` (8). `skip_owned_skill_books` leaves a skill book when the inventory holds one or the skill is learned; equipment and the rest are taken whatever the character has. `items_first` goes to an item before a target; else an item is gone after only when it has no target. An item that the inventory has no room for is left. It walks to within half the pickup radius of the item and picks it up with [`ZoneLayerCharacterItemPickupAction`](action/zonelayer.md#zonelayercharacteritempickupaction), as an action of its plan, so the pick-up does not turn the mode off. It sees only what is within its sight and the activity range of its home. A monster has no pick-up (its `PickupGroups` is 0).
- It has no patrol range, so it stays where it was turned on (its home) and goes back there when it has no target.
- Its ranges and its reaction are `player.auto.activity_range`, `.engage_range`, `.chase_range` (units) and `.reaction_ticks`.
- It uses each skill that it owns that is ready and in reach.
- Any command that steers the character turns the mode off.

## Death

- A monster that dies stands with no health for the rest of the tick; in the next tick ([`ZoneLayerCharacterCorpseLayAction`](action/zonelayer.md#zonelayercharactercorpselayaction)) it is taken out of the zonelayer (`CharacterLeft`) and its corpse lies where it died for `CorpseTicks` (`CorpseAppeared`, `CorpseDisappeared`).
- The spawner counts the one that is gone and makes another when its turn comes.
- A person that dies stays where it is.
- A species with no corpse kind (the pig) is taken out with no corpse.

## Loot

- A monster that dies drops its loot around where it died: [`ZoneLayerCharacterLootDropAction`](action/zonelayer.md#zonelayercharacterlootdropaction), appended to the plan of the tick after it died, when its corpse is laid; each item flies from where it died to its place, on the client.
- Each item of `<species>.loot` is thrown on its own with the random number of the engine, so a monster drops several, one or none, and a replay drops the same.
- The items lie on the ground for `zonelayer.item.expiry_milliseconds` ([item](entity/item.md)), each on its own place: the free places of up to three square rings around where the monster died, in order, `zonelayer.loot.spread_units` apart (a place a wall or a static entity blocks is skipped); the point itself is left to the corpse, and an item that finds no free place lies there.
- A species with no `loot` in `characterDefinitionsBySpecies` drops nothing; a person never does.

## Not built

- The reaction of a character that is hit that goes after whom hits it (`flee` is built).
- Skills other than the normal attack (`zoneLayerCharacterCanNormalAttack` is the one place that reads them).
- A way that goes round farther than the window of `FindPath`.
