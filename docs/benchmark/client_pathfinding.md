# Benchmarks of the way that the client works out

Conventions: [index](index.md). Code: `client/src/game/pathfinding.ts`; run with `cd client && npm run bench` (`bench/pathfinding.bench.ts`, Node, vitest bench). Behavior: [client](../client.md).

## Results

World 1 (400 by 400 cells, the walls are its water; what a static entity blocks is cells of the same grid), a body of radius 24, a speed of 10 units a tick, a point every 64 units; the mean time of one `findPath`.

| Click | Mean, ms |
|---|---|
| a straight line in the open | 0.010 |
| near, round the water | 2.1 |
| from the spawn to the north road, 2,800 units | 6.3 |
| across a river by a bridge | 0.9 |
| from corner to corner, 8,000 units | 36.6 |
| to the middle of the water, which cannot be reached | 0.2 |

On the village with its houses and trees (232 ways of 300 to 1,800 units from a place near the spawn): the shortest way turns 1.63 times by more than 8 degrees and is straight in 95 ways; the way that turns less turns 1.30 times, is straight in the same 95, and is 2.5% longer in all (1.12 of the straight line for each way on average, against 1.09); it takes 2.0 ms for a way on average and 15 ms at the most, against 1.6 and 12.

- The grid of the zone (`world/zoneGrid.ts`) is made once for a zone, as the zone is loaded (`app/zoneReady.ts`, when the character of the player is in it), and not when a way is first asked. It is 21 ms for the table of the largest body that fits at each of the 160,000 places and 24 ms for the pieces of the map of the radius that a way is planned with; 46 ms in all. It is made again, as the zone is prepared again, when what the static entities of the zonelayer block changes.
- A click that needs no search costs microseconds: the straight line, with its points, that the rule of the server walks to its end. One that does is searched once, with no margin from the walls; each stretch of the way is walked with the rule of the server to its end before it is taken, which is most of the time of the long ways.
- A click is one command: the time is one hitch of a frame (16 ms at 60 frames a second) or more for the long and the unreachable ways.
