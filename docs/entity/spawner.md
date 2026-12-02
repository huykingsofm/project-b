# Spawner

`entity.SpawnerEntity`. Implements `state.Entity`. Held in the state of a zone, put there while the game runs (`zone.State.AddSpawner`, from [`ZoneSpawnerAddAction`](../action/zone.md#zonespawneraddaction)); the zone sends it to each of its zonelayers, and each keeps it in `zonelayer.Spawner` with the counts of its own (how many monsters are alive and how many are on their way).

## Data and methods

The fields are private; the spawner is a value, made with `NewSpawnerEntity(id, spec, template, group)`.

| Method | Returns | Meaning |
|---|---|---|
| `ID()` | `EntityID` | the number the zone counted; the zonelayer uses the same |
| `KindID()` | `KindID` | `SpawnerKindID` |
| `Spec()` | `SpawnerSpec` | species, center, radius, `MaxAlive`, `RefillEveryTicks` |
| `Template()` | `CharacterTemplate` | what a monster that it makes is |
| `Group()` | `Group` | the group of its monsters |
| `Position()` | `Vec` | the center |
| `BoundingBox()` | `Rect` | the circle of the spawner |
| `MovedTo(pos)` | `Entity` | the same spawner with its center at `pos` |

- Hash: the bytes it is written as.
- Written as the number the zone counted, the spec, the template and the group. The skills of the template are written by kind, and read with the `SkillDecoder` that the decode is given.
- The template keeps the slice of its skills as it is made; nothing changes it in place.

## Source

The world file lists the spawners (`zone`, `species`, `center`, `radius`: [world file](../world_file.md)); `worldfile.Make` sends a `WorldZoneSpawnerAddCommand` for each. How many monsters, how often and what a monster is are in the configuration.
