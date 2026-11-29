import { describe, expect, it } from 'vitest';
import { findPath, MAX_POINTS } from '../src/game/pathfinding.js';
import { Collision, TILE } from '../src/world/collision.js';
import { zoneOf } from './helpers.js';

const centre = (x: number, y: number) => ({ x: x * TILE + TILE / 2, y: y * TILE + TILE / 2 });

// walk is what the server does with the points of a move: a step toward the next one each tick,
// and it ends when the last is reached or a step is blocked.
function walk(collision: Collision, from: { x: number; y: number }, points: Array<{ x: number; y: number }>) {
  let at = from;
  for (const point of points) {
    for (let tick = 0; tick < 5000 && (at.x !== point.x || at.y !== point.y); tick++) {
      const stepped = collision.step(at, point, 3, 12);
      if (!stepped.moved) return { at, blocked: true };
      at = stepped.at;
    }
  }
  return { at, blocked: false };
}

const wall = (height: number): Array<[number, number]> => Array.from({ length: height }, (_, y) => [5, y]);

describe('findPath', () => {
  it('is the point alone when the body sees it', () => {
    const zone = zoneOf(10, 10, []);

    expect(findPath(zone, centre(2, 2), centre(8, 5), 12)).toEqual([centre(8, 5)]);
  });

  it('goes round a wall to a point behind it, and the server can walk the points to the end', () => {
    const zone = zoneOf(10, 10, wall(8));
    const collision = new Collision(zone);
    const from = centre(2, 2);
    const to = centre(8, 2);

    const points = findPath(zone, from, to, 12);

    expect(points.length).toBeGreaterThan(1);
    expect(points.length).toBeLessThanOrEqual(MAX_POINTS);
    expect(points[points.length - 1]).toEqual(to);
    expect(walk(collision, from, points)).toEqual({ at: to, blocked: false });
  });

  it('ends at the tile nearest to a point that cannot be reached, and gives nothing from there', () => {
    const zone = zoneOf(10, 10, wall(10));
    const to = centre(8, 4);

    const points = findPath(zone, centre(2, 4), to, 12);

    expect(points[points.length - 1]).toEqual(centre(4, 4));
    expect(findPath(zone, centre(4, 4), to, 12)).toEqual([]);
  });

  it('gives the same points every time', () => {
    const zone = zoneOf(10, 10, wall(8));
    const first = findPath(zone, centre(2, 2), centre(8, 2), 12);

    for (let i = 0; i < 10; i++) expect(findPath(zone, centre(2, 2), centre(8, 2), 12)).toEqual(first);
  });

  it('takes the bridge over a river that runs from one edge of the map to the other', () => {
    const river: Array<[number, number]> = [];
    for (let y = 0; y < 10; y++) if (y !== 7) river.push([5, y]); // a bridge at row 7
    const zone = zoneOf(10, 10, river);
    const collision = new Collision(zone);
    const from = centre(2, 2);
    const to = centre(8, 2);

    const points = findPath(zone, from, to, 12);

    expect(walk(collision, from, points)).toEqual({ at: to, blocked: false });
  });
});
