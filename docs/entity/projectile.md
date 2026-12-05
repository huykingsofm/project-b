# Projectile

`entity.ProjectileEntity`. Implements `state.Entity`. Held in the state of a zonelayer. A thing that a skill throws (dragon flight, [skill](../skill.md#dragon-flight)): it flies on a line, a stretch a tick, until the end of its range, and is gone. It is a value: what it has hit is kept by the action that moves it ([`ZoneLayerProjectileEntityMoveAction`](../action/zonelayer.md#zonelayerprojectileentitymoveaction)), not in the entity (an entity is copied by assignment, so it holds no slice).

## Data and methods

The fields are private; it is made with `NewProjectileEntity(id, skillID, origin, toward, radius, startUnits, rangeUnits, speedPerSecond, unitsPerTick)`.

| Method | Returns | Meaning |
|---|---|---|
| `ID()` | `EntityID` | the number the zonelayer counted |
| `KindID()` | `KindID` | `ProjectileKindID` |
| `Position()` | `Vec` | where it is: the point of the line at `DistanceUnits()` |
| `Radius()` | `int32` | how far from its middle it hits a body |
| `BoundingBox()` | `Rect` | the square of side `2*Radius` around `Position` |
| `Origin()`, `Toward()` | `Vec` | the line it flies on: from where the caster stood toward the point it was cast at |
| `DistanceUnits()` | `int32` | how far from the origin it is: where it starts and how far it has flown |
| `Spent()` | `bool` | it has reached the end of its range |
| `Advanced()` | `ProjectileEntity` | the projectile a tick of flight later: `unitsPerTick` further, no further than the end of its range |
| `Flight()` | `state.ProjectileFlight` | what a viewer is told of how it flies: the origin, the point, the start, the range and the distance from the origin, the speed in units a second, and the skill that threw it (for the client to play its sounds) |
| `MovedTo(pos)` | `Entity` | the same projectile at another position (what moves any entity; a projectile is moved by `Advanced`) |

- Hash: common part, then the skill, the origin, the point, the start, the range, the speed, the units a tick and how far it has flown.
- Written as the number the zonelayer counted, the position, the radius, the skill, the origin, the point, the start, the range, the speed a second, the units a tick and how far it has flown.

## The line

`state.PointAlong(from, toward, distance)` is the point `distance` units from `from` toward the point: each coordinate of `from + (toward - from) * distance / length`, rounded to the nearest unit with a half up, where `length` is the square root of the sum of the squares of the two differences. It is worked out with one square root and `+ - * /` (each product converted before the sum, so no machine fuses them), which every machine and the client do the same way ([R9](../../plan/rule/r09-state-and-events.md)). A line from a point to itself has no direction: the cast does nothing.

- The speed is given in units a second; the zonelayer works out the units of its tick (`state.RoundedPerTick`) when it throws it, and the client is told the speed a second (in time, not in ticks).
- `server/game/sim/state/entity/testdata/flight_vectors.json` holds 300 random flights (line, start, range, speed, length of a tick, and where the projectile is when it is thrown and after each tick), written by `flight_vectors_test.go` (`go test ./server/game/sim/state/entity -run FlightVectors -update`): the client checks that it works out the same positions.

## State methods (zonelayer)

| Method | Effect | Events |
|---|---|---|
| `AddProjectileEntity(skillID, origin, toward, radius, startUnits, rangeUnits, speedPerSecond)` | throws a projectile of the skill with a new entity ID, at the point `startUnits` from the origin; returns the ID | `ProjectileAppeared` (the position, the radius, the flight) |
| `ProjectileEntityByID(id)` | the projectile, false when the entity is none | |
| `AdvanceProjectileEntity(id)` | flies it a tick further (`Advanced`) and returns it; one at the end of its range does not move | `EntityMoved` (a path of one position) |
| `RemoveProjectileEntity(id)` | takes it out; false when the entity is not a projectile | `ProjectileDisappeared` |
| `CharacterIDsTouchedAlong(origin, toward, fromUnits, toUnits, radius)` | the characters, by ID, whose body has health and is within `radius` of a point of the line between the two distances from the origin, both included; the points are taken one unit apart | |
