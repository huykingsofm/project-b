import type { Motion } from './model.js';
import type { Point } from './geometry.js';

// motionAt is where an entity is a share k of the way (0 to 1) through its motion of a tick: it goes
// along the positions at one speed, so a step that went round a point is as fast as a straight one.
export function motionAt(motion: Motion, k: number): Point {
  const points = motion.points;
  const first = points[0];
  const last = points[points.length - 1];
  if (first === undefined || last === undefined) return { x: 0, y: 0 };
  if (k <= 0) return first;
  if (k >= 1) return last;
  let length = 0;
  for (let i = 1; i < points.length; i++) {
    length += distance(points[i - 1] as Point, points[i] as Point);
  }
  let left = length * k;
  for (let i = 1; i < points.length; i++) {
    const from = points[i - 1] as Point;
    const to = points[i] as Point;
    const part = distance(from, to);
    if (left <= part) {
      const share = part === 0 ? 0 : left / part;
      return { x: from.x + (to.x - from.x) * share, y: from.y + (to.y - from.y) * share };
    }
    left -= part;
  }
  return last;
}

function distance(a: Point, b: Point): number {
  return Math.hypot(b.x - a.x, b.y - a.y);
}
