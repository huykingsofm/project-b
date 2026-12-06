# Skill entity

`entity.SkillEntity`. Implements `state.Entity`. Held in the state of a zonelayer. A thing that a skill puts in the world and that lasts: the dragons of dragon flight ([skill](../skill.md)). It is a value (R13): what it has hit is kept by the action of its skill, not in the entity.

- It knows its skill, its caster, where it is, how far from its middle it reaches, the tick it was put in the world, and its **detail** (`state.SkillEntityDetail`), which its skill defines in `action` (`DragonFlightEntityDetail`). The state knows nothing of a detail but its interface (R1).
- What it does at each tick is an action of its skill that sets itself again ([zonelayer actions](../action/zonelayer.md)); what it hits is worked out by its skill on its true shape.
- It is seen by its **footprint**, which its detail gives (`Footprint(at) []Rect`): whoever sees a part of one rectangle is told all of it ([sight](../sight.md)). A footprint is for sight alone, and may cover a little more than the thing.

## Data and methods

The fields are private; it is made with `NewSkillEntity(id, skillID, casterID, startTick, at, radius, detail)`.

| Method | Returns | Meaning |
|---|---|---|
| `ID()` | `EntityID` | the number the zonelayer counted |
| `KindID()` | `KindID` | `SkillEntityKindID` |
| `Position()` | `Vec` | where it is |
| `Radius()` | `int32` | how far from its middle it reaches |
| `BoundingBox()` | `Rect` | the square of side `2*Radius` around `Position` |
| `Footprint()` | `[]Rect` | what covers it, from its detail at its position |
| `SkillID()`, `CasterID()` | | the skill that made it, the character that cast it |
| `StartTick()` | `uint64` | the tick it was put in the world: a viewer is told how many milliseconds ago that was, and works out what changes by time alone |
| `Detail()` | `SkillEntityDetail` | what it holds of its skill |
| `MovedTo(pos)` | `Entity` | the same thing at another position |
| `Changed(at, radius, detail)` | `SkillEntity` | the thing as an action of its skill made it |

- Hash: common part, then the skill, the caster, the start tick, the position and the detail.
- Written as the number the zonelayer counted, the position, the radius, the skill, the caster, the start tick and the detail; the detail is read back by the decoder that the one who decodes the state gives (`SkillEntityDetailDecoder`, by the skill).

## The details of the skills

| Skill | Detail | Footprint | What its client is told |
|---|---|---|---|
| dragon flight | the line (origin, point), the start and the range, the radius, the speed and the units a tick, how far it has flown | a square of `radius_units` at its middle and for each 64 units back to `body_units` behind it | the line, the start, the range, the distance from the origin, the speed a second, the radius |

## The line

`state.PointAlong(from, toward, distance)` is the point `distance` units from `from` toward the point: each coordinate of `from + (toward - from) * distance / length`, rounded to the nearest unit with a half up, where `length` is the square root of the sum of the squares of the two differences. It is worked out with one square root and `+ - * /` (each product converted before the sum, so no machine fuses them), which every machine and the client do the same way ([R9](../../plan/rule/r09-state-and-events.md)). A line from a point to itself has no direction: the cast does nothing.

- The speed is given in units a second; the zonelayer works out the units of its tick (`state.RoundedPerTick`) when the dragons are thrown, and the client is told the speed a second (in time, not in ticks).
- `server/game/sim/action/testdata/dragon_flight_vectors.json` holds random flights (line, start, range, speed, length of a tick, and where the dragons are when they are thrown and after each tick), written by `dragon_flight_vectors_test.go` (`go test ./server/game/sim/action -run FlightVectors -update`): the client checks that it works out the same positions.

## State methods (zonelayer)

| Method | Effect | Events |
|---|---|---|
| `AddSkillEntity(skillID, casterID, at, radius, detail)` | puts a thing of the skill in the world with a new entity ID at the tick of the zonelayer; returns the ID | `SkillEntityAppeared` (the entity, its footprint), to whoever sees a part of it |
| `SkillEntityByID(id)` | the thing, false when the entity is none | |
| `ChangeSkillEntity(id, at, radius, detail)` | makes the thing what an action of its skill made of it: a new position is told as a move; whoever newly sees a part of it is told all of it, and whoever no longer sees any is told that it left | `EntityMoved`, `EntityEnteredSight`, `EntityLeftSight` |
| `RemoveSkillEntity(id)` | takes it out; false when the entity is not a thing of a skill | `SkillEntityDisappeared`, to whoever saw a part of it |
| `CharacterIDsTouchedAlong(origin, toward, fromUnits, toUnits, radius)` | the characters, by ID, whose body has health and is within `radius` of a point of the line between the two distances from the origin, both included; the points are taken one unit apart | |
