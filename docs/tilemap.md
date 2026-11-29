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
| `Step(from, toward, distance, radius)` | see [Step](#step) |
| `Holds(area)` | the area, in units, is not empty and is in the map |

`tilemap.AreaOf(min, max Tile)` is the area in units of the tiles from `min` to `max`, both included, and `Tile.Center()` the position at the middle of a tile.

## Step

| | |
|---|---|
| Result | the position after one step from `from` toward a point, of at most `distance` units (less than a cell, so it is clamped to 15), and whether the body moved |
| Rounding | the nearest whole position to the point on the line; the point itself when it is that near; integers only, so the client gets the same position |
| Does not move | when `distance` is not above 0, `from` is the point, the body does not fit at `from`, or the new position would touch a cell that is a wall or outside the map |
| Corner | crossing a corner needs both cells beside the corner free |
| Cost | [benchmarks](benchmark/move.md) |

## Written and copied

| Call | What it does |
|---|---|
| `m.Encode(w)` | writes the size, the spawn, the walls (as the words of the bit array) and the exits; the zone writes its map with its state, in its checkpoint and in the record that begins its log |
| `tilemap.Decode(r, version)` | reads what `Encode` wrote; a size that its words do not fit is an error |
| `m.Clone()` | a copy that shares nothing with the map: the map never changes and the engines share one, but a command or an action that holds one is copied like anything that holds a reference (R13) |

