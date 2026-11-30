import { describe, expect, it } from 'vitest';
import { Collision } from '../src/world/collision.js';
import { newWalk, stepWalk, walkDone, walkThrough } from '../src/world/walk.js';
import { zoneOf } from './helpers.js';

// The walks that the server makes, tick by tick, are replayed in walkVectors.test.ts; these are the
// cases that say what the rule is.

const SPEED = 10;
const RADIUS = 8;
const collision = new Collision(zoneOf(10, 5, []));

describe('stepWalk', () => {
  it('goes on along the next stretch with what is left of the speed when it reaches a point', () => {
    let walk = newWalk([{ x: 164, y: 100 }, { x: 164, y: 200 }]);
    let at = { x: 100, y: 100 };
    const ticks: Array<Array<{ x: number; y: number }>> = [];
    for (let i = 0; i < 8; i++) {
      const step = stepWalk(collision, walk, at, SPEED, RADIUS);
      ticks.push(step.path);
      walk = step.walk;
      at = step.path[step.path.length - 1] ?? at;
    }

    expect(ticks[5]).toEqual([{ x: 160, y: 100 }]);
    // the seventh tick has 4 units to the point and goes 6 along the next stretch
    expect(ticks[6]).toEqual([{ x: 164, y: 100 }, { x: 164, y: 106 }]);
    expect(ticks[7]).toEqual([{ x: 164, y: 116 }]);
  });

  it('makes no step and is done for a body that is at its last point', () => {
    const at = { x: 120, y: 100 };
    const step = stepWalk(collision, newWalk([at]), at, SPEED, RADIUS);

    expect(step.path).toEqual([]);
    expect(walkDone(step.walk)).toBe(true);
  });
});

describe('walkThrough', () => {
  it('says how much of the speed is left in the tick that the last point is reached in', () => {
    const end = walkThrough(collision, { x: 100, y: 100 }, [{ x: 164, y: 100 }], RADIUS, SPEED);

    expect(end).toEqual({ reached: true, first: 6, ticks: 7 });
  });

  it('is all of the speed when the point is reached at the end of a tick', () => {
    const end = walkThrough(collision, { x: 100, y: 100 }, [{ x: 160, y: 100 }], RADIUS, SPEED);

    expect(end).toEqual({ reached: true, first: SPEED, ticks: 6 });
  });

  it('begins with the units that the first tick has, and does not reach a point behind a wall', () => {
    const half = walkThrough(collision, { x: 100, y: 100 }, [{ x: 164, y: 100 }], RADIUS, SPEED, 4);
    expect(half.first).toBe(10); // 4 + 6 * 10 = 64 reaches the point at the end of the seventh tick

    const walled = new Collision(zoneOf(10, 5, [[3, 1], [3, 2]]));
    expect(walkThrough(walled, { x: 100, y: 130 }, [{ x: 400, y: 130 }], RADIUS, SPEED).reached).toBe(false);
  });
});
