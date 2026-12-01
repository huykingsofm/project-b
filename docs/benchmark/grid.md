# Benchmarks of the grid

Conventions and how to run: [index](index.md). Behavior: [spatialgrid](../shared.md#spatialgrid) and [finding entities in an area](../entity/entity.md#finding-entities-in-an-area).

## Benchmarks

| Name | Package | Measures |
|---|---|---|
| `BenchmarkMove` | `shared/spatialgrid` | one `Set` that moves a box of 48 units by 10 units, over `n` boxes on a map of 6,400 by 6,400 units with cells of 256 |
| `BenchmarkWithin` | `shared/spatialgrid` | one `Within` of an area of 600 by 600 units, read to its end |
| `BenchmarkClone` | `shared/spatialgrid` | one `Clone` of the grid, which an engine does at the end of every tick |
| `BenchmarkAreaQuery/EntityIDsInArea`, `.../CharacterEntityIDsNear` | `sim/state/zonelayer` | the entities in an area of 600 by 600 units, and the bodies within 300 units of a place, on a zonelayer of `n` characters with an item by each, spread over the map |
| `BenchmarkAreaQuery/walking every entity` | `sim/state/zonelayer` | the same area found by looking at every entity, for comparison |

## Results

`shared/spatialgrid`, per call; none allocates but `Clone` (4 allocations):

| Boxes | Move ns/op | Within ns/op | Clone ns/op | Clone B/op |
|---|---|---|---|---|
| 150 | 68.6 | 215 | 3,330 | 12,416 |
| 500 | 71.9 | 821 | 8,370 | 34,816 |
| 2,000 | 106.9 | 4,040 | 20,860 | 107,777 |

A zonelayer (`n` characters and `n` items):

| Characters | EntityIDsInArea ns/op | CharacterEntityIDsNear ns/op | Walking every entity ns/op |
|---|---|---|---|
| 150 | 392 | 486 | 4,089 |
| 500 | 1,649 | 2,064 | 17,889 |
| 2,000 | 7,905 | 9,987 | 80,326 |

## Reading

- **The grid is 10 times faster than looking at every entity** for the area of an attack or a bot, at 150 characters and more: 0.4 µs against 4.1 µs, and the gap grows with the number of entities. A hundred bots that look every 4 ticks cost 25 queries a tick, 10 µs, where a walk costs 100 µs.
- **What it costs the other methods:** each entity added or removed takes 0.3 to 0.5 µs more (`AddCharacterEntity` and its removal 533 to 1,070 ns, an item 286 to 482 ns, one allocation more for each), a step of a move 31 ns more (`MoveEntityAlong` 117 to 148 ns), the clone of a zonelayer of 150 characters and 150 items 9 µs more (37.5 to 46.7 µs), and reading it from bytes 97 µs more (174 to 271 µs), because the grid is made again from the entities. 9 µs is 0.02 percent of a tick of 45 ms.
- **The clone is four allocations,** since the lists of the cells are copied into one array: the cost is the bytes, about 40 ns for each box.
- **A cell of 256 units** (16 cells of the map) holds about 2 bodies of 48 units in a crowd of 150 on a 6,400 map; a smaller cell would file a body of 48 under up to 4 cells more often.
