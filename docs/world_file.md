# The files of a world

`server/game/worldfile`. A world is made of JSON files that a new cluster starts from; the server is given the first, the **world file**, with `-world` ([server](server.md)), and it points to the others. Nothing of a world is in the code as a default, and a field that is not in a table below is an error. The files of the tests are in `test/`; the world that is played, with its pictures, is in `.world/`, which Git does not track.

| File | What it is |
|---|---|
| world file | the config, the tick of the world, the zones and the tunnels; the paths of the other files |
| entities file | the types of the static entities, shared by the worlds that use it |
| art file | the pictures, each with an ID: the tilesets of the ground, the sprites of the things and the pictures for the client; the address they are served from, when it is not the server |
| map file | one map: its size, spawn, walls, exits, the entities that stand on it, and its ground |

## The world file

| Key | Meaning |
|---|---|
| `cwd` | the directory the paths below are counted from, itself counted from the directory of the world file unless it is absolute (the directory of the world file when left out); worlds that use the same `cwd` share their entities, art and maps |
| `config` | the JSON value of every variable of the [configuration](config.md), by name; the variable that is `Fixed` (`world.cell_unit`) must have the value that the program is built with |
| `tickMs` | how long a tick of the world engine is, in milliseconds |
| `entities`, `art` | the paths of the entities file and the art file (`art` may be left out) |
| `zones[]` | the zones, numbered 1, 2, ... in this order: `map` (the path of its map file), `tickMs`, `layers` (how many zonelayers it has when it is made), `capacity` (the characters each holds), `regenEveryMs` (how long it takes to heal the characters of a zonelayer, 0 for never) |
| `spawners[]` | the places where monsters appear: `zone` (the number of a zone), `species` (`rabbit`), `center` (`{x, y}` in units, inside the map of the zone) and `radius` (units, 0 or more); how many, how often and what a monster is are in the configuration, since the world file holds places only |
| `tunnels[]` | `a` and `b`, each `{zone, exit}`: the number of a zone and the ID of an exit of its map. A tunnel is an exit at each end, one in each direction; a character that takes the exit at `a` comes out at the `arrival` of the exit at `b`, and the other way round |

### Stats and progress

For each species (`player`, `monster.rabbit`) the file gives `<species>.stats.*` (each a whole number from 0 to 100,000,000, `max_energy` among them, but `visibility`, a word) and `<species>.progress.*`: `spiritual_qi` and `experience` (0 to 4,294,967,295), `major_realm` and `minor_realm` (0 to 100) and `level` (0 to 100,000,000). All are listed in the files of the tests ([skill](skill.md)).

### Time and speed

Every engine has a tick of its own: the world, each zone, and the zonelayers of a zone (they have the tick of their zone). What is told in time is told in time, and each engine works it out in its own ticks:

| Value | Unit | Worked out as |
|---|---|---|
| `player.stats.speed_per_second` | units a second | units a tick: `speed * tickMs / 1000`, rounded to the nearest unit with a half up (`state.RoundedPerTick`) |
| `terrain.road.speed_delta_per_second` | units a second added on a road | units a tick: `(speed + delta) * tickMs / 1000`, rounded the same way |
| `regenEveryMs` of a zone | milliseconds | ticks: `regenEveryMs / tickMs` |
| `monster.rabbit.spawner.refill_every_milliseconds` | milliseconds | ticks: `refill / tickMs`, for a zone that has a spawner of rabbits |
| `monster.rabbit.stats.speed_per_second` | units a second | units a tick, rounded the same way |

A speed is rounded, so any speed is allowed in any tick. The file is **refused** when a heal does not come to a whole number of ticks in the tick of any zone. The cooldown of a skill (`<species>.skill.<name>.cooldown_milliseconds`) is worked out in ticks of the zonelayer at each use, rounded up. The variables that count the ticks of an engine for its own housekeeping (`checkpoint.every_ticks`, `eventlog.hash_every_ticks`, `replay.line_cache_every_ticks`, `unsettled_messages.*`) stay in ticks of the engine that reads them.

## The entities file

`static` is the list of the types of static entity ([entity](entity/static.md)):

| Key | Meaning |
|---|---|
| `id` | the number that the state and the protocol tell the type by; never changed or reused, since checkpoints and the log write it |
| `name` | what the maps call the type |
| `art` | the ID of the sprite that draws it (left out for a type with no picture, as in the tests) |
| `ground` | characters walk over it (a bridge), and it is not sorted with them |
| `foot` | `{x, y}`: where the picture stands, counted from the top left corner of the rectangle of the entity, in units at the size of the picture; by default the middle of the rectangle |
| `collision` | what it blocks, in one of two ways below |
| `visibility` | who is told of an entity of the type: `all` (everyone who watches the zonelayer, wherever they are; the default) or `sight` (only the ones whose sight reaches it); see [sight](sight.md) |

A **shape** collision, `{shape, width, depth}`, is a `rect`, an `ellipse` or `none` (a rectangle that blocks nothing) of `width` by `depth` units at the size of the picture. It is worked out into cells for each place the type is put at, whatever the scale. A **cells** collision, `{widthCells, heightCells, cells}`, is a rectangle of that many cells where the listed cells `[dx, dy]` (from the top left one) are blocked: any shape, a gate with a gap in it, and the same wherever it is put (it cannot be scaled).

The rule for a shape: the rectangle takes every cell it touches; the ellipse takes every cell whose nearest point to the middle of the ellipse is in it. The size and the origin are whole units and the maths integers only, so every machine makes the same world.

## The art file

| Key | Meaning |
|---|---|
| `tilesets[]` | `id`, `image` (a path counted from the `cwd`), `tileSize` (units; the tiles of the picture are as many pixels), `columns`, `padding` (pixels round each tile that copy its own edge, so that a tile drawn at a scale that is not 1 does not take in its neighbour in the picture; 0 for a picture with none) |
| `sprites[]` | `id`, `image`, `anchorX`, `anchorY` (the point of the picture that stands on the ground, in pixels from its top left corner) |
| `ui[]` | `id`, `image`: the pictures that the client draws by their ID and that no map or entity names (the bodies of the characters, the gear, the mist, the HUD, the cursor); the IDs of this list are used only among themselves |
| `baseUrl` | the address that the pictures are served from, an `http` or `https` URL (a CDN in front of a store); left out, the server gives them from its disk |
| `manifest` | the path of the manifest, needed with `baseUrl` (see below) |

The server only checks that the IDs are not used twice and that the pictures are files. The clients are given the art, the types, the ground and the pictures for the client as one document (`GET /world/art.json`; `ui` is the URL of each picture by its ID) and, with no `baseUrl`, the pictures that the art names, with the minimap of each map (`GET /world/assets/<path>`): nothing else under the `cwd` is given.

### The pictures in a store

With a `baseUrl` the URL of a picture is the base URL followed by its **key**, and the server gives no picture itself. The key is in the **manifest**, a JSON object from the path of a picture (as the art and map files write it, counted from the `cwd`) to its key in the store, for example `"bodies/east.webp": "bodies/east.7f3a9c2b1d04.webp"`. A key holds the hash of the picture, so a picture that changes has a new key and a CDN may keep every key for good. The tool that puts the pictures in the store writes the manifest ([art storage](../plan/en/art-storage.md)); the server reads it when it starts and refuses the world when a base URL is not an `http` or `https` URL with a host, when there is no manifest with it, or when the manifest has no key for a picture that the world names (a tileset, a sprite, a picture for the client or the minimap of a map). The pictures, the manifest and the base URL are not a state: nothing of them is in the log, the checkpoints or the hash.

## The map file

| Key | Meaning |
|---|---|
| `widthCells`, `heightCells` | the size, in cells of 16 units |
| `spawn` | where characters appear, `{x, y}` in units; not a wall |
| `wallRows` | one string for each row of cells, from the top, one character for each cell: `#` is a wall and any other free; a row left out is free. Only the ground has walls: what stands on it blocks by its own collision |
| `terrain` | the ground besides the walls, by name (today `road`): for each kind, rows like `wallRows` in which `#` is a cell of that kind; a row left out has none. The kinds add up, a cell may be in several. The name is the kind of ground, a name that is none is refused |
| `exits[]` | `id`, `min` and `max` (the area, in cells, both included), `arrival` (where a character comes out, in units, when it arrives by a tunnel that ends here) |
| `placements[]` | the entities that stand on the map when a zonelayer is made: `type` (a name of the entities file), `origin` (the top left corner of the rectangle of the entity, in units), `scale` (the size of the picture, 1 when left out) |
| `art` | `layers[]` from the lowest: `name`, `tileset` (an art ID), `cells` as `[x, y, index]` (the cell, in tiles of the tileset, and the number of the tile in the picture); a cell that is not listed has none. `minimap`: the path of a picture of the whole map, counted from the `cwd` like the pictures of the art, north up, that the client draws as the map of the zone (a map with none has no minimap; the file must be there) |

A shape collision is made at the `scale` of a placement; the rectangle starts at the `origin`, so a footprint that is centred on the foot of a picture has the origin at the foot less half of the scaled size.

## Loading

| Call | Result |
|---|---|
| `worldfile.Load(path)` | reads the world file and the files that it points to; an error when one cannot be read, is not JSON, has a field that is not in its table, or when they do not hold together (`Check`, `CheckParts`) |
| `Parse(bytes)` | only the world file, checked alone |
| `File.Check()` | a world with no zone or tick, a zone with no zonelayer, a tunnel to a zone that is not there, a time that does not come to whole ticks |
| `File.CheckParts()` | an ID or name of a type used twice, a placement of a type that is not there, art that is none, a picture that is not a file, a tunnel to an exit that is not in the map, a map or a placement that cannot be made |
| `File.CheckConfig()` | every variable of `config` that no package declares and every declared variable that it leaves out; asked once every package is linked |
| `File.ConfigDocument()` | `config` as the document of a `config.Store` |
| `File.Make(cluster)` | sends the world the commands that make the zones (with their static entities), then each zone the commands that make its zonelayers, then the world the commands for the spawners and the tunnels, and steps the cluster until they are made |
| `File.ClientDocument()`, `File.Asset(path)` | what the clients are given, and the file of a picture of the art |
| `worldfile.WorldID`, `ZoneID(n)` | the IDs of the world and of the zone number n (from 0) |

## Examples

`test/world-test-small.json` has two zones of 40 by 20 cells with a tunnel between them, on the entities of `test/configs/`. `test/world-test-big.json` is world 1, 400 by 400 cells with 230 static entities, without its ground. The world that is played is kept in `.world/` (outside Git): its walls are the water, each prop is a static entity of one of 34 types, and its ground and pictures are in the art.
