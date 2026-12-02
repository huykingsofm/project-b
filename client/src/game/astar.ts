import type { Collision } from '../world/collision.js';
import { distance, type Point } from '../world/geometry.js';
import type { ZoneModel } from '../world/model.js';
import { ZoneGrid } from '../world/zoneGrid.js';

// Way is the places that A* found, and whether the point itself can be reached from the last.
export interface Way {
  // places are the places to go through, in order, the first not where the character is
  places: Point[];
  // reachesGoal says whether the last of them is one that the point itself can be reached from
  reachesGoal: boolean;
}

// WayOptions are what the search of a way may be told besides the places: how much a turn of 45 degrees
// costs it, in units (by default TURN_CELLS cells), and how much longer than the shortest way it may be.
export interface WayOptions {
  turnCost?: number;
  maxDetour?: number;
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
export function placesOfWay(
  zone: ZoneModel,
  collision: Collision,
  from: Point,
  to: Point,
  radius: number,
  partial: boolean,
  options: WayOptions = {},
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
  const startCost = (source: number): number =>
    distance((source % columns) * cell - from.x, Math.floor(source / columns) * cell - from.y);
  const estimate = (at: number): number => {
    const dx = Math.abs((at % columns) * cell - to.x);
    const dy = Math.abs(Math.floor(at / columns) * cell - to.y);
    return Math.max(dx, dy) + (diagonalCost / stepCost - 1) * Math.min(dx, dy);
  };
  // search is A* with `turnCost` units added for each 45 degrees that the way turns at a place, so that
  // of the ways that are about as long it takes the one that turns least; with 0 it is the shortest.
  // The turn is looked at from the step that came to the place with the least cost, which makes it a
  // heuristic and not a search of every way of coming to a place, and is enough to straighten a way.
  const search = (turnCost: number): Point[] | undefined => {
    const cost = new Float64Array(columns * grid.rows).fill(Infinity);
    const parent = new Int32Array(columns * grid.rows).fill(-1);
    const came = new Int8Array(columns * grid.rows).fill(-1);
    const closed = new Uint8Array(columns * grid.rows);
    const queue = new MinQueue();
    for (const source of sources) {
      cost[source] = startCost(source);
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
          const direction = DIRECTIONS[(dj + 1) * 3 + di + 1] ?? 0;
          const before = came[current] ?? -1;
          const turn = before < 0 ? 0 : turnSteps(before, direction);
          const through =
            (cost[current] ?? 0) + (di !== 0 && dj !== 0 ? diagonalCost : stepCost) + turn * turnCost;
          const next = index(a, b);
          if (through < (cost[next] ?? Infinity)) {
            cost[next] = through;
            parent[next] = current;
            came[next] = direction;
            queue.push(next, through + estimate(next));
          }
        }
      }
    }
    if (end < 0) return undefined;
    const found: Point[] = [];
    for (let at = end; at >= 0; at = parent[at] ?? -1) {
      found.push({ x: (at % columns) * cell, y: Math.floor(at / columns) * cell });
    }
    return found.reverse();
  };
  const turnCost = options.turnCost ?? TURN_CELLS * cell;
  const maxDetour = options.maxDetour ?? MAX_DETOUR;
  let places = search(turnCost);
  if (places === undefined) return { places: [], reachesGoal: false };
  // a way that turns less may be longer, but not by more than `maxDetour` of the shortest: when it is
  // longer than that of a straight line, the shortest way is looked for too, to tell
  if (turnCost > 0 && lengthOf(from, places) > maxDetour * distance(to.x - from.x, to.y - from.y)) {
    const shortest = search(0);
    if (shortest !== undefined && lengthOf(from, places) > maxDetour * lengthOf(from, shortest)) places = shortest;
  }
  // the way that goes nowhere nearer than where the character is, is no way
  const lastPlace = places[places.length - 1] as Point;
  if (!reachesGoal && distance(lastPlace.x - to.x, lastPlace.y - to.y) >= distance(from.x - to.x, from.y - to.y) - 1) {
    return { places: [], reachesGoal: false };
  }
  return { places, reachesGoal };
}

// DIRECTIONS is the number, 0 to 7 round the circle by 45 degrees, of a step (di, dj) of the grid, by
// (dj + 1) * 3 + di + 1; the middle, no step, is not used.
const DIRECTIONS = [5, 6, 7, 4, 0, 0, 3, 2, 1];

// turnSteps is how many 45 degrees there are between two directions, 0 to 4.
function turnSteps(a: number, b: number): number {
  const apart = Math.abs(a - b);
  return Math.min(apart, 8 - apart);
}

// lengthOf is how long a way is, from a position through its places.
function lengthOf(from: Point, places: readonly Point[]): number {
  let length = 0;
  let at = from;
  for (const place of places) {
    length += distance(place.x - at.x, place.y - at.y);
    at = place;
  }
  return length;
}

// TURN_CELLS is how many cells of length a turn of 45 degrees costs the way, and MAX_DETOUR is how
// much longer than the shortest way the way that turns less may be (1.2 is a fifth).
export const TURN_CELLS = 2;
export const MAX_DETOUR = 1.2;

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
