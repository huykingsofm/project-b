import { describe, expect, it } from 'vitest';
import { motionAt } from '../src/world/motion.js';

describe('motionAt', () => {
  const bent = { points: [{ x: 0, y: 0 }, { x: 4, y: 0 }, { x: 4, y: 6 }], startedAt: 0, tick: 0, facing: 0 };

  it('goes along the positions at one speed, so a step round a point is as fast as a straight one', () => {
    // the way is 10 units long: 4 along x, then 6 along y
    expect(motionAt(bent, 0.4)).toEqual({ x: 4, y: 0 });
    expect(motionAt(bent, 0.7)).toEqual({ x: 4, y: 3 });
    expect(motionAt(bent, 0.2)).toEqual({ x: 2, y: 0 });
  });

  it('is where it began before the tick and where it is after it', () => {
    expect(motionAt(bent, 0)).toEqual({ x: 0, y: 0 });
    expect(motionAt(bent, -1)).toEqual({ x: 0, y: 0 });
    expect(motionAt(bent, 1)).toEqual({ x: 4, y: 6 });
    expect(motionAt(bent, 3)).toEqual({ x: 4, y: 6 });
  });

  it('is a straight line between two positions', () => {
    expect(motionAt({ points: [{ x: 10, y: 20 }, { x: 20, y: 20 }], startedAt: 0, tick: 0, facing: 0 }, 0.5)).toEqual({ x: 15, y: 20 });
  });
});
