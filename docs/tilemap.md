# TileMap

`sim/tilemap`. The map of a zone: never changes once made; every copy of the zone state shares it. Positions and radii are in units (a unit is a pixel of the art). The map is laid out and walked on in **cells** of 16 units (`CellSize`, set by `world.cell_unit`): the grain of the walls, so a body is stopped within a cell of what it cannot stand on, and a step of a body is always shorter than a cell. There is no other grid in the server: a map, a spawn and an exit are told in cells or units.

## Storage

- One bit for each cell, row by row, in a [`bitset.Array`](shared.md#bitset); `cols * rows` bits (20 KB for a map of 400 by 400 cells).
- A row of 4 or more cells of a body is read with `AnyInRange`; a column, or a row of fewer cells, bit by bit.

## Construction

`New(cols, rows, spawn, walls) (*TileMap, error)`: the size in cells, the spawn in units and the walls as cells (`tilemap.Cell`); the world file tells them as rows of cells ([world file](world_file.md)).

| Rule | |
|---|---|
| size | at least one cell each way, at most 2^22 cells on a side and 2^28 cells in all |
| walls | inside the map |
| spawn | inside the map, and not a wall |

## Methods

| Method | Result |
|---|---|
| `WidthCells()`, `HeightCells()` | the size of the map, in cells |
| `WallBits()` | the walls as one bit for each cell, row by row, the first cell in the lowest bit of the first byte; a copy |
| `SpawnPosition()` | where characters appear, which is never a wall |
| `WithOccupancy(occupancy)` | a map that is the same and also has the cells that the [occupancy](#occupancy) says are taken as walls; it shares the walls, and the map it is made from does not change |
| `Free(point)` | the point is in the map and not on a wall |
| `FreeForBody(position, radius)` | every cell the body (a square reaching `radius` from `position` on every side) touches is in the map and not a wall; a radius of 0 is a point; a negative radius fits nowhere |
| `CanGo(from, to, radius)` | the body fits at `from` and can go to `to`, a step away (less than a cell on each axis); see [Going](#going) |
| `Go(from, to, radius)` | where the body is after it goes toward `to`, and whether it moved; slides along a corner; see [Going](#going) |
| `tilemap.PointAlong(from, toward, distance)` | the position at that distance along the line to a point; see [Going](#going) |
| `StepWalk(walk, at, speed, radius)` | one tick of a [walk](#walk) |
| `Holds(area)` | the area, in units, is not empty and is in the map |

`tilemap.AreaOf(min, max Cell)` is the area in units of the cells from `min` to `max`, both included.

## Going

| Call | What it does |
|---|---|
| `PointAlong(from, toward, distance)` | the nearest whole position at `distance` units from `from` along the line to `toward`; the point itself when the distance reaches it. A move takes each position from the start of its line, not from the position before: a step from step would be bent by the rounding (a step of 3 units at 22 degrees is always (3, 1)) and leave the line the client planned |
| `CanGo(from, to, radius)` | the body fits at `from`, and the new cells that its front enters at `to` are free; `to` is a step away: less than a cell on each axis |
| `Go(from, to, radius)` | the step is first clamped to a cell less one unit on each axis; the body goes to `to` when it can, else to the part of the step along x alone, then along y alone (so a body that grazes a corner slides along it), else it stays |
| Corner | crossing a corner needs both cells beside the corner free |
| Cost | [benchmarks](benchmark/move.md) |

All of it is integers only, so the client that runs the same rules gets the same positions.

## Walk

`tilemap.Walk` is a body going through a list of points; a value, with `Clone`, `Encode` and `DecodeWalk`. The tick is `TileMap.StepWalk(walk, at, speed, radius)`, which returns the walk after the tick, the positions the body went through, and the facing of the last stretch.

| Rule | What it does |
|---|---|
| Speed of a tick | `speed`, at most a cell less one unit |
| A stretch | begins where the body is (`began`, `traveled` 0); it goes to `PointAlong(began, point, traveled + what is left of the speed)` with `Go` |
| At a point | the speed that is left goes on along the next stretch in the same tick, so a tick covers the same distance whatever the points are; the positions of the tick are the points it reached and the one it ended at |
| A step that slides or is held up | the stretch goes on with `traveled` at where the body should be, and the tick ends |
| Blocked | no position in the tick, and the walk is done |
| Done | no point is left |

The client replays the walks of the server: `server/game/worldfile/testdata/walk_vectors.json` holds 2,000 random walks on the village (the first ticks one by one and a hash of all of them), made by `go test ./server/game/worldfile -run WalkVectors -update`, and `client/test/walkVectors.test.ts` checks that `world/walk.ts` gives the same.

## Written and copied

| Call | What it does |
|---|---|
| `m.Encode(w)` | writes the size in cells, the spawn and the walls (as the words of the bit array); the zone writes its map with its state, in its checkpoint and in the record that begins its log |
| `tilemap.Decode(r, version)` | reads what `Encode` wrote; a size that its words do not fit is an error |
| `m.Clone()` | a copy that shares nothing with the map: the map never changes and the engines share one, but a command or an action that holds one is copied like anything that holds a reference (R13) |


## Occupancy

`tilemap.Occupancy` counts, for each cell of a map, the things that stand on it and block it besides the walls: the [static entities](entity/static.md) of a zonelayer. The zonelayer holds it and changes it as they come, go and move (`Add(cells, by)` with a negative `by` takes one away); a body walks on the map with it (`TileMap.WithOccupancy`), so every rule above (`Free`, `FreeForBody`, `CanGo`, `Go`, `StepWalk`) sees a cell that a thing stands on as a wall. The map of a zone is shared by its zonelayers and each has its own occupancy, so what one does is not seen in another. A cell that is not on the map is never blocked by it, and no occupancy blocks nothing.
