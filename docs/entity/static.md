# Static entity

`server/game/sim/state/zonelayer/entity/static.go`. A thing that stands on the ground of a zonelayer and has a shape: a tree, a rock, a house, a gate. It does nothing by itself yet (no health, no skill), but it is an entity like any other: it has an ID of its zonelayer, the clients are told of it, and it blocks the walk.

| Field | Meaning |
|---|---|
| `ID()` | the number the zonelayer counted |
| `KindID()` | `StaticKindID` (4) |
| `Position()` | the origin: the top left corner of its rectangle, in units; not on the grid, and the cell it is in is the first of its collision |
| `BoundingBox()` | the rectangle: `Width` by `Height` cells from the origin, both ends included |
| `TypeID()` | the type, a number that the [entities file](../world_file.md) names; the clients know from it what it looks like |
| `Size()` | the width and height of the rectangle, in cells |
| `Collision()` | the cells that it blocks, counted from the cell of the origin (`state.CellOffset{DX, DY}`): any shape inside the rectangle |
| `Spec()` | all of the above and the scale (in thousandths) that its picture is drawn at; a `state.StaticSpec` |

- Hash: the ID, the bounding box, then the type, the size, the scale and the collision.
- The collision is shared by the copies of the entity and never changed in place: a change is a new slice (R13).
- It has no radius: an event that tells of it grows the area of its audience by how far it reaches from its origin (`state.ReachOf`).

## Where they come from

The world file gives the types and the maps give the placements. The zone keeps the static entities that its map starts with (`zone.State.Statics`, a list of `state.StaticSpec` made when the world is made) and each of its zonelayers puts them on its own map when it is made ([`ZoneLayerPopulateAction`](../action/zonelayer.md#zonelayerpopulateaction)), so each zonelayer has its own copies: what happens to one is not seen in another.

## What they block

A zonelayer keeps an `tilemap.Occupancy`: for each cell of the map, how many static entities block it. The characters walk on the map of the zone with it ([tilemap](../tilemap.md#occupancy)): the enter, the move and the exit see a blocked cell as a wall. The state changes it with the entities:

| Call | What it does |
|---|---|
| `PrepareOccupancy(cols, rows)` | tells the zonelayer the size of the map; done once, before the first static entity |
| `AddStaticEntity(spec)` | puts one on the map and blocks its cells; `StaticEntityAppeared` |
| `MoveStaticEntity(id, origin)` | the cells follow the entity; `EntityMoved` |
| `ChangeStaticCollision(id, collision)` | another set of cells (a gate that opens, a tree that is cut); `StaticEntityChanged` |
| `RemoveStaticEntity(id)` | takes it off; `StaticEntityRemoved` |
| `CellBlocked(cell)`, `Occupancy()` | what the actions read |

Nothing calls the move, the change or the remove yet: they are what a skill, a push or a break will use.

## Told to the clients

`Entity` with the kind `STATIC` and a `StaticDetail` (the type, the size in cells, the scale in thousandths, the collision as `dx, dy, ...`), at the origin, in the state of the zonelayer and in `EntityAppeared`; `StaticChanged` when the collision changes; `EntityMoved` and `EntityDisappeared` as for any entity. The client makes the cells that they block a part of the walls of its zone, so the way it plans and the move it predicts are the same as the server's.
