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

describe('a road', () => {
  // PER_SECOND is the speed in units a second that is SPEED units in a tick of 50 ms
  const PER_SECOND = SPEED * 20;

  // a map with a road on the cells 3 and 4 of the row 1, cells of 16 units, which adds
  // 20 units a second: with 50 ms to a tick, 1 unit in a tick
  const roadZone = () => {
    const zone = zoneOf(10, 5, []);
    zone.tickMs = 50;
    const bits = new Uint8Array(Math.ceil((zone.widthCells * zone.heightCells) / 8));
    for (const x of [3, 4]) {
      const index = zone.widthCells + x;
      bits[index >> 3] = (bits[index >> 3] ?? 0) | (1 << (index & 7));
    }
    zone.terrain.set(1, bits);
    zone.speedDeltas.set(1, 20);
    return zone;
  };

  it('adds to the step of a body that stands on it and not to one beside it', () => {
    const onRoad = new Collision(roadZone());

    expect(onRoad.stepAt(PER_SECOND, { x: 3 * 16 + 4, y: 16 + 4 })).toBe(SPEED + 1);
    expect(onRoad.stepAt(PER_SECOND, { x: 2 * 16 + 4, y: 16 + 4 })).toBe(SPEED);
    expect(onRoad.stepAt(PER_SECOND, { x: 3 * 16 + 4, y: 2 * 16 + 4 })).toBe(SPEED);
  });

  it('keeps a step under a cell and over 0, and gives none to a body with no speed', () => {
    const fastZone = roadZone();
    fastZone.speedDeltas.set(1, 2000);
    const fast = new Collision(fastZone);
    const slowZone = roadZone();
    slowZone.speedDeltas.set(1, -2000);
    const slow = new Collision(slowZone);
    const onRoad = { x: 3 * 16 + 4, y: 16 + 4 };

    expect(fast.stepAt(PER_SECOND, onRoad)).toBe(15);
    expect(slow.stepAt(PER_SECOND, onRoad)).toBe(1);
    expect(slow.stepAt(0, onRoad)).toBe(0);
  });

  it('rounds the step to the nearest unit with a half up, the same for whatever the speed is', () => {
    const road = new Collision(roadZone());
    const off = { x: 16 + 4, y: 16 + 4 };

    // 50 ms to a tick: a tenth of a unit a second is not a step, and 10 a second is half of one
    expect(road.stepAt(10, off)).toBe(1);
    expect(road.stepAt(30, off)).toBe(2);
    expect(road.stepAt(190, off)).toBe(10);
    expect(road.stepAt(205, off)).toBe(10);
    expect(road.stepAt(210, off)).toBe(11);
  });

  it('walks farther in a tick on the road than off it', () => {
    const road = new Collision(roadZone());
    const target = { x: 3 * 16 + 4 + 100, y: 16 + 4 };
    const on = stepWalk(road, newWalk([target]), { x: 3 * 16 + 4, y: 16 + 4 }, PER_SECOND, RADIUS);
    const off = stepWalk(road, newWalk([target]), { x: 3 * 16 + 4, y: 3 * 16 + 4 }, PER_SECOND, RADIUS);

    expect(on.path[on.path.length - 1]?.x).toBe(3 * 16 + 4 + SPEED + 1);
    expect(off.path[off.path.length - 1]?.x).toBe(3 * 16 + 4 + SPEED);
  });
});
