# Moving and attacking

Status: the server is built (2026-11-29): the unit, `MoveTo` through the points of the client, the normal attack with its range, `AttackStarted` and the facing; [docs/action/zonelayer.md](../../docs/action/zonelayer.md) and [docs/tilemap.md](../../docs/tilemap.md) are the reference. The client is built as far as moving, attacking and the facing go (`client/`; [docs/client.md](../../docs/client.md)); the skill pattern is built with its first skill, the normal attack.

## Units

- **A tile is 64 units, and a unit is a pixel of the art.** `tilemap.TileSize` is 64. It must not change once the game is in production; before it, the owner may.
- **Speed:** a character walks 10 units a tick, 200 units a second, 3.1 tiles a second (a tick is 50 ms). How far a character goes in a tick is its speed over the ticks in a second, rounded to the nearest unit with a half up, so any speed is allowed in any tick. A step goes along the line to the point, rounded to whole units, so its length is between 9.8 and 10 units, and shorter than a cell.
- **The size of a map** is 100 by 100 tiles, 6,400 by 6,400 units. The village of the art is 40 by 27 tiles; the owner makes the map and gives it later.
- **The body** of a character is a square of radius 24 units, 48 wide, three quarters of a tile; the character is drawn a tile wide. A body of 28 would cut off the well and the two bridges of the map that the game began with. The range of the normal attack is 64, from the middle of the attacker to the edge of the target; it is set again when the owner looks at it.

## The commands

A skill, the normal attack included, is a command to the server, and the rule of the command is its action. A character can use a skill only when it owns it: the skills that a character owns, with the numbers that they have for it, are part of the character ([docs/skill.md](../../docs/skill.md)); the server has no list of skills that every character has.

| Command | What it does |
|---|---|
| `MoveTo(points)` | the character goes through the points; a new `MoveTo` replaces the old one |
| `Attack(target)` | the normal attack; it replaces any move the character is on |

An attack and a move replace each other: the last order is the one that holds. A walk is an activity of the character, with a number, and a later walk or an attack ends it ([skill activities](skill-activities.md)).

### `MoveTo` goes through the points of the client

The client works out the way and sends it as a list of points (1 to 512, `MaxMovePoints`; the way across a whole map is about 10,000 units, and the client puts a point every 32 to 64 units on it); the last is where the move ends. The client puts a point every 64 units on the stretches (`withWaypoints`), because the server walks each stretch from the point where the one before it ended, so that a character that begins a few steps off the way is back on it at the first point and the offset does not go on along a long stretch. The server finds no way: each tick the character goes along the straight line from where it began the stretch to the next point, as far as its speed goes (`PointAlong`, so the rounding of each step does not bend the line), and at a point it goes on along the next stretch with what is left of its speed in the same tick (`tilemap.Walk`), so a tick covers the same distance whatever the points are and the tick is one `EntityMoved` with the positions it went through. A new `MoveTo` replaces the old one: `ZoneLayerCharacterMoveToReplaceAction` runs before the moves of the tick and cancels the ones that are still to run, so that only the new move takes a step in the tick the command arrives. A step that a corner is in the way of slides along it (`Go`); one that cannot go at all ends the move where the character stopped; the client sees the character stop, and works out a new way when it learns that the ground changed. The server checks every step against the map and the speed, so a list that goes through a wall takes the character no farther than the wall.

The client works the way out on its own map with the same collision rules as the server (`Go`, `PointAlong`, `StepWalk`, `FreeForBody`; tested against the walks that Go makes, `server/game/worldfile/testdata/walk_vectors.json`): A* on the places that are a cell apart (the grain of the walls: a body fits at a position by the multiple of 16 it is nearest, so the grid has every way a body can go), then the points that the body does not need are left out. A stretch is taken only when the client's own walk of it, step by step with the speed that the server tells with the character (`CharacterDetail.speed`), reaches its end. The points are in the command, so a replay needs no search. The rules use only integers, so the client gets the same positions. The client plans the way as near to the walls as the body fits, with no margin, and the speed that is left of the tick at the end of a stretch is the speed the next stretch begins with, since the server goes on along it in the same tick. The server starts the way from where the character is when the command arrives, a few steps from where the client read it: a character that is not at the end of its way and has been quiet longer than the connection takes (four ticks and the time the first step of a way took to come) is sent again from where the server last said it was, to the same place (`app/walking.ts`), at most six times and not again from the same place; after a way is sent again it waits twice as long for the answer. The facing of a character while it goes is the direction of the whole stretch, since the direction of one rounded step flickers between two facings. The way of the client does not end with a few units back from the middle of the last tile to the exact point: the point itself is a candidate of the way like the middles of the tiles, so a stretch goes straight to it when it sees it. A point clicked where the body does not fit (by a wall, a tree or the edge of the map) is moved to the nearest place where it does (within 192 units),.

A server that moves characters on its own (monsters, NPCs) will need a way finder of its own: it is built when the first monster is, so that it costs little of the time of a tick (a table of the ways between regions, made again only when the ground changes).

### The normal attack

- **Range:** from the middle of the attacker to the edge of the target, the range of the normal attack: `skills.normal_attack.min_range_units` (48) plus the `attack_range_units` of the weapon worn (16 for the sword), a formula that the client and the server both have ([skill activities](skill-activities.md)). The edge of a body is its square, so the distance is the one from a point to a square, compared as squares of integers. A target out of range is ignored by the server without an answer; it takes no damage and the client is told nothing.
- **Cooldown:** 16 ticks, 0.8 s (`zonelayer.normal_attack.cooldown_ticks`). The attack itself takes one tick.
- **Damage:** the attack of the attacker times the scale of the skill, less the defense of the target, never less than 0 ([docs/skill.md](../../docs/skill.md)); a damage of 0 changes nothing.
- **Events:** an accepted attack emits `AttackStarted` (attacker, target, facing) and then the hit as a `HealthChanged`. A rejected attack emits nothing.

## Facing

The server holds the facing of each character body, in 16 directions (the sixteen views of the art): 0 is east and the numbers go clockwise on the screen, 4 south, 8 west, 12 north. It is the direction of the last step of a move, and the direction of the target when the character attacks. It is sent in `EntityAppeared` and the state of the zonelayer (so a client that arrives later draws it right), in `EntityMoved` and in `AttackStarted`. `state.FacingOf` works it out with integers, and the client uses the same cuts.

## The client

- **Right mouse on the ground:** works out the way to that point, and sends it in a `MoveTo`. **Right mouse on a character:** an attack when in range; out of range, `MoveTo` the nearest point from which the attack reaches, and the client sends the `CastSkill` of the normal attack when it is in range. While the target moves, the client sends a new `MoveTo` when it has moved far enough, within the limit of commands for a tick.
- **A, then left mouse on a character:** the attack, with the range shown while A is held; out of range it does what a right mouse does. A hits only the character that is pointed at, never the nearest. There are no keys that move.
- **One hit for each order:** the attack does not repeat by itself; the player clicks again. A loop on the client can be added later without a change of the server.
- **The skill pattern:** a skill of the client has a key, a range, the kind of what it aims at (a character or a point) and the shape that it shows; the normal attack is the first one (it aims at a character, and its shape is the circle of its range). The other skills of the key map are made with the same pattern, later, and are not built now.
- **The attack on the screen:** the client plays the swing of its own character at once, when it sends the `CastSkill`, and ignores the `AttackStarted` of itself. The other clients play it from the event. Damage and the hit are shown only when the server says (`HealthChanged`).
- **The map** is a file that the server and the client both read, with the walls and the ground, made by the owner; until it comes the client takes the walls from the state of the zone.

## Open

- The width of the deck of a bridge is a guess of the tool, to be set by the owner. The water moves in the art that the owner made, and the client draws it still.
- The way finder of the server for NPCs and monsters: a precomputed table of ways between regions (HPA\*-like), made again only when the ground changes, with a bound on the work of a tick; it is built with the first monster.
- A ground that changes while it is played: the client updates its map when it is told, and the server tells it the changes (not built).

## The cell, the event of the attack, and the numbers the client is told

- **The cell:** the walls are told in cells of 16 units (4 by 4 to a tile of 64), set by `world.cell_unit`; a body is stopped within 16 units of a wall, and a step is shorter than a cell. The tiles stay the unit of the layout and of the art ([docs/tilemap.md](../../docs/tilemap.md)). The client finds its way on the cells and checks every step on them.
- **The event of the attack:** `AttackStarted` is told for every attack that reaches the action with a target in the zonelayer: a hit in range (`hit`), and a miss out of range (not `hit`); an attack in the cooldown is not told. The cooldown that a hit begins is told to the attacker alone (`SkillCooldownStarted`, as for every skill), and the client of the attacker goes on cooldown by it, and every client shows the effect of the hit on the target when `hit` is true.
- **The numbers the client is told:** the variables of the configuration that are `Public` (the cooldown of the attack, the size of a tile and of a cell) are in `Welcome`, the numbers of the skills among them (`skills.<name>.*`); the world file gives every value ([docs/config.md](../../docs/config.md), [docs/world_file.md](../../docs/world_file.md)). The client keeps none of these numbers: it keeps the algorithm of the rules, and reads the numbers (and the limits of `Welcome`: the points of a move, the length of a chat line) when it logs in.

## What changed after (2026-11-30)

The plan above was written for the tile and for one map. Since then:

- **The tile is gone from the server.** A map is told in cells of 16 units (`world.cell_unit`), a spawn and an arrival in units, an exit in cells. `world.tile_unit`, `TileSize`, `wallTiles` and the width and height in tiles of `ZoneView` do not exist. A tile is only what the art is cut into.
- **Each engine has its own tick**, given by the world file for the world, each zone and (the same for its zonelayers) each zonelayer. The speed of a character is told in units a second (`player.stats.speed_per_second`) and the cooldown in milliseconds (`zonelayer.normal_attack.cooldown_ms`); each zonelayer works them out in its ticks, the speed rounded and the cooldown rounded up. The length of a tick is told with the map of the zone, and `Welcome` tells only the window of the commands.
- **A world is several files** (world, maps, entities, art) with a `cwd`, and the zones are joined by tunnels: [world file](../../docs/world_file.md). The client holds no map: the server gives it the art.
- **Things that stand on the ground are static entities** (trees, rocks, houses, gates) with a shape of their own, put on each zonelayer by the map. What they block is counted in the zonelayer, so it can change while the game runs: [static entity](../../docs/entity/static.md).
