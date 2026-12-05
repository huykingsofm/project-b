import type { Point } from '../world/geometry.js';
import type { Flight } from '../world/model.js';

// The rule of the server for how a projectile flies, which the client follows to the unit: it starts
// startUnits from the origin on the line toward a point, flies the units of a tick at each tick, and
// stops at rangeUnits. The vectors that Go writes check it (test/flightVectors.test.ts).

// pointAlong is the position `distance` units from `from` on the line toward `toward`, each
// coordinate rounded to the nearest unit with a half rounded up: `from` itself when the two are the
// same. It is state.PointAlong of the server, worked out the same way.
export function pointAlong(from: Point, toward: Point, distance: number): Point {
  const deltaX = toward.x - from.x;
  const deltaY = toward.y - from.y;
  const length = Math.sqrt(deltaX * deltaX + deltaY * deltaY);
  if (length === 0) return { x: from.x, y: from.y };
  return {
    x: from.x + Math.floor((deltaX * distance) / length + 0.5),
    y: from.y + Math.floor((deltaY * distance) / length + 0.5),
  };
}

// unitsPerTickOf is how many units a thing that goes `perSecond` units a second goes in a tick of
// `tickMs`, rounded with a half up: state.RoundedPerTick of the server (a tick of 0 is a second).
export function unitsPerTickOf(perSecond: number, tickMs: number): number {
  if (perSecond <= 0) return 0;
  const length = tickMs === 0 ? 1000 : tickMs;
  return Math.floor((perSecond * length + 500) / 1000);
}

// flightDistanceAt is how far from the origin the projectile is `ticks` whole ticks after it was
// thrown, in a zonelayer of ticks of `tickMs`: never past the end of its range.
export function flightDistanceAt(flight: Flight, ticks: number, tickMs: number): number {
  const left = Math.max(flight.rangeUnits - flight.startUnits, 0);
  return flight.startUnits + Math.min(Math.max(ticks, 0) * unitsPerTickOf(flight.speedPerSecond, tickMs), left);
}

// flightSpent says whether the projectile has reached the end of its range `ticks` ticks after it
// was thrown, when the server takes it out.
export function flightSpent(flight: Flight, ticks: number, tickMs: number): boolean {
  return flightDistanceAt(flight, ticks, tickMs) >= flight.rangeUnits;
}

// flightPointAt is where the projectile is `ticks` ticks after it was thrown, a tick with a fraction
// being between the two whole ticks around it, for it to be drawn smoothly.
export function flightPointAt(flight: Flight, ticks: number, tickMs: number): Point {
  const whole = Math.floor(Math.max(ticks, 0));
  const a = pointAlong(flight.origin, flight.toward, flightDistanceAt(flight, whole, tickMs));
  const b = pointAlong(flight.origin, flight.toward, flightDistanceAt(flight, whole + 1, tickMs));
  const share = Math.max(ticks, 0) - whole;
  return { x: a.x + (b.x - a.x) * share, y: a.y + (b.y - a.y) * share };
}
