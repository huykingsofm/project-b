import { describe, expect, it } from 'vitest';
import { CELL, Collision, TILE } from '../src/world/collision.js';
import { zoneOf } from './helpers.js';

// The same cases as the tests of Step in server/game/sim/tilemap/tilemap_test.go: the client and
// the server take the same step.
describe('Collision.step', () => {
  const open = new Collision(zoneOf(10, 5, []));

  it('goes toward a point, at most the distance, and ends on the point when it is that near', () => {
    expect(open.step({ x: 100, y: 100 }, { x: 200, y: 100 }, 3, 12)).toEqual({ at: { x: 103, y: 100 }, moved: true });
    expect(open.step({ x: 100, y: 100 }, { x: 102, y: 101 }, 3, 12)).toEqual({ at: { x: 102, y: 101 }, moved: true });
    expect(open.step({ x: 100, y: 100 }, { x: 100, y: 100 }, 3, 12).moved).toBe(false);
  });

  it('goes along the line, rounded to whole units', () => {
    expect(open.step({ x: 100, y: 100 }, { x: 400, y: 300 }, 3, 12).at).toEqual({ x: 103, y: 102 });
  });

  it('is never a whole cell, however long the distance', () => {
    expect(open.step({ x: 100, y: 100 }, { x: 600, y: 100 }, 5000, 12).at).toEqual({ x: 100 + CELL - 1, y: 100 });
  });

  it('stops where the edge of the body meets a wall, and a point goes on', () => {
    const walled = new Collision(zoneOf(10, 5, [[4, 2]]));
    const y = 2 * TILE + TILE / 2;
    expect(walled.step({ x: 240, y }, { x: 600, y }, 3, 12)).toEqual({ at: { x: 243, y }, moved: true });
    expect(walled.step({ x: 243, y }, { x: 600, y }, 3, 12).moved).toBe(false);
    expect(walled.step({ x: 243, y }, { x: 600, y }, 3, 0).moved).toBe(true);
  });

  it('does not slip between two walls that touch at a corner', () => {
    const walled = new Collision(zoneOf(10, 5, [[4, 2], [3, 3]]));
    expect(walled.step({ x: 4 * TILE - 2, y: 3 * TILE - 2 }, { x: 5 * TILE, y: 4 * TILE }, 3, 0).moved).toBe(false);
  });

  it('does not move a body that does not fit where it is', () => {
    const walled = new Collision(zoneOf(10, 5, [[4, 2]]));
    expect(walled.step({ x: 4 * TILE + 10, y: 2 * TILE + 10 }, { x: 600, y: 138 }, 3, 0).moved).toBe(false);
    expect(walled.freeForBody({ x: 100, y: 100 }, -1)).toBe(false);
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
