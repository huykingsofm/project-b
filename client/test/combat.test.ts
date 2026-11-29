import { describe, expect, it } from 'vitest';
import {
  distanceSquaredToBody,
  inAttackRange,
  nearestPointInAttackRange,
} from '../src/game/combat.js';

// The same vectors as TestTheDistanceFromAPointToARectangleIsZeroInsideAndSquaredOutside in
// server/game/sim/state/geometry_test.go: a body of radius 5 at (15, 15) is the rectangle from
// (10, 10) to (20, 20).
describe('distanceSquaredToBody', () => {
  const body = { x: 15, y: 15, radius: 5 };

  it.each([
    [15, 15, 0],
    [20, 20, 0],
    [25, 15, 25],
    [5, 15, 25],
    [23, 24, 25],
    [7, 6, 25],
  ])('from (%i, %i) it is %i', (x, y, squared) => {
    expect(distanceSquaredToBody({ x, y }, body)).toBe(squared);
  });
});

// the range that the server tells
const RANGE = 64;

describe('the range of the attack', () => {
  const target = { x: 500, y: 500, radius: 12 };

  it('is from the middle of the attacker to the edge of the target', () => {
    // the edge of the target is at x = 488, so the range reaches back to 424
    expect(inAttackRange({ x: 424, y: 500 }, target, RANGE)).toBe(true);
    expect(inAttackRange({ x: 423, y: 500 }, target, RANGE)).toBe(false);
  });

  it('keeps the attacker where it is when it is in range already', () => {
    expect(nearestPointInAttackRange({ x: 450, y: 500 }, target, RANGE)).toEqual({ x: 450, y: 500 });
  });

  it('puts the attacker on the nearest point from which the attack reaches', () => {
    const point = nearestPointInAttackRange({ x: 100, y: 500 }, target, RANGE);

    expect(inAttackRange(point, target, RANGE)).toBe(true);
    expect(point.y).toBe(500);
    expect(point.x).toBe(488 - 62);
  });

  it('works from any side, on the diagonal too', () => {
    for (const from of [{ x: 900, y: 500 }, { x: 500, y: 100 }, { x: 100, y: 100 }, { x: 900, y: 900 }]) {
      expect(inAttackRange(nearestPointInAttackRange(from, target, RANGE), target, RANGE)).toBe(true);
    }
  });
});
