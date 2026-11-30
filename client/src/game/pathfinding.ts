import { Collision, type Point } from '../world/collision.js';
import type { ZoneModel } from '../world/model.js';
import { stepsOf, walkThrough } from '../world/walk.js';
import { ZoneGrid } from '../world/zoneGrid.js';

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
  const { maxPoints, spacing = WAYPOINT_SPACING } = options;
  const collision = new Collision(zone);
  const to = nearestFit(collision, target, radius);
  if (from.x === to.x && from.y === to.y) return [];
  const body = { radius, speed };
  const direct = [...waypointsOn(from, to, spacing), to];
  if (walksTo(collision, from, direct, body, stepsOf(speed, zone.cellUnit)) !== undefined) {
    return direct.length <= maxPoints ? direct : [to];
  }
  const way = placesOfWay(zone, collision, from, to, radius, true);
  if (way.places.length === 0) return [];
  // the point itself is a candidate like the places of the way, so that a stretch goes straight to
  // it when it sees it, and the way does not go to a place and a few units back to the point
  const candidates = way.places.filter((c) => c.x !== from.x || c.y !== from.y);
  if (way.reachesGoal) candidates.push(to);
  let every = spacing;
  for (;;) {
    const points = stretchesOf(collision, from, candidates, body, every);
    if (points.length <= maxPoints || every > 1 << 20) return points.slice(0, maxPoints);
    every *= 2;
  }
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
// rule walks to its end, with the points between put on the stretch. The speed that is left of a
// tick at the end of a stretch is the speed the next stretch begins with, since the server goes on
// along it in the same tick.
function stretchesOf(collision: Collision, from: Point, candidates: Point[], body: Body, spacing: number): Point[] {
  const points: Point[] = [];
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
    points.push(...stretch);
    // a stretch that is taken with no sign that it is walked goes on with a whole tick
    first = bestFirst ?? walkThrough(collision, at, stretch, body.radius, body.speed, first).first;
    turns++;
    at = next;
    index = best + 1;
  }
  return points;
}

// FIT_REACH is how far from a clicked point, in units, the nearest place where the body fits is
// looked for.
const FIT_REACH = 192;

// nearestFit is the place nearest to a point where the body fits: the point itself when it does,
// else the nearest of the places around it (the edge of the map, a wall, a tree), found by rings
// of growing size. A point with no place for the body within FIT_REACH is left as it is.
function nearestFit(collision: Collision, point: Point, radius: number): Point {
  if (collision.freeForBody(point, radius)) return point;
  let best: Point | undefined;
  let bestDistance = Infinity;
  let reach = FIT_REACH;
  for (let ring = 1; ring <= reach; ring++) {
    for (let step = -ring; step <= ring; step++) {
      for (const [dx, dy] of [[step, -ring], [step, ring], [-ring, step], [ring, step]] as const) {
        const candidate = { x: point.x + dx, y: point.y + dy };
        const distance = Math.hypot(candidate.x - point.x, candidate.y - point.y);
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

// LOOKAHEAD is how many places beyond the farthest that a stretch sees are looked at for one that it
// sees as well: a wall can be in the way of the next few places and not of the ones after.
const LOOKAHEAD = 12;

interface Way {
  // places are the places to go through, in order, the first not where the character is
  places: Point[];
  // reachesGoal says whether the last of them is one that the point itself can be reached from
  reachesGoal: boolean;
}

// placesOfWay is A* on the places of the grid of the cells: the places are the multiples of a cell
// (what the server's walls are told in), and a body fits at a position by the multiple of a cell
// that it is nearest, so the grid has every way that a body can go ([ZoneGrid]: where a body of a
// radius fits, and the piece of the map that each place is in). A place is on the way when a body
// of the radius fits at it, and a step to the place beside it is made when the two fit (and, across
// a corner, the two places at the corner as well). The way starts from a place near `from` that the
// body sees in a straight line, and ends at a place near `to` that sees it. Only when the places
// near `to` are in a piece of the map that no place near `from` is in is there no way to them: it
// is then empty, or, when `partial`, the way to the places nearest to `to` among those that can be
// reached. It is empty as well when the body is already as near as it can get.
function placesOfWay(
  zone: ZoneModel,
  collision: Collision,
  from: Point,
  to: Point,
  radius: number,
  partial: boolean,
): Way {
  const grid = ZoneGrid.of(zone);
  const cell = grid.cell;
  // the lengths of a step to the place beside another, and to the one across a corner, in units
  const stepCost = cell;
  const diagonalCost = Math.SQRT2 * cell;
  const columns = grid.columns;
  const index = (i: number, j: number): number => j * columns + i;
  const fits = (i: number, j: number): boolean => grid.fits(i, j, radius);
  const near = (point: Point, sees: (place: Point) => boolean): number[] => {
    const found: number[] = [];
    const i0 = Math.floor(point.x / cell);
    const j0 = Math.floor(point.y / cell);
    for (let j = j0 - 1; j <= j0 + 2; j++) {
      for (let i = i0 - 1; i <= i0 + 2; i++) {
        if (fits(i, j) && sees({ x: i * cell, y: j * cell })) found.push(index(i, j));
      }
    }
    return found;
  };
  const sources = near(from, (place) => collision.sees(from, place, radius));
  const pieces = new Set(sources.map((at) => grid.piece(at % columns, Math.floor(at / columns), radius)));
  const reachable = near(to, (place) => collision.sees(place, to, radius)).filter((at) =>
    pieces.has(grid.piece(at % columns, Math.floor(at / columns), radius)),
  );
  const reachesGoal = reachable.length > 0;
  // when the point cannot be reached, the way goes to the places that are as near to it as any
  // that can be reached, and ends at the first of them that A* comes to
  const goals = new Set(reachesGoal ? reachable : partial ? grid.nearest(pieces, radius, to) : []);
  if (sources.length === 0 || goals.size === 0) return { places: [], reachesGoal: false };
  const cost = new Float64Array(columns * grid.rows).fill(Infinity);
  const parent = new Int32Array(columns * grid.rows).fill(-1);
  const closed = new Uint8Array(columns * grid.rows);
  const queue = new MinQueue();
  const estimate = (at: number): number => {
    const dx = Math.abs((at % columns) * cell - to.x);
    const dy = Math.abs(Math.floor(at / columns) * cell - to.y);
    return Math.max(dx, dy) + (diagonalCost / stepCost - 1) * Math.min(dx, dy);
  };
  for (const source of sources) {
    cost[source] = Math.hypot((source % columns) * cell - from.x, Math.floor(source / columns) * cell - from.y);
    queue.push(source, (cost[source] ?? 0) + estimate(source));
  }
  let end = -1;
  while (queue.size > 0) {
    const current = queue.pop();
    if (closed[current] === 1) continue;
    closed[current] = 1;
    if (goals.has(current)) {
      end = current;
      break;
    }
    const i = current % columns;
    const j = Math.floor(current / columns);
    for (let dj = -1; dj <= 1; dj++) {
      for (let di = -1; di <= 1; di++) {
        if (di === 0 && dj === 0) continue;
        const a = i + di;
        const b = j + dj;
        if (!fits(a, b) || closed[index(a, b)] === 1) continue;
        if (di !== 0 && dj !== 0 && !(fits(i + di, j) && fits(i, j + dj))) continue;
        const through = (cost[current] ?? 0) + (di !== 0 && dj !== 0 ? diagonalCost : stepCost);
        const next = index(a, b);
        if (through < (cost[next] ?? Infinity)) {
          cost[next] = through;
          parent[next] = current;
          queue.push(next, through + estimate(next));
        }
      }
    }
  }
  if (end < 0) return { places: [], reachesGoal: false };
  const places: Point[] = [];
  for (let at = end; at >= 0; at = parent[at] ?? -1) {
    places.push({ x: (at % columns) * cell, y: Math.floor(at / columns) * cell });
  }
  places.reverse();
  // the way that goes nowhere nearer than where the character is, is no way
  const lastPlace = places[places.length - 1] as Point;
  if (!reachesGoal && Math.hypot(lastPlace.x - to.x, lastPlace.y - to.y) >= Math.hypot(from.x - to.x, from.y - to.y) - 1) {
    return { places: [], reachesGoal: false };
  }
  return { places, reachesGoal };
}

// MinQueue is the places waiting to be looked at, the one with the least estimate first.
class MinQueue {
  private readonly items: Array<{ index: number; estimate: number }> = [];

  get size(): number {
    return this.items.length;
  }

  push(index: number, estimate: number): void {
    const items = this.items;
    items.push({ index, estimate });
    let child = items.length - 1;
    while (child > 0) {
      const parent = (child - 1) >> 1;
      const a = items[child];
      const b = items[parent];
      if (a === undefined || b === undefined || !this.before(a, b)) break;
      items[child] = b;
      items[parent] = a;
      child = parent;
    }
  }

  pop(): number {
    const items = this.items;
    const top = items[0];
    const last = items.pop();
    if (top === undefined || last === undefined) return -1;
    if (items.length > 0) {
      items[0] = last;
      let parent = 0;
      for (;;) {
        const left = parent * 2 + 1;
        const right = left + 1;
        let least = parent;
        const l = items[left];
        const r = items[right];
        const p = items[least];
        if (l !== undefined && p !== undefined && this.before(l, p)) least = left;
        const q = items[least];
        if (r !== undefined && q !== undefined && this.before(r, q)) least = right;
        if (least === parent) break;
        const a = items[parent];
        const b = items[least];
        if (a === undefined || b === undefined) break;
        items[parent] = b;
        items[least] = a;
        parent = least;
      }
    }
    return top.index;
  }

  private before(a: { index: number; estimate: number }, b: { index: number; estimate: number }): boolean {
    return a.estimate !== b.estimate ? a.estimate < b.estimate : a.index < b.index;
  }
}

// waypointsOn are the points that are put between two points of a way, one every `spacing` units
// or farther apart, the stretch cut into equal pieces; the points themselves are not in it.
export function waypointsOn(from: Point, to: Point, spacing: number): Point[] {
  if (spacing <= 0) return [];
  const count = Math.floor(Math.hypot(to.x - from.x, to.y - from.y) / spacing);
  const out: Point[] = [];
  for (let k = 1; k <= count; k++) {
    const share = k / (count + 1);
    out.push({
      x: Math.round(from.x + (to.x - from.x) * share),
      y: Math.round(from.y + (to.y - from.y) * share),
    });
  }
  return out;
}
