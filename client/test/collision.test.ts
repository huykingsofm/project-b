import { describe, expect, it } from 'vitest';
import { CELL, Collision, pointAlong, TILE } from '../src/world/collision.js';
import { zoneOf } from './helpers.js';

// The same cases as the tests of PointAlong and CanGo in server/game/sim/tilemap/tilemap_test.go:
// the client and the server go the same way.
describe('pointAlong', () => {
  const from = { x: 100, y: 100 };

  it('is the nearest whole position along the line, and ends on the point', () => {
    expect(pointAlong(from, { x: 200, y: 100 }, 3)).toEqual({ x: 103, y: 100 });
    expect(pointAlong(from, { x: 102, y: 101 }, 3)).toEqual({ x: 102, y: 101 });
    expect(pointAlong(from, { x: 400, y: 300 }, 3)).toEqual({ x: 103, y: 102 });
  });

  it('keeps to the line from where it began, whatever the angle', () => {
    for (const to of [{ x: 600, y: 192 }, { x: 513, y: 245 }, { x: 140, y: 620 }, { x: 700, y: 130 }]) {
      const dx = to.x - from.x;
      const dy = to.y - from.y;
      const length = Math.hypot(dx, dy);
      for (let traveled = 3; traveled < length; traveled += 3) {
        const at = pointAlong(from, to, traveled);
        const off = Math.abs(dy * (at.x - from.x) - dx * (at.y - from.y)) / length;
        expect(off).toBeLessThan(0.75);
      }
    }
  });
});

describe('Collision.canGo', () => {
  it('goes only where the edge of the body touches no wall', () => {
    const walled = new Collision(zoneOf(10, 5, [[4, 2]]));
    const y = 2 * TILE + TILE / 2;
    expect(walled.canGo({ x: 240, y }, { x: 243, y }, 12)).toBe(true);
    expect(walled.canGo({ x: 243, y }, { x: 244, y }, 12)).toBe(false);
    expect(walled.canGo({ x: 243, y }, { x: 246, y }, 0)).toBe(true);
  });

  it('does not slip between two walls that touch at a corner', () => {
    const walled = new Collision(zoneOf(10, 5, [[4, 2], [3, 3]]));
    const at = { x: 4 * TILE - 2, y: 3 * TILE - 2 };
    expect(walled.canGo(at, { x: at.x + 2, y: at.y + 2 }, 0)).toBe(false);
  });

  it('does not go on from a place the body does not fit, and a negative radius fits nowhere', () => {
    const walled = new Collision(zoneOf(10, 5, [[4, 2]]));
    const inside = { x: 4 * TILE + 10, y: 2 * TILE + 10 };
    expect(walled.canGo(inside, { x: inside.x + 1, y: inside.y }, 0)).toBe(false);
    expect(walled.freeForBody({ x: 100, y: 100 }, -1)).toBe(false);
  });

  it('knows a wall of one cell, which is smaller than a tile', () => {
    expect(CELL).toBe(16);
  });
});

describe('Collision.go', () => {
  const walled = new Collision(zoneOf(10, 5, [[4, 2]]));

  it('slides along a corner that it grazes, and stays when it cannot slide', () => {
    expect(walled.go({ x: 250, y: 204 }, { x: 253, y: 203 }, 12)).toEqual({ at: { x: 253, y: 204 }, moved: true });
    expect(walled.go({ x: 250, y: 204 }, { x: 250, y: 203 }, 12).moved).toBe(false);
    expect(walled.go({ x: 100, y: 100 }, { x: 103, y: 102 }, 12)).toEqual({ at: { x: 103, y: 102 }, moved: true });
  });

  it('never takes a step of a cell, however far the point it is held behind', () => {
    expect(walled.go({ x: 100, y: 100 }, { x: 400, y: 100 }, 12).at).toEqual({ x: 100 + CELL - 1, y: 100 });
  });
});

describe('Collision.sees', () => {
  it('sees a line in the open, and not through a wall or between two walls at a corner', () => {
    const walled = new Collision(
      zoneOf(10, 5, [[4, 0], [4, 1], [4, 2], [7, 3], [6, 4]]),
    );
    const left = { x: 2 * TILE, y: TILE };
    expect(walled.sees(left, { x: 3 * TILE, y: 3 * TILE }, 12)).toBe(true);
    expect(walled.sees(left, { x: 6 * TILE, y: TILE }, 12)).toBe(false);
    expect(walled.sees({ x: 7 * TILE - 2, y: 4 * TILE - 2 }, { x: 8 * TILE, y: 5 * TILE }, 0)).toBe(false);
  });
});
