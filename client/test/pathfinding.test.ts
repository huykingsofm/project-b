import { describe, expect, it } from 'vitest';
import { findPath, MAX_POINTS } from '../src/game/pathfinding.js';
import { Collision, TILE } from '../src/world/collision.js';
import { walk, zoneOf } from './helpers.js';

const centre = (x: number, y: number) => ({ x: x * TILE + TILE / 2, y: y * TILE + TILE / 2 });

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

  it('does not end by going to the middle of the last tile and a few units back to the point', () => {
    // the tree is on the tiles (5,0) and (5,1): the way from under it to a point on its right
    const zone = zoneOf(10, 5, [[5, 0], [5, 1]]);
    const from = centre(4, 2);
    const to = { x: 427, y: 109 }; // in the tile (6,1), whose middle is (416, 96)

    const points = findPath(zone, from, to, 12);

    expect(points[points.length - 1]).toEqual(to);
    expect(points).not.toContainEqual(centre(6, 1));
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

describe('findPath by a wall or the edge of the map', () => {
  const zone = zoneOf(10, 5, [[5, 0], [5, 1]]);
  const collision = new Collision(zone);

  // a point clicked where the body does not fit is the nearest place where it does: the bottom edge
  // of the map is at 320, so the middle of a body of 12 is at 307 at most
  it.each([
    [{ x: 288, y: 160 }, { x: 168, y: 14 }, { x: 168, y: 14 }],
    [{ x: 288, y: 160 }, { x: 264, y: 311 }, { x: 264, y: 307 }],
    [{ x: 160, y: 200 }, { x: 190, y: 318 }, { x: 190, y: 307 }],
    [{ x: 450, y: 200 }, { x: 338, y: 316 }, { x: 338, y: 307 }],
    [{ x: 300, y: 100 }, { x: 4, y: 100 }, { x: 12, y: 100 }],
    [{ x: 300, y: 200 }, { x: 626, y: 306 }, { x: 626, y: 306 }],
  ])('goes from %j to %j straight to %j, and does not go to the middle of a tile and back', (from, clicked, end) => {
    const points = findPath(zone, from, clicked, 12);

    expect(points).toEqual([end]);
    expect(walk(collision, from, points)).toEqual({ at: end, blocked: false });
  });
});
