# Entities

What stands in a zone or a zonelayer. The interface `Entity` and the list of kinds are common and are in [`state`](../../server/game/sim/state/entity.go); each state holds the entities of the kinds it chooses, and they are in a package `entity` below the state, like its `event` package: [`zonelayer/entity`](../../server/game/sim/state/zonelayer/entity) (`CharacterEntity`, `ItemEntity`) and [`zone/entity`](../../server/game/sim/state/zone/entity) (`ExitEntity`). A state may hold a kind that another state holds too, and manage it in its own way. The actions that change them are in [docs/action](../action/index.md).

## Kinds

| Kind | `KindID` | Document | Held by |
|---|---|---|---|
| Character body | 1 | [character.md](character.md) | zonelayer |
| Item on the ground | 2 | [item.md](item.md) | zonelayer |
| Exit | 3 | [exit.md](exit.md) | zone (stands in every zonelayer of it) |
| Static entity | 4 | [static.md](static.md) | zonelayer |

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
| `BoundingBox()` | smallest `Rect` that holds it; a grid files it by this |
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
- **Add a kind**: a type that implements `state.Entity` in the package `entity` of the state that holds it, with a constructor (its fields are private), a `KindID` at the end of the list, a decoder in the table of that package, a document here.

## Visibility

- `state.Visible` is implemented by an entity that is seen by more than the ones in sight (`Visibility()`); one that does not is `VisibleInSight`. A static entity gives the one of its spec, which its type in the entities file sets (`visibility`: `all` or `sight`, `all` when left out).
- The events of an entity say it in their audience (`state.AudienceSeenBy`): everyone for `VisibleToAll`, whoever can see the area for the rest. The zonelayer has a column of visibilities, so the entities that everyone sees are found without walking the others. See [sight](../sight.md).

## Finding entities in an area

The zonelayer files every entity (a body, an item, a static entity) under the cells of a grid of 256 units (`zonelayer.GridCellUnits`: 16 cells of the map) that its `BoundingBox()` touches ([spatialgrid](../shared.md#spatialgrid)). It follows `AddCharacterEntity`, `AddItemEntity`, `AddStaticEntity`, `MoveEntityAlong`, `MoveStaticEntity` and the removals; it is made from the entities, so it is not written and not hashed, and `DecodeState` makes it again.

| Method | Result |
|---|---|
| `EntityIDsInArea(area, kinds...)` | an `iter.Seq` of the IDs of the entities whose box shares a position with the area (a `state.Rect`, both corners included), of the kinds given or of every kind |
| `CharacterEntityIDsNear(center, radius)` | the IDs of the bodies of the characters whose nearest unit is at most `radius` units from `center`, as the range of an attack is measured; a negative radius reaches nothing |

- Both are in `ReadOnlyZoneLayerState`. They give the IDs in the order of the grid: the same for the same entities, not the order of `EntityIDs`. The size of a cell is a constant, since a state reads no configuration; changing it changes that order, so an action never depends on it (it chooses by distance, then by ID).
- The state must not change while the IDs are read: an action that moves or removes what it finds reads them all first.
- A box of more than 4,096 grid cells (a mistake) is logged and left out of the grid.
- Cost: [grid](../benchmark/grid.md): 0.4 µs for an area of 600 by 600 units among 300 entities, where looking at every entity takes 4 µs.

