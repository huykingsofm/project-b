import type { Collision } from '../../src/world/collision.js';
import { newWalk, stepWalk, walkDone } from '../../src/world/walk.js';
import type { Point } from '../../src/world/geometry.js';

// simulate is what the client works out that the server does with a move: from the position the
// character has when the command reaches it, a tick of `speed` units along the points, and it
// ends at the last point or where a step is blocked. It returns the position after each tick.
export function simulate(collision: Collision, start: Point, points: readonly Point[], speed: number, radius: number): Point[] {
  const ticks: Point[] = [];
  let walk = newWalk(points);
  let at = start;
  for (;;) {
    const step = stepWalk(collision, walk, at, speed, radius);
    const end = step.path[step.path.length - 1];
    if (end === undefined) return ticks;
    ticks.push(end);
    walk = step.walk;
    at = end;
    if (walkDone(walk)) return ticks;
  }
}
