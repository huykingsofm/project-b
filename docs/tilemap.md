# TileMap

`sim/tilemap`. The map of a zone: never changes once made; every copy of the zone state shares it. Positions and radii are in units (a unit is a pixel of the art). The map is laid out in **tiles** of 64 units (`TileSize`) and walked on in **cells** of 16 units (`CellSize`, 4 by 4 to a tile): a wall is told at the grain of a cell, so a body is stopped within 16 units of it. Both sizes are `Fixed` and `Public` variables of the configuration (`world.tile_unit`, `world.cell_unit`) that must equal the constants.

## Storage

- One bit for each cell, row by row, in a [`bitset.Array`](shared.md#bitset); `width * 4 * height * 4` bits (20 KB for a map of 100 by 100 tiles).
- A row of 4 or more cells of a body is read with `AnyInRange`; a column, or a row of fewer cells, bit by bit.

## Construction

`New(width, height, spawn, walls) (*TileMap, error)`; sizes and coordinates in tiles, each wall tile being 4 by 4 cells. `NewWithCells(width, height, spawn, wallCells)` takes the walls as cells (`tilemap.Cell`). A map has no exit: the world puts exits in a zone while the game runs ([exit](entity/exit.md)). A tile is `TileSize` units (64), the same on the server and the client, and it must not be changed once the game is in production. Returns an error that wraps `ErrInvalid` and says what is wrong when the map is not well formed:

| Rule | |
|---|---|
| size | at least one tile each way, at most 2^20 tiles on a side and 4096 * 4096 tiles in all |
| walls | inside the map |
| spawn | inside the map, and its middle is not a wall |

## Methods

| Method | Result |
|---|---|
| `WidthTiles()`, `HeightTiles()` | the size of the map, in tiles |
| `WidthCells()`, `HeightCells()` | the size of the map, in cells |
| `WallBits()` | the walls as one bit for each cell, row by row, the first cell in the lowest bit of the first byte; a copy |
| `SpawnPosition()` | the middle of the spawn tile |
| `Free(point)` | the point is in the map and not on a wall |
| `FreeForBody(position, radius)` | every cell the body (a square reaching `radius` from `position` on every side) touches is in the map and not a wall; a radius of 0 is a point; a negative radius fits nowhere |
| `CanGo(from, to, radius)` | the body fits at `from` and can go to `to`, a step away (less than a cell on each axis); see [Going](#going) |
| `Go(from, to, radius)` | where the body is after it goes toward `to`, and whether it moved; slides along a corner; see [Going](#going) |
| `tilemap.PointAlong(from, toward, distance)` | the position at that distance along the line to a point; see [Going](#going) |
| `Holds(area)` | the area, in units, is not empty and is in the map |

`tilemap.AreaOf(min, max Tile)` is the area in units of the tiles from `min` to `max`, both included, and `Tile.Center()` the position at the middle of a tile.

## Going

| Call | What it does |
|---|---|
| `PointAlong(from, toward, distance)` | the nearest whole position at `distance` units from `from` along the line to `toward`; the point itself when the distance reaches it. A move takes each position from the start of its line, not from the position before: a step from step would be bent by the rounding (a step of 3 units at 22 degrees is always (3, 1)) and leave the line the client planned |
| `CanGo(from, to, radius)` | the body fits at `from`, and the new cells that its front enters at `to` are free; `to` is a step away: less than a cell on each axis |
| `Go(from, to, radius)` | the step is first clamped to a cell less one unit on each axis; the body goes to `to` when it can, else to the part of the step along x alone, then along y alone (so a body that grazes a corner slides along it), else it stays |
| Corner | crossing a corner needs both cells beside the corner free |
| Cost | [benchmarks](benchmark/move.md) |

All of it is integers only, so the client that runs the same rules gets the same positions.

## Written and copied

| Call | What it does |
|---|---|
| `m.Encode(w)` | writes the size, the spawn, the walls (as the words of the bit array) and the exits; the zone writes its map with its state, in its checkpoint and in the record that begins its log |
| `tilemap.Decode(r, version)` | reads what `Encode` wrote; a size that its words do not fit is an error |
| `m.Clone()` | a copy that shares nothing with the map: the map never changes and the engines share one, but a command or an action that holds one is copied like anything that holds a reference (R13) |

