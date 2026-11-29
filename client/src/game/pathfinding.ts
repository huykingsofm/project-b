import { CELL, Collision, TILE, tileOf, type Point } from '../world/collision.js';
import type { ZoneModel } from '../world/model.js';

// The way that the client works out for the character: the server finds no way, it steps straight
// toward each point that the client sends. The way is A* on the tiles (a tile is on the way when the
// body fits at its middle, and a step to the tile beside it when the body can go in a straight line),
// then the points that are not needed are left out: from each point the next is the farthest of the
// way that the body sees in a straight line.

// MAX_POINTS is how many points the server takes in a move (`MaxMovePoints` of the gateway).
export const MAX_POINTS = 32;

// PLAN_MARGIN is how much wider than the body the way is planned, in units: the server starts the
// way from where the character is when the command reaches it, which is a few steps from where the
// client read it, and a way that grazes a corner would then touch it. A cell is enough for both.
export const PLAN_MARGIN = 16;

// MARGINS are the margins that a stretch tries, from the whole one to none.
const MARGINS = [PLAN_MARGIN, 8, 4, 0];

const SIDE_COST = 10;
const DIAGONAL_COST = 14;

// findPath returns the points to go through from a position to a point, the last of which is where
// the move ends: the point itself when it can be stood on and reached, else the reachable tile
// nearest to it. It returns no point when the body is already as near as it can get. The way keeps
// PLAN_MARGIN units from what the body cannot stand on, and is planned for the body alone when
// there is no way with the margin.
export function findPath(zone: ZoneModel, from: Point, target: Point, radius: number): Point[] {
  const to = inside(zone, target, radius);
  const wide = findPathFor(zone, from, to, radius, radius + PLAN_MARGIN);
  return wide.length > 0 ? wide : findPathFor(zone, from, to, radius, radius);
}

// inside is the nearest place of the map where the body stands to a point: a point clicked by the
// edge of the map, where the body does not fit, is the body at the edge.
function inside(zone: ZoneModel, point: Point, radius: number): Point {
  const width = zone.widthCells * CELL;
  const height = zone.heightCells * CELL;
  return {
    x: Math.max(radius, Math.min(width - radius - 1, point.x)),
    y: Math.max(radius, Math.min(height - radius - 1, point.y)),
  };
}

function findPathFor(zone: ZoneModel, from: Point, to: Point, radius: number, plan: number): Point[] {
  const collision = new Collision(zone);
  // a stretch keeps the margin from walls, as much of it as the two ends allow: one that starts or
  // ends nearer to a wall than the margin (the body where it stands, a point clicked by a wall or
  // the edge of the map) keeps what room there is, down to the body alone; otherwise the way would
  // go to the middle of a tile and back to the point
  const visible = (at: Point, point: Point): boolean => {
    const margin = MARGINS.find(
      (m) => collision.freeForBody(at, radius + m) && collision.freeForBody(point, radius + m),
    );
    return margin !== undefined && collision.sees(at, point, radius + margin);
  };
  if (visible(from, to)) return [to];
  const tiles = tilesOfWay(zone, collision, from, to, plan);
  if (tiles.length === 0) return [];
  // the body is rarely in the middle of its tile, and the way is made of the middles of tiles, so
  // the first point it can go to may be the middle of its own tile
  const start = { x: tileOf(from.x), y: tileOf(from.y) };
  const lastTile = tiles[tiles.length - 1];
  const lastIsGoal = lastTile !== undefined && tileOf(to.x) === lastTile.x && tileOf(to.y) === lastTile.y;
  // the point itself is a candidate like the middles of the tiles, so that a stretch goes straight to
  // it when it sees it, and the way does not go to the middle of the last tile and back
  const centres = [start, ...tiles].map(centreOf).filter((c) => c.x !== from.x || c.y !== from.y);
  if (lastIsGoal) centres.push(to);
  const points: Point[] = [];
  let at = from;
  let index = 0;
  while (index < centres.length && points.length < MAX_POINTS) {
    let best = index;
    for (let i = index; i < centres.length; i++) {
      const centre = centres[i];
      if (centre !== undefined && visible(at, centre)) best = i;
      else if (i > best + 1) break;
    }
    const next = centres[best];
    if (next === undefined) break;
    points.push(next);
    at = next;
    index = best + 1;
  }
  return points;
}

interface Tile {
  x: number;
  y: number;
}

function centreOf(tile: Tile): Point {
  return { x: tile.x * TILE + TILE / 2, y: tile.y * TILE + TILE / 2 };
}

// tilesOfWay is the tiles to go through from the one of `from` to the one of `to`, the first left
// out, or to the tile nearest to the goal that can be reached when the goal cannot.
function tilesOfWay(zone: ZoneModel, collision: Collision, from: Point, to: Point, radius: number): Tile[] {
  const width = zone.widthTiles;
  const height = zone.heightTiles;
  const start = { x: tileOf(from.x), y: tileOf(from.y) };
  const goal = { x: tileOf(to.x), y: tileOf(to.y) };
  const inside = (t: Tile): boolean => t.x >= 0 && t.y >= 0 && t.x < width && t.y < height;
  if (!inside(start) || !inside(goal) || (start.x === goal.x && start.y === goal.y)) return [];
  const indexOf = (t: Tile): number => t.y * width + t.x;
  const estimate = (t: Tile): number => {
    const dx = Math.abs(t.x - goal.x);
    const dy = Math.abs(t.y - goal.y);
    return SIDE_COST * (dx + dy) - (2 * SIDE_COST - DIAGONAL_COST) * Math.min(dx, dy);
  };
  const cost = new Int32Array(width * height).fill(0x7fffffff);
  const parent = new Int32Array(width * height).fill(-1);
  const closed = new Uint8Array(width * height);
  const queue = new MinQueue();
  const startIndex = indexOf(start);
  cost[startIndex] = 0;
  queue.push(startIndex, estimate(start));
  let nearest = startIndex;
  let nearestEstimate = estimate(start);
  const goalIndex = indexOf(goal);
  while (queue.size > 0) {
    const current = queue.pop();
    if (closed[current] === 1) continue;
    closed[current] = 1;
    const here = { x: current % width, y: Math.floor(current / width) };
    const e = estimate(here);
    if (e < nearestEstimate || (e === nearestEstimate && (cost[current] ?? 0) < (cost[nearest] ?? 0))) {
      nearest = current;
      nearestEstimate = e;
    }
    if (current === goalIndex) break;
    for (let dy = -1; dy <= 1; dy++) {
      for (let dx = -1; dx <= 1; dx++) {
        const next = { x: here.x + dx, y: here.y + dy };
        if ((dx === 0 && dy === 0) || !inside(next) || closed[indexOf(next)] === 1) continue;
        const centre = centreOf(next);
        if (!collision.freeForBody(centre, radius) || !collision.sees(centreOf(here), centre, radius)) continue;
        const through = (cost[current] ?? 0) + (dx !== 0 && dy !== 0 ? DIAGONAL_COST : SIDE_COST);
        const nextIndex = indexOf(next);
        if (through < (cost[nextIndex] ?? 0x7fffffff)) {
          cost[nextIndex] = through;
          parent[nextIndex] = current;
          queue.push(nextIndex, through + estimate(next));
        }
      }
    }
  }
  const way: Tile[] = [];
  for (let index = nearest; index !== startIndex && index >= 0; index = parent[index] ?? -1) {
    way.push({ x: index % width, y: Math.floor(index / width) });
  }
  return way.reverse();
}

// MinQueue is the tiles waiting to be looked at, the one with the least estimate first.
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
