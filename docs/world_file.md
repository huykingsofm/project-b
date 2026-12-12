# The files of a world

`server/game/worldfile`. A world is made of JSON files that a new cluster starts from; the server is given the first, the **world file**, with `-world` ([server](server.md)), and it points to the others. Nothing of a world is in the code as a default, and a field that is not in a table below is an error. The files of the tests are in `test/`; the world that is played is in `world/`, in Git but for its pictures and sounds, which are in the object store and which Git ignores by their extension (`.webp`, `.png`, `.jpg`, `.ogg`, `.mp3`, `.wav`, `.woff2`). `make review` (`tools/assetreview`) serves, at `127.0.0.1:5180` only, a page of every picture, song and sound of `world/world-1.json`, each with its key in the catalog, what in the game uses it and its file, and a tab **Skills** (`/skills.json`): each skill with its words in each language, its icon, the species that own it when they are made, its numbers (`skills.<name>.<field>`: key, value, whether the world sets it), the properties of its description, its activity with its tags and what each tag means, the pictures of its effects played, and the items that teach it; it reads the world again on each reload.

| File | What it is |
|---|---|
| world file | the config, the tick of the world, the zones and the tunnels; the paths of the other files |
| entities file | the types of the static entities, shared by the worlds that use it |
| art file | the pictures, each with an ID: the tilesets of the ground, the sprites of the things, and the pictures that no map names (the HUD, the characters, the effects); read by the package `tools/worldpush/worldart`, not by the server |
| audio file | the songs and the sounds, each with an ID, the playlist of each zone, and the sounds of each skill and item; read by the package `tools/worldpush/worldaudio`, not by the server |
| text file | the languages of the words of the content, each with the file of its words (by key, an ICU message each); read by the package `tools/worldpush/worldtext`, not by the server |
| fonts file | the faces of the fonts, each a WOFF2 file with its family, style, weight and range of characters; read by the package `tools/worldpush/worldfont`, not by the server |
| world map file | the point of each zone on the world map, with the name of the zone; read by the package `tools/worldpush/worldmap`, not by the server ([world map](../plan/en/world-map.md)) |
| map file | one map: its size, spawn, walls, exits, the entities that stand on it, and its ground |

## The world file

| Key | Meaning |
|---|---|
| `cwd` | the directory the paths below are counted from, itself counted from the directory of the world file unless it is absolute (the directory of the world file when left out); worlds that use the same `cwd` share their entities, art and maps |
| `config` | the JSON value of every variable of the [configuration](config.md), by name; the variable that is `Fixed` (`world.cell_unit`) must have the value that the program is built with |
| `tickMs` | how long a tick of the world engine is, in milliseconds |
| `entities`, `art`, `audio`, `text`, `fonts`, `worldMap` | the paths of the entities file, the art file, the audio file, the text file, the fonts file and the world map file (all but `entities` may be left out) |
| `zones[]` | the zones, numbered 1, 2, ... in this order: `map` (the path of its map file), `tickMs`, `layers` (how many zonelayers it has when it is made), `capacity` (the characters each holds), `regenEveryMs` (how long it takes to heal the characters of a zonelayer, 0 for never), `spiritualQi` (`perSecond` and `capacity`, in whole points: the pool of spiritual qi that the zone makes and that its characters take in; none for a zone with no qi) |
| `spawners[]` | the places where monsters appear: `zone` (the number of a zone), `species` (`rabbit`, `pig`, `deer`), `center` (`{x, y}` in units, inside the map of the zone) and `radius` (units, 0 or more); how many, how often and what a monster is are in the configuration, since the world file holds places only |
| `townsfolk[]` | the people and animals that no player plays and nobody fights ([NPCs](../plan/en/npcs.md)): `zone` (the number of a zone; every zonelayer of it has the townsfolk from when it is made), `name` (the word of its role, small letters, digits and `_`: the text has `townsfolk.<name>.name` and `townsfolk.<name>.talk`), `look` (a name of `townsfolk.looks` of the configuration), `way` (its points `{x, y}` in units, each inside the map and free for a body of `townsfolk.radius`: one point stands it there, more walk it to the last and back, again and again) and `facing` (0 to 15, east first, clockwise, for one that stands); how fast it walks, how long it waits and who sees it (`townsfolk.visibility`, `"sight"` or `"all"`) are in the configuration (`townsfolk.*`) |
| `tunnels[]` | `a` and `b`, each `{zone, exit}`: the number of a zone and the ID of an exit of its map. A tunnel is an exit at each end, one in each direction; a character that takes the exit at `a` comes out at the `arrival` of the exit at `b`, and the other way round |

### Stats and progress

For each species (`player`, `monster.rabbit`, `monster.deer`) and each form of a monster (`monster.pig.piglet`, `monster.pig.student`) the file gives `<species>.stats.*` (each a whole number from 0 to 100,000,000, `max_energy` among them, but `visibility`, a word) and `<species>.progress.*`: `spiritual_qi` and `experience` (0 to 4,294,967,295), `major_realm` and `minor_realm` (0 to 100) and `level` (0 to 100,000,000). All are listed in the files of the tests ([skill](skill.md)).

### Time and speed

Every engine has a tick of its own: the world, each zone, and the zonelayers of a zone (they have the tick of their zone). What is told in time is told in time, and each engine works it out in its own ticks:

| Value | Unit | Worked out as |
|---|---|---|
| `player.stats.walk_speed_per_second` | units a second | units a tick: `speed * tickMs / 1000`, rounded to the nearest unit with a half up (`state.RoundedPerTick`) |
| `terrain.road.speed_delta_per_second` | units a second added on a road | units a tick: `(speed + delta) * tickMs / 1000`, rounded the same way |
| `regenEveryMs` of a zone | milliseconds | ticks: `regenEveryMs / tickMs` |
| `monster.rabbit.spawner.refill_every_milliseconds` | milliseconds | ticks: `refill / tickMs`, for a zone that has a spawner of rabbits |
| `monster.rabbit.stats.walk_speed_per_second` | units a second | units a tick, rounded the same way |

A speed is rounded, so any speed is allowed in any tick. The file is **refused** when a heal does not come to a whole number of ticks in the tick of any zone. The cooldown of a skill (`skills.<name>.cooldown_milliseconds`) is worked out in ticks of the zonelayer at each use, rounded up. The variables that count the ticks of an engine for its own housekeeping (`checkpoint.every_ticks`, `eventlog.hash_every_ticks`, `replay.line_cache_every_ticks`, `unsettled_messages.*`) stay in ticks of the engine that reads them.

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
| `pictures[]` | `id` (under a branch: `ui/`, `character/monster/` or `effect/`), `image`, and `atlas` for a picture cut into square cells: `cell` (pixels), `columns`, and for a sheet of animations `baseline` (the line of the cell that the feet are on), `rows` (the row of each view) and `clips` (`column`, `frames`, `fps` and `loop` of each clip: `loop` is false for one that plays once, as `hurt`); or `frames` for a sheet of frames of any size, each `[x, y, width, height, offsetX, offsetY]` in pixels: its rectangle in the picture, and where its top left corner is drawn from the point that it is drawn at |
| `items[]` | for each kind of item, by the `name` that the configuration calls it by: `icon` (in the inventory and the slots) and `ground` (lying on the ground), both IDs of pictures |
| `looks[]` | for each look that a player chooses, by the `name` that the configuration calls it by (`player.looks`): `portrait`, the ID of the picture of its avatar, `weaponItem`, the item whose wearer is drawn with the sword, and `outfits`, a list of `{fromMajorRealm, manifest}` that begins at major realm 0 and goes up: the outfit that a person wears is the last whose `fromMajorRealm` is not above its major realm. A manifest is the file that the designer hands over with the atlases of an outfit (counted from the cwd of the world; `tools/outfitpack` makes one, with the sword drawn into its equipped atlases, from the handover of the designer). The manifest tells the cell, the foot, `restHeight`, the sixteen `directions` (the facings of the server, east first, clockwise) and the `actions` (`stand`, `walk`, `run`, `punch-down`, `punch-forward`, `hurt`, `fall`, `meditate`), each with two atlases, `atlas.body` (the body alone) and `atlas.equipped` (the body holding the sword), each with a column for each frame and a row for each heading, `durationsMs`, `loop`, `returnTo`, `holdLastFrame`, `impactFrames` and `distancePerCycle` (for a gait). The pictures that it names are PNG files, and the world holds them as WebP with the same paths. `worldpush` reads and checks it, and puts each atlas in the catalog as the picture `actor/<name>/<from major realm>/<action>` and the other as `actor/<name>/<from major realm>/<action>-equipped`. A world with an art file has the pictures of every look |
| `townsfolkLooks[]` | for each look of a townsfolk, by the `name` that `townsfolk.looks` of the configuration calls it by: `manifest`, a manifest in the format of the looks of the people with the actions `stand` and `walk` and the atlas `atlas.body` only (no sword). `worldpush` puts each atlas in the catalog as the picture `actor/<name>/0/<action>`, as the outfit from major realm 0 of a person's look; a name of `looks[]` cannot be one of these |
| `skills[]` | for a skill that has an icon, by its `name`: `icon`, an ID of a picture |

The art is read and checked by the package `tools/worldpush/worldart` (`worldart.Load(file)`), which only `tools/worldpush` uses; the server and the rules of the world (`worldfile`) do not read it. It refuses a picture that is not a file, an ID used twice, a picture of `pictures` under no branch, an atlas or a clip that does not fit its columns, a type whose `art` is no sprite, a layer whose tileset is none, a frame with no width or height or a negative x or y, an item or a skill that is none or is named twice, a picture of either that is none, and, in a world with an art file, a form with no atlas `character/monster/<form>` and an item with no pictures (a skill may have no icon).

### The catalog

`Art.Catalog(urlOf)` is everything that the client draws, as one JSON document ([art storage](../plan/en/art-storage.md)); `urlOf` gives the URL of each picture from its path:

| Key | Value |
|---|---|
| `pictures` | by ID: `url`, and how it is drawn: a tileset `ground/tileset/<id>` (`tileSize`, `columns`, `padding`), a sprite `ground/sprite/<id>` (`anchorX`, `anchorY`), the minimap of a zone `minimap/zone-<n>`, a picture of `pictures` (`atlas` when it has one) |
| `forms` | by the number of a form (`species << 8 | form`): the ID of its atlas (`256` → `character/monster/rabbit`, `512` → `character/monster/piglet`, `513` → `character/monster/student`) |
| `types` | by the number of a type: `name`, `sprite` (an ID), `ground`, `footX`, `footY` |
| `zones` | by the number of a zone (from 1): `layers` (each with `tileset` as an ID), `minimap` (an ID) and `pictures`, the IDs of the pictures that its ground is drawn with (the tilesets of its layers and the sprites of the types that its map places, sorted) and the atlases of the looks of its townsfolk, which the client loads when its character goes to the zone |
| `items` | by the `ItemID` of a kind of item: `name`, `icon` and `ground`, as in the art file |
| `skills` | by the `SkillID` of a skill that has an icon: `name`, `icon` |
| `startZones` | the numbers of the zones that a new character starts in (`player.start_zones` of the configuration), of which the player chooses one when it makes its character |
| `worldMap` | the [world map file](#the-world-map-file) with `links[]`: `a` and `b`, the numbers of two zones that a tunnel joins, once for each pair, in the order of the tunnels; left out for a world with no world map file |
| `looks` | by the number of a look (its place in `player.looks`, from 1): `name`, `portrait` (an ID), `cell`, `anchor`, `restHeight`, `weapon` (`item`, `picture` an ID, `cell`) and `actions` by name, each with `picture` (an ID), `frames`, `durationsMs`, `loop`, `holdLastFrame`, `impactMs`, `distancePerCycle` and `weapons`: for each heading and frame `[layer, a, b, c, d, tx, ty]` |
| `townsfolkLooks` | by the number of a look of a townsfolk (its place in `townsfolk.looks`, from 1): as `looks`, with no portrait, no weapon and one outfit; the atlases of the looks of the townsfolk of a zone are in `pictures` of the zone |

The server does not read the art and gives no picture: it tells the clients only numbers (the zone, the type, the species, the item, the skill). `tools/worldpush` reads the art, puts the pictures and the catalog in the store, or writes the catalog of the pictures on the disk for development (`-local`), and the client reads the catalog from there. The pictures and the catalog are not a state: nothing of them is in the log, the checkpoints or the hash.

## The audio file

| Key | Meaning |
|---|---|
| `songs[]` | `id` (a name with no `/`), `file` (a path counted from the `cwd`) |
| `zones` | by the number of a zone (from 1, as a string): the IDs of the songs of its playlist; a zone that is not listed is silent |
| `sounds[]` | the sound effects: `id` (a name with no `/`), `file` (a path counted from the `cwd`) |
| `skills` | by the name of a skill (`normal_attack`, `dragon_flight`): `cast` and `hit`, the IDs of its sounds when it is cast and when it hits; either may be left out, and a skill that is not listed is silent |
| `items` | by the name of an item (`healing_pill`): `use`, the ID of its sound when it is used |

The audio is read and checked by the package `tools/worldpush/worldaudio` (`worldaudio.Load(file)`), which only `tools/worldpush` uses; the server does not read it. It refuses a world with no audio file, a song or a sound that is not a file, an ID used twice or with a `/`, a playlist that names a song that is none or one song twice, a zone that is not a zone of the world, a skill or an item that is none, and a sound of a skill or an item that is none. Each refusal names what is wrong.

`Audio.Catalog(urlOf)` is everything that the client plays, as one JSON document ([art storage](../plan/en/art-storage.md)):

| Key | Value |
|---|---|
| `songs` | by ID, `music/<id>`: `url` |
| `zones` | by the number of a zone: the IDs of its songs (`music/<id>`), in the order of the file |
| `sounds` | by ID, `sfx/<id>`: `url` |
| `skills` | by the number of a skill: `cast` and `hit`, the IDs of its sounds (`sfx/<id>`) |
| `items` | by the number of an item: `use`, the ID of its sound (`sfx/<id>`) |

`tools/worldpush` puts the songs, the sounds and the catalog in the store, or writes the catalog on the disk for development (`-local`). The sounds are made by `tools/sfxgen` ([client](client.md#sound-effects)). The songs, the sounds and the catalog are not a state: nothing of them is in the log, the checkpoints or the hash.

## The text file

| Key | Meaning |
|---|---|
| `languages[]` | `code` (BCP 47: `vi`, `en`, `zh-Hans`), `file` (a path counted from the `cwd`: a JSON object of each key and its ICU message) |

The words are read and checked by the package `tools/worldpush/worldtext` (`worldtext.Load(file)`); the server does not read them. A world with no text file has no words. It refuses a file that names no language, a code that is empty or twice, a key that one language has and another has not, and a thing of the content that the server tells (`ContentView`: a kind of item, a skill, a stat, a slot of the equipment, a kind of damage, a realm, a form) with no name in a language (`<kind>.<name>.name`: `item.healing_pill.name`, `stat.magic_attack.name`, `form.rabbit.name`); each refusal names the language and the keys.

A description is `<kind>.<name>.description`, an ICU template whose parameters are the names of the properties of its thing (`"Heals {heal}."` for `item.healing_pill`); a property that a description shows and that is not a stat has a line, `property.<name>.line`, whose only parameter is `{value}` (`"Cooldown: {value}"`). `worldtext` refuses a description of no thing, a description or a line that names a parameter that its thing has not (inside a plural or a select too), a message that cannot be read, and a property that a description shows with no line in a language. A description may be left out: the client then shows the name and the lines only.

`Text.Catalog(urlOf)`:

| Key | Value |
|---|---|
| `languages` | by the code of a language: `url`, its file of words |

## The fonts file

| Key | Meaning |
|---|---|
| `faces[]` | `id` (its name in the store), `family` (`Noto Sans`), `style` (`normal`), `weight` (`400`, or a range `100 900`), `unicodeRange` (as CSS writes it), `file` (a `.woff2`, counted from the `cwd`) |

The fonts are read and checked by the package `tools/worldpush/worldfont` (`worldfont.Load(file)`); the server does not read them. A world with no fonts file has none. It refuses an ID that is empty or twice, a face with no family, style or weight, and a file that is not there or not WOFF2.

`Fonts.Catalog(urlOf)` is `faces[]`, in the order of the file: `family`, `style`, `weight`, `unicodeRange` and `url`, what a `@font-face` of CSS says.

`tools/worldpush` puts the words, the fonts and their catalogs in the store as it puts the pictures and the audio, each medium in its folder (`text/`, `fonts/`), or writes the catalogs on the disk for development (`-local`). They are not a state: nothing of them is in the log, the checkpoints or the hash.

## The world map file

| Key | Meaning |
|---|---|
| `width`, `height` | the size of the plane that the points are on, in its own units (more than 0); the client fits it in its panel |
| `zones[]` | every zone of the world, once: `zone` (its number, from 1), `name` (a lower-case word with digits and `_`, no two alike; the words of the zone are `zone.<name>.name` in the [text file](#the-text-file), in every language) and `x`, `y` (its point, on the plane) |

The client draws it on the picture `ui/world-map/background` of the art file, when there is one, stretched over the plane (so the plane has the shape of the picture), with each point on the place of the picture that shows its zone. The lines between the zones are not in it: `tools/worldpush/worldmap` makes one for each pair of zones that `tunnels[]` of the world file joins. `worldmap.Load(file)` reads and checks it, and refuses a zone with no point or with two, a point of a zone that is not in the world, a name that is no word or is twice, a point off the plane and a plane with no size. The catalog of the art tells it as `worldMap`, and `worldtext` asks every language for the name of each zone.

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
| `File.CheckParts()` | an ID or name of a type used twice, a placement of a type that is not there, a tunnel to an exit that is not in the map, a map or a placement that cannot be made |
| `File.CheckConfig()` | every variable of `config` that no package declares and every declared variable that it leaves out; asked once every package is linked |
| `File.ConfigDocument()` | `config` as the document of a `config.Store` |
| `File.Make(cluster)` | sends the world the commands that make the zones (with their static entities and townsfolk), then each zone the commands that make its zonelayers, then the world the commands for the spawners and the tunnels, and steps the cluster until they are made |
| `File.ReadJSON(path, what, value)`, `File.Directory()`, `File.StaticTypes()`, `File.MapArt(n)`, `SpeciesNames()`, `SpeciesNumber(name)`, `FormNames(species)`, `FormNumber(species, form)` | what `worldart` reads of the world: a file of the `cwd`, the `cwd`, the types, the art of the map of the zone n (from 1), the species and the forms of each |
| `worldfile.WorldID`, `ZoneID(n)` | the IDs of the world and of the zone number n (from 0) |

## Examples

`test/world-test-small.json` has two zones of 40 by 20 cells with a tunnel between them, on the entities of `test/configs/`. `test/world-test-big.json` is world 1, 400 by 400 cells with 230 static entities, without its ground. The world that is played is kept in `world/`: it has two zones joined by a tunnel (the exit `north` of zone 1, the village, and the exit `south-east` of zone 2, Thien Co Cac); its walls are the water, each prop is a static entity of one of 75 types (the types of zone 2 are named `thien-co-cac-*`), and its ground and pictures are in the art.
