# Corpse on the ground

`entity.CorpseEntity`. Implements `state.Entity`. Held in the state of a zonelayer. What a monster leaves where it died; its kind says whose it is (`RabbitCorpseKindID`, `DeerCorpseKindID`), and it is removed when its time is up.

## Data and methods

The fields are private; the corpse is a value, made with `NewCorpseEntity(id, pos, kind, expiry)` and `SeenBy(visibility)` (the corpse of a monster is seen as the monster was).

| Method | Returns | Meaning |
|---|---|---|
| `ID()` | `EntityID` | the number the zonelayer counted |
| `KindID()` | `KindID` | the kind it was made with |
| `Position()` | `Vec` | position, in units |
| `Radius()` | `int32` | 0 |
| `BoundingBox()` | `Rect` | the point |
| `Expiry()` | `uint64` | the tick at which it is removed |
| `Visibility()` | `state.Visibility` | who is told of it |
| `MovedTo(pos)` | `Entity` | the same corpse at another position |

- Hash: common part, then the expiry and the visibility.
- Written as the number the zonelayer counted, the position, the expiry and the visibility; the kind is the one of the codec that reads it.

## State methods (zonelayer)

| Method | Effect | Events |
|---|---|---|
| `AddCorpseEntity(kind, at, expiry, visibility)` | lays a corpse with a new entity ID; returns the ID | `CorpseAppeared` |
| `RemoveCorpseEntity(id)` | takes it off the ground; false when the entity is not a corpse | `CorpseDisappeared` |
| `ReplaceMonsterWithCorpse(bodyID, tick)` | takes a monster out of the zonelayer and lays the corpse of its species where it died, when the species leaves one and the template says for how long | `CharacterLeft`, `CorpseAppeared` |
