import { Collision } from '../world/collision.js';
import type { Point } from '../world/geometry.js';
import type { ZoneModel } from '../world/model.js';
import { stepsOf, walkThrough } from '../world/walk.js';
import { MAX_DETOUR, placesOfWay } from './astar.js';
import { nearestFit } from './nearestFit.js';
import { lengthOf, mergeTurns } from './turns.js';
import { waypointsOn } from './waypoints.js';

// The way that the client works out for the character: the server finds no way, it steps straight
// toward each point that the client sends. The way is A* on the places that are a cell apart, the
// grain that the server's walls are told at, then the points that are not needed are left out: from
// each point the next is the farthest of the way that the body sees in a straight line and that the
// server's own rule walks, with the points that are put on the stretch, to its end (see findPath).

// TURNS_MAX is how many points the way itself has at most, before the points between them are put
// on it.
const TURNS_MAX = 128;

// WAYPOINT_SPACING is how far apart the points that the game sends are on the stretches of a way, in
// units. A character that begins a few steps off the way is back on it at the first point, and the
// offset does not go on along a long stretch.
export const WAYPOINT_SPACING = 64;

// FindOptions are what a way is worked out with, besides the places: `maxPoints` is how many points
// the server takes in a move (it tells it in Welcome), and `spacing` how far apart the points that
// are put on a stretch are, in units (none for 0).
export interface FindOptions {
  maxPoints: number;
  spacing?: number;
  // turnCost and maxDetour are how the search of the way weighs a turn (see WayOptions): by default a way
  // that turns less is taken, if it is not more than a fifth longer
  turnCost?: number;
  maxDetour?: number;
}

// findPath returns the points to go through from a position to a point, the last of which is where
// the move ends: the point itself when it can be stood on and reached, else the reachable place
// nearest to it. It returns no point when the body is already as near as it can get. The way goes
// as near to the walls as the body fits, and each of its stretches is one that the rule of the
// server walks to its end, from where the character is at that point of its tick, with a point
// every `spacing` units put on it (and farther apart when the way would pass `maxPoints`).
export function findPath(
  zone: ZoneModel,
  from: Point,
  target: Point,
  radius: number,
  speed: number,
  options: FindOptions,
): Point[] {
  const { maxPoints, spacing = WAYPOINT_SPACING, turnCost, maxDetour } = options;
  const collision = new Collision(zone);
  const to = nearestFit(collision, target, radius);
  if (from.x === to.x && from.y === to.y) return [];
  const body = { radius, speed };
  const direct = [...waypointsOn(from, to, spacing), to];
  if (walksTo(collision, from, direct, body, stepsOf(speed, zone.cellUnit)) !== undefined) {
    return direct.length <= maxPoints ? direct : [to];
  }
  const way = placesOfWay(zone, collision, from, to, radius, true, {
    ...(turnCost === undefined ? {} : { turnCost }),
    ...(maxDetour === undefined ? {} : { maxDetour }),
  });
  if (way.places.length === 0) return [];
  // the point itself is a candidate like the places of the way, so that a stretch goes straight to
  // it when it sees it, and the way does not go to a place and a few units back to the point
  const candidates = way.places.filter((c) => c.x !== from.x || c.y !== from.y);
  if (way.reachesGoal) candidates.push(to);
  let every = spacing;
  const first = stepsOf(speed, zone.cellUnit);
  for (;;) {
    const corners = stretchesOf(collision, from, candidates, body, every);
    // the shortest of the ways turns where it must, at the corners of what is in the way; a way that
    // turns once where it would turn twice is longer, and is taken when it is not by more than a fifth
    const detour = maxDetour ?? MAX_DETOUR;
    const turned = detour > 1 && corners.length > 2
      ? mergeTurns(from, corners, detour * lengthOf(from, corners), (merged) =>
        walksTo(collision, from, expand(from, merged, every), body, first) !== undefined)
      : corners;
    const points = expand(from, turned, every);
    if (points.length <= maxPoints || every > 1 << 20) return points.slice(0, maxPoints);
    every *= 2;
  }
}

// expand puts the points of the stretches, one every `spacing` units, between the corners of a way.
function expand(from: Point, corners: readonly Point[], spacing: number): Point[] {
  const points: Point[] = [];
  let at = from;
  for (const corner of corners) {
    points.push(...waypointsOn(at, corner, spacing), corner);
    at = corner;
  }
  return points;
}

interface Body {
  radius: number;
  speed: number;
}

// walksTo is how much of its speed a body has left in the tick that it reaches the last of the
// points at, walking them from a position with `first` units to go in the first tick, and
// undefined when it does not reach it.
function walksTo(collision: Collision, from: Point, points: Point[], body: Body, first: number): number | undefined {
  const end = walkThrough(collision, from, points, body.radius, body.speed, first);
  return end.reached ? end.first : undefined;
}

// stretchesOf takes the places of a way and leaves out the ones that are not needed: from each
// point the next is the farthest place that the body sees in a straight line and that the server's
// rule walks to its end (with the points between put on the stretch for that); it returns the corners. The speed that is left of a
// tick at the end of a stretch is the speed the next stretch begins with, since the server goes on
// along it in the same tick.
function stretchesOf(collision: Collision, from: Point, candidates: Point[], body: Body, spacing: number): Point[] {
  const corners: Point[] = [];
  let turns = 0;
  let at = from;
  let first = stepsOf(body.speed, collision.cell);
  let index = 0;
  while (index < candidates.length && turns < TURNS_MAX) {
    let best = index;
    let bestFirst: number | undefined;
    for (let i = index; i < candidates.length; i++) {
      const candidate = candidates[i];
      if (candidate === undefined) continue;
      const left = collision.sees(at, candidate, body.radius)
        ? walksTo(collision, at, [...waypointsOn(at, candidate, spacing), candidate], body, first)
        : undefined;
      if (left !== undefined) {
        best = i;
        bestFirst = left;
      } else if (i > best + LOOKAHEAD) break;
    }
    const next = candidates[best];
    if (next === undefined) break;
    const stretch = [...waypointsOn(at, next, spacing), next];
    corners.push(next);
    // a stretch that is taken with no sign that it is walked goes on with a whole tick
    first = bestFirst ?? walkThrough(collision, at, stretch, body.radius, body.speed, first).first;
    turns++;
    at = next;
    index = best + 1;
  }
  return corners;
}

// LOOKAHEAD is how many places beyond the farthest that a stretch sees are looked at for one that it
// sees as well: a wall can be in the way of the next few places and not of the ones after.
const LOOKAHEAD = 12;

