# Moving and attacking

Status: the server is built (2026-11-29): the unit, `MoveTo` through the points of the client, the normal attack with its range, `AttackStarted` and the facing; [docs/action/zonelayer.md](../../docs/action/zonelayer.md) and [docs/tilemap.md](../../docs/tilemap.md) are the reference. The client is built as far as moving, attacking and the facing go (`client/`; [docs/client.md](../../docs/client.md)); the skill pattern is built with its first skill, the normal attack.

## Units

- **A tile is 64 units, and a unit is a pixel of the art.** `tilemap.TileSize` is 64. It must not change once the game is in production; before it, the owner may.
- **Speed:** a character walks 3 units a tick, 60 units a second, 0.94 tile a second (a tick is 50 ms). A speed is a whole number of units a tick. A step goes along the line to the point, rounded to whole units, so its length is between 2.8 and 3 units.
- **The size of a map** is 100 by 100 tiles, 6,400 by 6,400 units. The village of the art is 40 by 27 tiles; the owner makes the map and gives it later.
- **The body** of a character is a square of radius 12 units (the radius of the art). The range of the normal attack is twice the body (a tile is 64, the body 24 wide); it is set again when the owner looks at it.

## The commands

The server does not know skills. A skill, the normal attack included, is a command to it, and the rule of the command is its action.

| Command | What it does |
|---|---|
| `MoveTo(points)` | the character goes through the points; a new `MoveTo` replaces the old one |
| `Attack(target)` | the normal attack; it replaces any move the character is on |

An attack and a move replace each other: the last order is the one that holds. Each order takes a number from the character (`GiveOrder`), and an order that goes on over many ticks ends when the character holds a later number.

### `MoveTo` goes through the points of the client

The client works out the way and sends it as a list of points (1 to 32, `MaxMovePoints`); the last is where the move ends. The server finds no way: each tick the character goes along the straight line from where it began the stretch to the next point, as far as its speed goes (`PointAlong`, so the rounding of each step does not bend the line), and goes on to the next at a point. A step that a corner is in the way of slides along it (`Go`); one that cannot go at all ends the move where the character stopped; the client sees the character stop, and works out a new way when it learns that the ground changed. The server checks every step against the map and the speed, so a list that goes through a wall takes the character no farther than the wall.

The client works the way out on its own map with the same collision rules as the server (`Go`, `PointAlong`, `FreeForBody`; tested against the same vectors as Go): A* on the tiles, then the points that the body does not need are left out. The points are in the command, so a replay needs no search. The rules use only integers, so the client gets the same positions. The client plans the way a cell wider than the body on each side (`PLAN_MARGIN`), because the server starts it from where the character is when the command arrives, a few steps from where the client read it. The facing of a character while it goes is the direction of the whole stretch, since the direction of one rounded step flickers between two facings. The way of the client does not end with a few units back from the middle of the last tile to the exact point: the point itself is a candidate of the way like the middles of the tiles, so a stretch goes straight to it when it sees it. A point clicked where the body does not fit (by a wall or the edge of the map) is moved to the nearest place where it does, and a stretch keeps as much margin from walls as its two ends allow.

A server that moves characters on its own (monsters, NPCs) will need a way finder of its own: it is built when the first monster is, so that it costs little of the time of a tick (a table of the ways between regions, made again only when the ground changes).

### The normal attack

- **Range:** from the middle of the attacker to the edge of the target, 64 units (`zonelayer.normal_attack.range`). The edge of a body is its square, so the distance is the one from a point to a square, compared as squares of integers. A target out of range is ignored by the server without an answer; it takes no damage and the client is told nothing.
- **Cooldown:** 16 ticks, 0.8 s (`zonelayer.normal_attack.cooldown_ticks`). The attack itself takes one tick.
- **Events:** an accepted attack emits `AttackStarted` (attacker, target, facing) and then the hit as a `HealthChanged`. A rejected attack emits nothing.

## Facing

The server holds the facing of each character body, in 16 directions (the sixteen views of the art): 0 is east and the numbers go clockwise on the screen, 4 south, 8 west, 12 north. It is the direction of the last step of a move, and the direction of the target when the character attacks. It is sent in `EntityAppeared` and the state of the zonelayer (so a client that arrives later draws it right), in `EntityMoved` and in `AttackStarted`. `state.FacingOf` works it out with integers, and the client uses the same cuts.

## The client

- **Right mouse on the ground:** works out the way to that point, and sends it in a `MoveTo`. **Right mouse on a character:** an attack when in range; out of range, `MoveTo` the nearest point from which the attack reaches, and the client sends the `Attack` when it is in range. While the target moves, the client sends a new `MoveTo` when it has moved far enough, within the limit of commands for a tick.
- **A, then left mouse on a character:** the attack, with the range shown while A is held; out of range it does what a right mouse does. A hits only the character that is pointed at, never the nearest. There are no keys that move.
- **One hit for each order:** the attack does not repeat by itself; the player clicks again. A loop on the client can be added later without a change of the server.
- **The skill pattern:** a skill of the client has a key, a range, the kind of what it aims at (a character or a point) and the shape that it shows; the normal attack is the first one (it aims at a character, and its shape is the circle of its range). The other skills of the key map are made with the same pattern, later, and are not built now.
- **The attack on the screen:** the client plays the swing of its own character at once, when it sends the `Attack`, and ignores the `AttackStarted` of itself. The other clients play it from the event. Damage and the hit are shown only when the server says (`HealthChanged`).
- **The map** is a file that the server and the client both read, with the walls and the ground, made by the owner; until it comes the client takes the walls from the state of the zone.

## Open

- The path of the map file from the art to the server and the client, and the rule that makes the walls of the tiles from the props and the water of the art.
- The way finder of the server for NPCs and monsters: a precomputed table of ways between regions (HPA\*-like), made again only when the ground changes, with a bound on the work of a tick; it is built with the first monster.
- A ground that changes while it is played: the client updates its map when it is told, and the server tells it the changes (not built).

## The cell, the event of the attack, and the numbers the client is told

- **The cell:** the walls are told in cells of 16 units (4 by 4 to a tile of 64), set by `world.cell_unit`; a body is stopped within 16 units of a wall, and a step is shorter than a cell. The tiles stay the unit of the layout and of the art ([docs/tilemap.md](../../docs/tilemap.md)). The client finds its way on the tiles and checks every step on the cells.
- **The event of the attack:** `AttackStarted` is told for every attack that reaches the action with a target in the zonelayer: a hit in range (`hit`, and `cooldown` because it began the cooldown), and a miss out of range (neither); an attack in the cooldown is not told. The client of the attacker goes on cooldown only when `cooldown` is true, and every client shows the effect of the hit on the target when `hit` is true.
- **The numbers the client is told:** the variables of the configuration that are `Public` (the range and the cooldown of the attack, the size of a tile and of a cell) are in `Welcome`; the world file gives every value ([docs/config.md](../../docs/config.md), [docs/world_file.md](../../docs/world_file.md)).
