# TileMap

`sim/tilemap`. The map of a zone: never changes once made; every copy of the zone state shares it. Positions and radii are in units (a unit is a pixel of the art). The map is laid out and walked on in **cells** of 16 units (`CellSize`, set by `world.cell_unit`): the grain of the walls, so a body is stopped within a cell of what it cannot stand on, and a step of a body is always shorter than a cell. There is no other grid in the server: a map, a spawn and an exit are told in cells or units.

## Storage

- One bit for each cell, row by row, in a [`bitset.Array`](shared.md#bitset); `cols * rows` bits (20 KB for a map of 400 by 400 cells).
- A row of 4 or more cells of a body is read with `AnyInRange`; a column, or a row of fewer cells, bit by bit.

## Construction

`New(cols, rows, spawn, walls, terrain...) (*TileMap, error)`: the size in cells, the spawn in units, the walls as cells (`tilemap.Cell`) and the [terrain](#terrain); the world file tells them as rows of cells ([world file](world_file.md)).

| Rule | |
|---|---|
| size | at least one cell each way, at most 2^22 cells on a side and 2^28 cells in all |
| walls | inside the map |
| spawn | inside the map, and not a wall |
| terrain | each kind has a number from 1 to 63 (`state.MaxTerrainKind`), is given once, and its cells are inside the map (they may be walls) |

## Methods

| Method | Result |
|---|---|
| `WidthCells()`, `HeightCells()` | the size of the map, in cells |
| `WallBits()` | the walls as one bit for each cell, row by row, the first cell in the lowest bit of the first byte; a copy |
| `TerrainAt(point)` | the kinds of ground (`state.Terrains`, one bit for each kind) of the cell that the point is in: none for a point outside the map |
| `TerrainKinds()`, `TerrainBits(kind)` | the kinds that the map has cells of, in the order of their numbers; the cells of a kind as one bit for each cell like `WallBits`, a copy, nil for a kind that the map has none of |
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

## Terrain

The ground of a map has kinds besides the walls: today a road (`state.TerrainRoad`, 1). A kind is one bit array with a bit for each cell, so the kinds do not exclude one another: a cell is of every kind whose array has its bit, and a kind that is added later is a new array with the next number (R11). `TerrainAt` is one read of each array: about 4 ns ([benchmark](benchmark/move.md)).

What a kind does is not in the map: a [move](action/zonelayer.md#zonelayercharactermovetoaction) and the [auto mode](action/zonelayer.md#zonelayercharacterautomoderunaction) read the kinds of the cell that the character stands on at the start of a tick and add what the configuration says for each (`terrain.road.speed_delta_per_second`, units a second, may be below 0): the speed is that sum with the speed of the character, in units a tick (`SpeedPerTickWith`), at least 1 and less than a cell. The clients are told the cells of each kind (`ZoneView.terrain`) and the variable (`Welcome.config`), and work out the same step.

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
| Speed of a tick | `speed`, in units, at most a cell less one unit |
| A stretch | begins where the body is (`began`, `traveled` 0); it goes to `PointAlong(began, point, traveled + what is left of the speed)` with `Go` |
| At a point | the speed that is left goes on along the next stretch in the same tick, so a tick covers the same distance whatever the points are; the positions of the tick are the points it reached and the one it ended at |
| A step that slides | the stretch begins again from where the body is (no catching up beyond the speed), and the tick ends |
| Blocked | no position in the tick, and the walk is done |
| Done | no point is left |

The client replays the walks of the server: `server/game/worldfile/testdata/walk_vectors.json` holds 2,000 random walks on the village (the first ticks one by one and a hash of all of them), made by `go test ./server/game/worldfile -run WalkVectors -update`, and `client/test/walkVectors.test.ts` checks that `world/walk.ts` gives the same.

## Way

`TileMap.FindPath(from, target, radius, speed, options)` is the way that the server works out for a character that moves by itself: the points to go through, the last of which is where the move ends. It is the way that the client works out for the player's own character (`client/src/game/pathfinding.ts`), made to be the same, and the two are held to each other by the vectors in `server/game/worldfile/testdata/path_vectors.json` (`TestThePathVectors...` and `client/test/pathVectors.test.ts`).

| Step | What it does |
|---|---|
| `nearestFit` | the point itself when the body fits there, else the nearest place around it where it does (rings, up to 192 units) |
| Straight | the point is the way, with a point every 64 units, when the walk goes to its end along it |
| A* | on the places a cell apart where the body fits (`searchWindow.fits`), with 2 cells added for each 45 degrees that the way turns, and the shortest way taken too when the way that turns less is more than a fifth longer |
| Stretches | from each point the next is the farthest place that the body sees in a line (`Sees`) and that the walk (`StepWalk`) goes to its end with the points between; 12 places beyond the farthest are looked at |
| `mergeTurns` | two turns are made one where the two lines cross a little farther out, when the walk goes to its end and the way is not a fifth longer in all |
| Points | one every 64 units on the stretches, farther apart (doubled) when the way would have more than `MaxPoints` points |

What differs from the client: the search looks at a window round the two positions (24 cells beyond them) and not at the whole map, and finds no piece of the map to tell that a place cannot be reached, so a way that must go round farther than the window is not found, and a point that cannot be reached gets no way where the client goes to the nearest place that it can reach. `PathOptions.WholeMap` makes it look at the whole map, which is how the vectors are made. A decision is worked out with floating-point numbers, so it uses only the operations that are exact on every machine ([R9](../plan/rule/r09-state-and-events.md)).

## A place near a body

`TileMap.RandomNearbyPlace(from, radius, limit, random)` is the place that a body that walks about by itself goes to. It does not choose it: it spreads over the places a cell apart where the body fits, ring after ring (breadth first), within `limit` (not farther than `MaxDistance` from the body and not farther than `Range` from `Center`), and stops after a ring by chance, the more likely the nearer the ring is to the end that the limit allows, or at that end; the place is one of the last ring, taken by the generator it is given (the seeded one of the action, so a replay takes the same place).

## Written and copied

| Call | What it does |
|---|---|
| `m.Encode(w)` | writes the size in cells, the spawn, the walls (as the words of the bit array), and the number of kinds of ground and for each its number and its words; the zone writes its map with its state, in its checkpoint and in the record that begins its log |
| `tilemap.Decode(r, version)` | reads what `Encode` wrote; a size that its words do not fit is an error |
| `m.Clone()` | a copy that shares nothing with the map: the map never changes and the engines share one, so nothing that holds one copies it (R13) |


## Occupancy

`tilemap.Occupancy` counts, for each cell of a map, the things that stand on it and block it besides the walls: the [static entities](entity/static.md) of a zonelayer. The zonelayer holds it and changes it as they come, go and move (`Add(cells, by)` with a negative `by` takes one away); a body walks on the map with it (`TileMap.WithOccupancy`), so every rule above (`Free`, `FreeForBody`, `CanGo`, `Go`, `StepWalk`) sees a cell that a thing stands on as a wall. The map of a zone is shared by its zonelayers and each has its own occupancy, so what one does is not seen in another. A cell that is not on the map is never blocked by it, and no occupancy blocks nothing.
