import { distance, roundHalfUp, type Point } from '../world/geometry.js';

// waypointsOn are the points that are put between two points of a way, one every `spacing` units
// or farther apart, the stretch cut into equal pieces; the points themselves are not in it.
export function waypointsOn(from: Point, to: Point, spacing: number): Point[] {
  if (spacing <= 0) return [];
  const count = Math.floor(distance(to.x - from.x, to.y - from.y) / spacing);
  const out: Point[] = [];
  for (let k = 1; k <= count; k++) {
    const share = k / (count + 1);
    out.push({
      x: roundHalfUp(from.x + (to.x - from.x) * share),
      y: roundHalfUp(from.y + (to.y - from.y) * share),
    });
  }
  return out;
}
