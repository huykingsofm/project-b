# Entities

What stands in a zone or a zonelayer. The interface `Entity` and the list of kinds are common and are in [`state`](../../server/game/sim/state/entity.go); every entity is in one package, [`state/entity`](../../server/game/sim/state/entity), with one table of decoders by kind; each state holds the kinds it chooses (`heldKinds` in its `codec.go`: a zonelayer the characters, items, statics, corpses and skill entities, a zone the exits and the spawners), and its decode refuses another kind with `ErrKindNotHeld`. A state may hold a kind that another state holds too, and manage it in its own way. The actions that change them are in [docs/action](../action/index.md).

## Kinds

| Kind | `KindID` | Document | Held by |
|---|---|---|---|
| Character body | 1 | [character.md](character.md) | zonelayer |
| Item on the ground | 2 | [item.md](item.md) | zonelayer |
| Exit | 3 | [exit.md](exit.md) | zone (stands in every zonelayer of it) |
| Static entity | 4 | [static.md](static.md) | zonelayer |
| Rabbit corpse | 5 | [corpse.md](corpse.md) | zonelayer |
| Spawner | 6 | [spawner.md](spawner.md) | zone (the zonelayer keeps a copy with its counts) |
| Skill entity | 7 | [skill_entity.md](skill_entity.md) | zonelayer |

- A `KindID` is added at the end of the list in `state/entity.go`; a number is never changed or reused. 0 is no kind. The list is of the whole game, so a kind means one thing whichever state holds it.
- Each package `entity` has the codec of its own kinds (`entity.Encode`, `entity.Decode`), with a table of decoders by `KindID` and a test that fails when a kind it holds has none.
- A state keeps its entities in a `table.Table` by `EntityID`; the zonelayer has a column of the `KindID`, so `EntityIDsOfKind` finds the entities of a kind without walking all of them.

## `Entity` interface

| Method | Returns |
|---|---|
| `ID()` | `state.EntityID`, a number that the state that holds the entity counted, unique among the entities of that state ([IDs](../ids.md)) |
| `KindID()` | the kind |
| `Position()` | where it stands, in units |
| `Radius()` | how far it reaches from its position, in units; 0 is a point |
| `BoundingBox()` | smallest `Rect` that holds it; its footprint, unless it says another (`state.Footprinted`: a skill entity), which a grid files it by |
| `MovedTo(pos)` | the entity at another position; the receiver does not change |
| `Hash(h)` | adds the entity to the state hash |

## `DamageableEntity` interface

In `state`, as `Entity` is. An `Entity` with health. The state damages and heals through it and never asks the kind.

| Method | Returns |
|---|---|
| `Health()` | current health |
| `MaxHealth()` | most health |
| `OnDamage(amount)` | the entity with health lowered, never below 0 |
| `OnHeal(amount)` | the entity with health raised, never above `MaxHealth` |

Implemented by: character body, item, exit, static entity.

## Rules for every entity

- **Value type** (R13): a change builds a new value and replaces the old one in its container.
- **Units**: positions, radii and distances are in units; an entity may stand anywhere on the map. Only the walls and the cells that a static entity blocks are cut into cells (16 units each).
- **Hash**: the ID, the kind and the bounding box, then the fields of the kind.
- **Add a kind**: a type that implements `state.Entity` in the package `entity`, with a constructor (its fields are private), a `KindID` at the end of the list, a decoder in the table of that package, the kind added to `heldKinds` of each state that holds it, a document here.

## Visibility

- `state.Visible` is implemented by an entity that is seen by more than the ones in sight (`Visibility()`); one that does not is `VisibleInSight`. A static entity gives the one of its spec, which its type in the entities file sets (`visibility`: `all` or `sight`, `all` when left out). The body of a character and a corpse give the one that the template of the character says (`monster.rabbit.stats.visibility`), `sight` by default for a person.
- The events of an entity say it in their audience (`state.AudienceSeenBy`): everyone for `VisibleToAll`, whoever sees a part of its footprint for the rest. The zonelayer has a column of visibilities, so the entities that everyone sees are found without walking the others. See [sight](../sight.md).

## The grid of the entities

The zonelayer keeps the footprint of each entity (`state.FootprintOf`: its bounding box, or the boxes that a skill entity says) in every cell, of a grid of 256 units (`zonelayer.GridCellUnits`), that a box of it touches (`spatialgrid.Boxes`, [spatialgrid](../shared.md#spatialgrid)). It follows `AddCharacterEntity`, `AddItemEntity`, `AddStaticEntity`, `AddSkillEntity`, `MoveEntityAlong`, `MoveStaticEntity`, `ChangeSkillEntity` and the removals; it is made from the entities, so it is not written and not hashed, and `DecodeState` makes it again. It is how [sight](../sight.md) finds the entities of which a circle reaches a part. The state must not change while the cells of a query are read.
