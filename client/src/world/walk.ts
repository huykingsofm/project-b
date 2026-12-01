import { type Collision } from './collision.js';
import { pointAlong, stretchLength, type Point } from './geometry.js';

// A walk is a body going through a list of points, one tick at a time: the rule of the server
// (tilemap.Walk and StepWalk in Go) in TypeScript, tested against the walks that Go makes. A tick
// takes the body as far as its speed goes along the line from where it began the stretch to the
// next point; at a point, what is left of the speed goes on along the next stretch in the same
// tick. A step that a corner is in the way of slides along it (Collision.go); a step that cannot go
// at all ends the walk.

export interface Walk {
  // the points to go through, the last one is where the walk ends
  readonly points: readonly Point[];
  // the index of the point that the body is going to
  readonly next: number;
  // the stretch to the point: where the body began it, and how far it has gone along it
  readonly began: Point;
  readonly traveled: number;
  readonly begun: boolean;
}

export interface WalkStep {
  walk: Walk;
  // the positions that the body went through in the tick: one for each point it reached, and the
  // one it is at the end; none when it went nowhere
  path: Point[];
  // left is how much of the speed of the tick was not used, which is what goes on along the next
  // stretch when the walk ended on its last point
  left: number;
}

export function newWalk(points: readonly Point[]): Walk {
  return { points, next: 0, began: { x: 0, y: 0 }, traveled: 0, begun: false };
}

// walkDone says whether no point is left to go to: the body was at the last one, or a step was
// blocked.
export function walkDone(walk: Walk): boolean {
  return walk.next >= walk.points.length;
}

// stepsOf is how far a body goes in a tick: its speed, never as far as a cell, which is what the
// rule of the walls needs. A cell is as many units as the server says.
export function stepsOf(speed: number, cell: number): number {
  return Math.min(speed, cell - 1);
}

// stepWalk is one tick of a walk, for a body of the radius at a position. The tick has `budget`
// units to go, which is the speed of the body unless the tick is the one that a walk began in the
// middle of.
export function stepWalk(
  collision: Collision,
  walk: Walk,
  at: Point,
  speed: number,
  radius: number,
  budget: number = stepsOf(speed, collision.cell),
): WalkStep {
  let { next, began, traveled, begun } = walk;
  const path: Point[] = [];
  let left = budget;
  let position = at;
  while (left > 0) {
    while (next < walk.points.length && same(position, walk.points[next] as Point)) {
      next++;
      begun = false;
    }
    if (next >= walk.points.length) break;
    const target = walk.points[next] as Point;
    if (!begun) {
      began = position;
      traveled = 0;
      begun = true;
    }
    const length = stretchLength(began, target);
    const reach = traveled + left;
    let step = pointAlong(began, target, reach);
    let used = left;
    if (length <= reach) {
      step = target;
      used = Math.max(length - traveled, 0);
    }
    const went = collision.go(position, step, radius);
    if (!went.moved) {
      next = walk.points.length;
      break;
    }
    position = went.at;
    path.push(position);
    if (!same(position, target)) {
      // a step that slid went less than the speed: the stretch begins again from where the body is
      if (same(position, step)) traveled = reach;
      else begun = false;
      break;
    }
    next++;
    begun = false;
    left -= used;
  }
  return { walk: { points: walk.points, next, began, traveled, begun }, path, left };
}

export interface WalkEnd {
  // reached says whether the body ends on the last point
  reached: boolean;
  // first is how much of its speed the body has in the tick that it reached the last point in, for
  // a walk that goes on from there: all of it when it reached the point at the end of a tick
  first: number;
  // ticks is how many ticks the walk took
  ticks: number;
}

// walkThrough is the end of a walk through the points from a position, whose first tick has
// `first` units to go. It stops when the body is at the last point or a step is blocked.
export function walkThrough(
  collision: Collision,
  from: Point,
  points: readonly Point[],
  radius: number,
  speed: number,
  first: number = stepsOf(speed, collision.cell),
): WalkEnd {
  let walk = newWalk(points);
  let at = from;
  let budget = first;
  const last = points[points.length - 1] ?? from;
  for (let ticks = 1; ; ticks++) {
    const step = stepWalk(collision, walk, at, speed, radius, budget);
    budget = stepsOf(speed, collision.cell);
    walk = step.walk;
    at = step.path[step.path.length - 1] ?? at;
    if (walkDone(walk) || step.path.length === 0) {
      const reached = same(at, last);
      return { reached, first: step.left > 0 ? step.left : stepsOf(speed, collision.cell), ticks };
    }
  }
}

function same(a: Point, b: Point): boolean {
  return a.x === b.x && a.y === b.y;
}
