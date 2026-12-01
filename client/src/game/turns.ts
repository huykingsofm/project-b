import { distance, roundHalfUp, type Point } from '../world/geometry.js';

// mergeTurns makes a way turn less. A way round an obstacle goes to one corner of it and then to the
// next, which are two turns; where the lines of the stretch before and the stretch after cross a little
// farther out, one point there makes it one turn, and the way is longer by the corner that it cuts off.
// Two turns are made one when the way that comes of it is walked by the server (`walks`) and is not
// longer than `maxLength` in all. The end of the way stays where it is.
export function mergeTurns(
  from: Point,
  corners: readonly Point[],
  maxLength: number,
  walks: (corners: Point[]) => boolean,
): Point[] {
  let way = corners.map((p) => ({ x: p.x, y: p.y }));
  let i = 0;
  while (i + 2 < way.length) {
    const a = i === 0 ? from : (way[i - 1] as Point);
    const apex = crossing(a, way[i] as Point, way[i + 1] as Point, way[i + 2] as Point);
    if (apex !== undefined) {
      const merged = [...way.slice(0, i), apex, ...way.slice(i + 2)];
      if (lengthOf(from, merged) <= maxLength && walks(merged)) {
        way = merged;
        i = Math.max(0, i - 1);
        continue;
      }
    }
    i++;
  }
  return way;
}

// crossing is the point where the line a to b and the line c to d cross, when it is on the far side of
// b along the first and on the near side of c along the second: where the way that goes a, b, c, d
// would go if it turned once.
function crossing(a: Point, b: Point, c: Point, d: Point): Point | undefined {
  const rx = b.x - a.x;
  const ry = b.y - a.y;
  const sx = d.x - c.x;
  const sy = d.y - c.y;
  const denominator = rx * sy - ry * sx;
  if (Math.abs(denominator) < 1e-6 * distance(rx, ry) * distance(sx, sy)) return undefined; // parallel
  const cax = c.x - a.x;
  const cay = c.y - a.y;
  const t = (cax * sy - cay * sx) / denominator;
  const u = (cax * ry - cay * rx) / denominator;
  if (t < 1 || u > 0) return undefined;
  return { x: roundHalfUp(a.x + t * rx), y: roundHalfUp(a.y + t * ry) };
}

// lengthOf is how long a way is, from a position through its points.
export function lengthOf(from: Point, points: readonly Point[]): number {
  let length = 0;
  let at = from;
  for (const p of points) {
    length += distance(p.x - at.x, p.y - at.y);
    at = p;
  }
  return length;
}
