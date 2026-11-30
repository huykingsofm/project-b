import { describe, expect, it } from 'vitest';
import { findPath } from '../src/game/pathfinding.js';
import { lengthOf, mergeTurns } from '../src/game/turns.js';
import { Collision } from '../src/world/collision.js';
import type { Point } from '../src/world/geometry.js';
import { BLOCK, walk, zoneOf } from './helpers.js';

const MAX_POINTS = 512;
const SPEED = 10;

// turns is how many times a way turns by more than 8 degrees, from where it begins
function turns(from: Point, points: readonly Point[]): number {
  let count = 0;
  let at = from;
  let heading: number | undefined;
  for (const p of points) {
    if (p.x === at.x && p.y === at.y) continue;
    const next = Math.atan2(p.y - at.y, p.x - at.x);
    if (heading !== undefined) {
      let apart = (Math.abs(next - heading) * 180) / Math.PI;
      if (apart > 180) apart = 360 - apart;
      if (apart > 8) count++;
    }
    heading = next;
    at = p;
  }
  return count;
}

describe('mergeTurns', () => {
  const from = { x: 0, y: 0 };
  // two turns that one point farther out makes one: along x to (80, 0), across to (120, 40), then down
  const corners = [{ x: 80, y: 0 }, { x: 120, y: 40 }, { x: 120, y: 100 }];

  it('makes two turns one where the lines cross, and keeps the end of the way', () => {
    const merged = mergeTurns(from, corners, 1.2 * lengthOf(from, corners), () => true);

    expect(merged).toEqual([{ x: 120, y: 0 }, { x: 120, y: 100 }]);
    expect(turns(from, merged)).toBe(1);
  });

  it('does not when the way would be longer than it is allowed, or the server would not walk it', () => {
    // the merged way is a eighth longer
    expect(mergeTurns(from, corners, 1.05 * lengthOf(from, corners), () => true)).toEqual(corners);
    expect(mergeTurns(from, corners, 1.2 * lengthOf(from, corners), () => false)).toEqual(corners);
  });

  it('leaves alone a way of fewer than three points, and stretches that are parallel', () => {
    expect(mergeTurns(from, [{ x: 50, y: 0 }], 1e9, () => true)).toEqual([{ x: 50, y: 0 }]);
    const steps = [{ x: 100, y: 0 }, { x: 100, y: 100 }, { x: 200, y: 100 }];
    // the first and the last stretch are both along x: they never cross
    expect(mergeTurns(from, steps, 1e9, () => true)).toEqual(steps);
  });

  it('never makes the way longer than it is allowed or ends it anywhere else, whatever it is given', () => {
    const next = (seed: number) => () => ((seed = (seed * 1664525 + 1013904223) >>> 0) / 2 ** 32);
    const random = next(11);
    for (let i = 0; i < 200; i++) {
      const way = Array.from({ length: 2 + Math.floor(random() * 6) }, (_, k) => ({
        x: Math.round(100 * (k + 1) + random() * 80 - 40),
        y: Math.round(random() * 300),
      }));
      const cap = 1.2 * lengthOf(from, way);
      const merged = mergeTurns(from, way, cap, () => true);
      expect(lengthOf(from, merged)).toBeLessThanOrEqual(cap + 1e-6);
      expect(merged[merged.length - 1]).toEqual(way[way.length - 1]);
      expect(merged.length).toBeLessThanOrEqual(way.length);
    }
  });
});

describe('findPath that turns less', () => {
  // one block of 2 by 2 tiles in the way, and the ways round it from many places
  const zone = zoneOf(20, 20, [[9, 9], [10, 9], [9, 10], [10, 10]]);
  const collision = new Collision(zone);
  const shortest = { maxPoints: MAX_POINTS, spacing: 0, turnCost: 0, maxDetour: 1 };
  const fewer = { maxPoints: MAX_POINTS, spacing: 0 };

  it('turns no more than the shortest way, is never more than a fifth longer, and the server walks it', () => {
    const next = (seed: number) => () => ((seed = (seed * 1664525 + 1013904223) >>> 0) / 2 ** 32);
    const random = next(3);
    let fewerTurns = 0;
    let compared = 0;
    for (let i = 0; i < 80; i++) {
      const from = { x: Math.round((2 + random() * 5) * BLOCK), y: Math.round((6 + random() * 8) * BLOCK) };
      const to = { x: Math.round((12 + random() * 6) * BLOCK), y: Math.round((6 + random() * 8) * BLOCK) };
      const a = findPath(zone, from, to, 12, SPEED, shortest);
      const b = findPath(zone, from, to, 12, SPEED, fewer);
      if (a.length === 0 || b.length === 0) continue;
      compared++;
      expect(turns(from, b), `from ${from.x},${from.y} to ${to.x},${to.y}`).toBeLessThanOrEqual(turns(from, a));
      expect(lengthOf(from, b)).toBeLessThanOrEqual(1.2 * lengthOf(from, a) + 1e-6);
      expect(b[b.length - 1]).toEqual(to);
      expect(walk(collision, from, b, SPEED)).toEqual({ at: to, blocked: false });
      if (turns(from, b) < turns(from, a)) fewerTurns++;
    }
    expect(compared).toBeGreaterThan(40);
    expect(fewerTurns, 'ways that turn less than the shortest').toBeGreaterThan(0);
  });
});
