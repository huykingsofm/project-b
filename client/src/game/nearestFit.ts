import { Collision } from '../world/collision.js';
import { distance as lengthOfLine, type Point } from '../world/geometry.js';

// FIT_REACH is how far from a clicked point, in units, the nearest place where the body fits is
// looked for.
const FIT_REACH = 192;

// nearestFit is the place nearest to a point where the body fits: the point itself when it does,
// else the nearest of the places around it (the edge of the map, a wall, a tree), found by rings
// of growing size. A point with no place for the body within FIT_REACH is left as it is.
export function nearestFit(collision: Collision, point: Point, radius: number): Point {
  if (collision.freeForBody(point, radius)) return point;
  let best: Point | undefined;
  let bestDistance = Infinity;
  let reach = FIT_REACH;
  for (let ring = 1; ring <= reach; ring++) {
    for (let step = -ring; step <= ring; step++) {
      for (const [dx, dy] of [[step, -ring], [step, ring], [-ring, step], [ring, step]] as const) {
        const candidate = { x: point.x + dx, y: point.y + dy };
        const distance = lengthOfLine(candidate.x - point.x, candidate.y - point.y);
        if (distance >= bestDistance || !collision.freeForBody(candidate, radius)) continue;
        best = candidate;
        bestDistance = distance;
        // a farther ring cannot hold a nearer place once the ring is beyond the distance found
        reach = Math.min(reach, Math.ceil(distance));
      }
    }
  }
  return best ?? point;
}
