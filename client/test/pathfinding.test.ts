import { describe, expect, it } from 'vitest';
import { findPath, WAYPOINT_SPACING } from '../src/game/pathfinding.js';
import { waypointsOn } from '../src/game/waypoints.js';
import { Collision } from '../src/world/collision.js';
import { BLOCK, walk, zoneOf } from './helpers.js';

// the points of a move that the server takes, as it tells in Welcome
const MAX_POINTS = 512;

// SPEED is how far the character goes in a tick, as it did when the tests were made
const SPEED = 3;

const centre = (x: number, y: number) => ({ x: x * BLOCK + BLOCK / 2, y: y * BLOCK + BLOCK / 2 });

const wall = (height: number): Array<[number, number]> => Array.from({ length: height }, (_, y) => [5, y]);

describe('findPath', () => {
  it('is the point alone when the body sees it', () => {
    const zone = zoneOf(10, 10, []);

    expect(findPath(zone, centre(2, 2), centre(8, 5), 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 })).toEqual([centre(8, 5)]);
  });

  it('goes round a wall to a point behind it, and the server can walk the points to the end', () => {
    const zone = zoneOf(10, 10, wall(8));
    const collision = new Collision(zone);
    const from = centre(2, 2);
    const to = centre(8, 2);

    const points = findPath(zone, from, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });

    expect(points.length).toBeGreaterThan(1);
    expect(points.length).toBeLessThanOrEqual(MAX_POINTS);
    expect(points[points.length - 1]).toEqual(to);
    expect(walk(collision, from, points)).toEqual({ at: to, blocked: false });
  });

  it('ends at the place nearest to a point that cannot be reached, and gives nothing from there', () => {
    const zone = zoneOf(10, 10, wall(10));
    const to = centre(8, 4);

    const points = findPath(zone, centre(2, 4), to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });

    // the wall begins at x = 320, so the body of 12 goes as far as 307: the place of 304
    expect(points[points.length - 1]).toEqual({ x: 304, y: 288 });
    expect(findPath(zone, { x: 304, y: 288 }, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 })).toEqual([]);
  });

  it('does not end by going to the middle of the last tile and a few units back to the point', () => {
    // the tree is on the tiles (5,0) and (5,1): the way from under it to a point on its right
    const zone = zoneOf(10, 5, [[5, 0], [5, 1]]);
    const from = centre(4, 2);
    const to = { x: 427, y: 109 }; // in the tile (6,1), whose middle is (416, 96)

    const points = findPath(zone, from, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });

    expect(points[points.length - 1]).toEqual(to);
    expect(points).not.toContainEqual(centre(6, 1));
  });

  it('gives the same points every time', () => {
    const zone = zoneOf(10, 10, wall(8));
    const first = findPath(zone, centre(2, 2), centre(8, 2), 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });

    for (let i = 0; i < 10; i++) expect(findPath(zone, centre(2, 2), centre(8, 2), 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 })).toEqual(first);
  });

  it('takes the bridge over a river that runs from one edge of the map to the other', () => {
    const river: Array<[number, number]> = [];
    for (let y = 0; y < 10; y++) if (y !== 7) river.push([5, y]); // a bridge at row 7
    const zone = zoneOf(10, 10, river);
    const collision = new Collision(zone);
    const from = centre(2, 2);
    const to = centre(8, 2);

    const points = findPath(zone, from, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });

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
    const points = findPath(zone, from, clicked, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });

    expect(points).toEqual([end]);
    expect(walk(collision, from, points)).toEqual({ at: end, blocked: false });
  });
});

describe('findPath to a point where the body does not fit', () => {
  const zone = zoneOf(10, 5, [[5, 0], [5, 1]]);
  const collision = new Collision(zone);

  it.each([
    [{ x: 300, y: 200 }, { x: 350, y: 60 }],
    [{ x: 100, y: 200 }, { x: 330, y: 120 }],
    [{ x: 500, y: 100 }, { x: 380, y: 10 }],
  ])('goes from %j to a place near %j where the body fits, and the server walks it there', (from, clicked) => {
    const points = findPath(zone, from, clicked, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 });
    const end = points[points.length - 1];

    expect(end).toBeDefined();
    expect(collision.freeForBody(end as { x: number; y: number }, 12)).toBe(true);
    expect(Math.hypot((end?.x ?? 0) - clicked.x, (end?.y ?? 0) - clicked.y)).toBeLessThan(45);
    expect(walk(collision, from, points)).toEqual({ at: end, blocked: false });
  });

  it('goes straight along a wall that it keeps 12 units from, though its ends have room for more', () => {
    // the tree reaches y = 128, so the body of 12 on the line y = 152 is 12 units from it
    const from = { x: 100, y: 152 };
    const to = { x: 600, y: 152 };

    expect(findPath(zone, from, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 })).toEqual([to]);
  });
});

describe('waypointsOn', () => {
  it('puts a point every spacing units on a stretch, cut into equal pieces, and not the ends', () => {
    expect(waypointsOn({ x: 0, y: 0 }, { x: 200, y: 0 }, 64)).toEqual([
      { x: 50, y: 0 }, { x: 100, y: 0 }, { x: 150, y: 0 },
    ]);
  });

  it('puts none on a stretch that is shorter than the spacing, and none when there is no spacing', () => {
    expect(waypointsOn({ x: 0, y: 0 }, { x: 40, y: 0 }, 64)).toEqual([]);
    expect(waypointsOn({ x: 0, y: 0 }, { x: 400, y: 0 }, 0)).toEqual([]);
  });
});

describe('findPath with points on the stretches', () => {
  it('puts a point every spacing units on a way, ends at the point, and the server walks it to the end', () => {
    const zone = zoneOf(10, 10, wall(8));
    const collision = new Collision(zone);
    const from = centre(2, 2);
    const to = centre(8, 2);

    const points = findPath(zone, from, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: WAYPOINT_SPACING });

    expect(points[points.length - 1]).toEqual(to);
    expect(points.length).toBeGreaterThan(findPath(zone, from, to, 12, SPEED, { maxPoints: MAX_POINTS, spacing: 0 }).length);
    expect(walk(collision, from, points)).toEqual({ at: to, blocked: false });
  });

  it('puts them farther apart when the way is so long that it would pass the most that a move takes', () => {
    const zone = zoneOf(100, 100, []);

    const points = findPath(zone, { x: 100, y: 100 }, { x: 6300, y: 6300 }, 12, 10, { maxPoints: MAX_POINTS, spacing: 1 });

    expect(points.length).toBeLessThanOrEqual(MAX_POINTS);
    expect(points[points.length - 1]).toEqual({ x: 6300, y: 6300 });
  });
});
