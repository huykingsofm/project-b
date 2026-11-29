# The world file

`server/game/worldfile`. The JSON file that a new cluster starts from, given to the server with `-world` ([server](server.md)); `world.json` at the root of the repository is the one of the demo. It says everything: no value is in the code as a default.

## Shape

| Key | Meaning |
|---|---|
| `config` | the JSON value of every variable of the [configuration](config.md), by name; the variables that are `Fixed` (`world.tile_unit`, `world.cell_unit`) must have the value that the program is built with |
| `zones` | the zones, numbered 1, 2, ... in this order |
| `zones[].map` | `widthTiles`, `heightTiles`, `spawn` (a tile), and the walls: `wallTiles` (whole tiles) or `wallCells` (cells of 16 units, so a wall can be smaller than a tile; when there are cells, the tiles are not read) |
| `zones[].zoneLayers` | one object for each zonelayer: `capacity` (how many characters it holds) and `regenEvery` (ticks between heals) |
| `exits` | `from` and `to` (the number of a zone in `zones`, counted from 0), `min` and `max` (the area, in tiles, both included), and `arrival` (a tile of the other zone) |

A field that is not in this table is an error.

## Loading

| Call | Result |
|---|---|
| `worldfile.Load(path)`, `Parse(bytes)` | reads the file; an error when it is not JSON, has an unknown field, a zone with no zonelayer, no zone, or an exit to a zone that is not there |
| `File.CheckConfig()` | an error that names every variable of `config` that no package declares and every declared variable that it leaves out; asked once every package is linked, so the server asks it and the `worldfile` tests do |
| `File.ConfigDocument()` | `config` as the document of a `config.Store` |
| `File.Make(cluster)` | sends the world the commands that make the zones, the zonelayers and the exits, and steps the cluster until they are made |
| `worldfile.WorldID`, `ZoneID(n)` | the IDs of the world and of the zone with the number n (from 0) |

## Example

`world.json` has two zones of 10 by 5 tiles (the first with a tree on the tiles (5,0) and (5,1)), three zonelayers (two for the first zone, one for the second) of 50 characters, and an exit on the east edge of each zone to the west edge of the other.
