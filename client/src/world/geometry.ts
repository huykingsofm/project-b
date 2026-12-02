// Point is a position on the ground, or a distance, in units.
export interface Point {
  x: number;
  y: number;
}

// pointAlong is the position at the distance, in units, from a position along the line to a point:
// the nearest whole position on the line, and the point itself when the distance reaches it.
// Integers only, as in the server, which takes each position from the start of its line.
export function pointAlong(from: Point, toward: Point, distance: number): Point {
  const dx = toward.x - from.x;
  const dy = toward.y - from.y;
  const length = stretchLength(from, toward);
  if (length <= distance) return toward;
  return {
    x: from.x + roundDiv(dx * distance, length),
    y: from.y + roundDiv(dy * distance, length),
  };
}

// stretchLength is the length of the line from a position to a point, in whole units (rounded
// down), which pointAlong compares a distance with.
export function stretchLength(from: Point, toward: Point): number {
  const dx = toward.x - from.x;
  const dy = toward.y - from.y;
  return isqrt(dx * dx + dy * dy);
}

function isqrt(n: number): number {
  let root = Math.floor(Math.sqrt(n));
  while (root * root > n) root--;
  while ((root + 1) * (root + 1) <= n) root++;
  return root;
}

// roundDiv divides and rounds to the nearest whole number, halves away from zero.
function roundDiv(a: number, b: number): number {
  const half = Math.floor(b / 2);
  return a < 0 ? -Math.trunc((-a + half) / b) : Math.trunc((a + half) / b);
}

// distance is the length of the line (dx, dy), by the square root of the sum of the squares, which
// is exact to the last bit on every machine; Math.hypot is not, so the way that the client works out
// is the way that the server works out (server/game/sim/tilemap, path.go).
export function distance(dx: number, dy: number): number {
  return Math.sqrt(dx * dx + dy * dy);
}

// roundHalfUp is the nearest whole number, halves up, which is what both the client and the server
// round the points of a way by (Math.round and math.Round differ for the halves below zero).
export function roundHalfUp(value: number): number {
  return Math.floor(value + 0.5);
}
