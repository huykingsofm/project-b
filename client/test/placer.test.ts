import { describe, expect, it } from 'vitest';
import { Clock, OTHERS_BUFFER_TICKS } from '../src/predict/clock.js';
import { Placer } from '../src/render/placer.js';
import { Projection } from '../src/render/projection.js';
import type { Entity, Motion } from '../src/world/model.js';

const TICK = 50;
const STEP = 10;

// a frame of the server for the tick k comes at k * TICK plus a delay that is never the same, as on
// a connection with jitter
const delayOf = (k: number): number => 30 + ((k * 37) % 41);

function otherEntity(): Entity {
  return { id: 5n, x: 1000, y: 1000, radius: 12, facing: 0, dead: false, steps: [] } as Entity;
}

describe('Placer for the characters of others', () => {
  it('draws one that runs at an even pace, with no stop between steps, whatever time its frames come at', () => {
    const clock = new Clock(TICK, () => 0);
    const projection = new Projection(1);
    const placer = new Placer(projection, TICK, undefined, (now) => clock.drawnTickAt(now, OTHERS_BUFFER_TICKS));
    const entity = otherEntity();
    entity.motion = { points: [], startedAt: 0, tick: 0, facing: 0 };
    let tick = 0;
    const xs: number[] = [];
    for (let now = 0; now < 4000; now += 8) {
      // the frames that have come by now
      while ((tick + 1) * TICK + delayOf(tick + 1) <= now) {
        tick++;
        const motion: Motion = {
          points: [{ x: entity.x, y: 1000 }, { x: entity.x + STEP, y: 1000 }],
          startedAt: tick * TICK + delayOf(tick), tick, facing: 0,
        };
        entity.x += STEP;
        entity.motion = motion;
        entity.steps = [...(entity.steps ?? []), motion].slice(-8);
        clock.note(tick, motion.startedAt);
      }
      if (now > 1500) xs.push(placer.screenOf(entity, false, now).x);
    }
    // a frame of 8 ms goes 8/50 of a step: every frame moves, by about the same
    const moves = xs.slice(1).map((x, i) => x - (xs[i] as number));
    expect(Math.min(...moves)).toBeGreaterThan(0);
    expect(Math.max(...moves) - Math.min(...moves)).toBeLessThan(0.5);
    expect(moves.reduce((sum, move) => sum + move, 0) / moves.length).toBeCloseTo((STEP * 8) / TICK, 1);
  });

  it('stops where the last step ended when the server tells no more, and says it is not moving', () => {
    const clock = new Clock(TICK, () => 0);
    const placer = new Placer(new Projection(1), TICK, undefined, (now) => clock.drawnTickAt(now, OTHERS_BUFFER_TICKS));
    const entity = otherEntity();
    const motion: Motion = { points: [{ x: 1000, y: 1000 }, { x: 1010, y: 1000 }], startedAt: 100, tick: 3, facing: 4 };
    entity.motion = motion;
    entity.steps = [motion];
    entity.x = 1010;
    clock.note(3, 100);
    const late = placer.screenOf(entity, false, 5000);
    expect(late).toMatchObject({ x: 1010, moving: false, facing: 4 });
  });
});

describe('Clock drawn tick', () => {
  it('is nothing before a frame came, and follows the quickest frames and not the late ones', () => {
    const clock = new Clock(TICK, () => 0);
    expect(clock.drawnTickAt(0, 2)).toBeUndefined();
    for (let tick = 1; tick <= 20; tick++) clock.note(tick, tick * TICK + (tick % 5 === 0 ? 40 : 0));
    // the frames that came on time say when each tick is; the late ones do not move it
    expect(clock.drawnTickAt(25 * TICK, 2)).toBeCloseTo(23, 5);
  });
});
