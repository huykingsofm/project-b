# Monsters

A monster is a character that no person plays: it has a species (`state.Species`), and a spawner of the zonelayer makes it. What it does by itself is its auto mode. Code: `sim/state` (`Species`, `AutoMode`, `CharacterTemplate`, `SpawnerSpec`), `sim/state/zonelayer` (`Spawner`, the corpse), `sim/action` (the actions below), `sim/tilemap` (`FindPath`, `RandomNearbyPlace`), `worldfile` (the spawners of a map).

## Rules

| What | Rule |
|---|---|
| Species | `Character.Species()`: 0 is a person, 1 a rabbit. Only the monsters are targets of "monsters", and have a corpse |
| The rabbit | its values are the configuration `monster.rabbit.*` (health, speed in units a second, radius, how long its corpse lies in ms, and the ranges, the reaction in ticks and the targets of its auto mode); the world file is refused when the speed is not a whole number of units in the tick of a zone that has a spawner of rabbits |
| Spawner | a place of a map (`spawners` of the map file: species, center, radius, how many at most, how often in ms). The world makes it from the configuration when it has a zonelayer made (`WorldZoneLayerAddAction`), registers a group for its monsters (`State.RegisterGroup`: one above the largest it keeps, sharing its sight) and sends it to the zonelayer (`ZoneLayerSpawnerAddAction`) |
| Spawning | `ZoneLayerSpawnerSpawnAction` every `EveryTicks` ticks: when it has fewer monsters than it may, counting the ones on their way, it chooses a place of its area where the body fits and asks the world (`WorldCharacterCreateAction`), which gives the ID of the character and sends it to the zonelayer at the place (`ZoneLayerCharacterEnterAction`). The first time it asks for all that it lacks. A request that is not answered in 200 ticks is let go of |
| Auto mode | `state.AutoMode`: the ranges (patrol, activity, engage, chase, in units), the targets (the characters of other groups, the monsters, the people: a group of 0 is the group of no one) and the reaction in ticks. Its home is where the character enters. `ZoneLayerCharacterAutoAction` runs every reaction (see below); a monster is made with it on |
| Auto action | keeps its focus while it is a living target within the chase range of the character and the activity range of its home; with no focus and out of its patrol range goes back (to the middle of it) before looking for a target; with none and in range takes the nearest target within the engage range and the activity range of its home; hits the focus with the normal attack when it is within reach and off its cooldown, else goes toward it (the point half the reach from its body) by `TileMap.FindPath`, letting it go when there is no way; with nothing to do and in range, half of the reactions walks to a place that `RandomNearbyPlace` finds, not farther than the character goes in one reaction |
| Death | a monster that dies is taken out of the zonelayer (`CharacterLeft`) and its corpse, an entity of the kind of its species (`RabbitCorpseKindID`), lies for `CorpseTicks`, told as `CorpseAppeared` and `CorpseDisappeared`; the spawner counts the one that is gone and makes another when its turn comes. A person that dies stays where it is |

## Not built

- The reaction of a character that is hit (it goes after whom hits it), skills other than the normal attack (`zoneLayerCharacterCanNormalAttack` is the one place that reads them), a way that goes round farther than the window of `FindPath`, auto mode for people (it is the same action and the same data; a command that turns it on is not made), and the loot.
