# Benchmarks of the way that the client works out

Conventions: [index](index.md). Code: `client/src/game/pathfinding.ts`; run with `cd client && npm run bench` (`bench/pathfinding.bench.ts`, Node, vitest bench). Behavior: [client](../client.md).

## Results

The map of Thanh Khe (400 by 400 cells), a body of radius 24, a speed of 10, a point every 64 units; the mean time of one `findPath`.

| Click | Mean, ms |
|---|---|
| a straight line in the open | 0.010 |
| near, round a few trees | 0.023 |
| from the spawn to the north gate, 5,000 units | 13.8 |
| across the river by a bridge | 0.014 |
| from corner to corner, 8,000 units | 14.0 |
| to the middle of a lake, which cannot be reached | 10.9 |

- The grid of the zone (`world/zoneGrid.ts`) is made once for a zone, as the zone is loaded (`app/zoneReady.ts`, when the character of the player is in it), and not when a way is first asked. It is 125 ms for the table of the largest body that fits at each of the 160,000 places and 25 to 30 ms for the pieces of the map of the radius that a way is planned with; 154 ms in all, and the first way after it takes 6 ms.
- A click that needs no search costs microseconds: the straight line, with its points, that the rule of the server walks to its end. One that does is searched once, with no margin from the walls; each stretch of the way is walked with the rule of the server to its end before it is taken, which is most of the time of the long ways.
- A click is one command: the time is one hitch of a frame (16 ms at 60 frames a second) or more for the long and the unreachable ways.
