import { describe, expect, it } from 'vitest';
import {
  BAR_EFFECT_MIN_SHARE, GHOST_DRAIN_MS, GHOST_HOLD_MS, HEAL_MS, HealthBarTrail,
} from '../src/render/healthBar.js';

const MAX = 10000;

describe('the bar of health', () => {
  it('goes to the new health at once for a change under the limit, with no effect', () => {
    const trail = new HealthBarTrail(MAX);
    const small = MAX * BAR_EFFECT_MIN_SHARE - 1;
    const frame = trail.step({ health: MAX - small, maxHealth: MAX, hit: { at: 0, change: -small }, impactMs: 100, now: 10 });
    expect(frame).toMatchObject({ health: MAX - small, ghost: undefined, started: undefined, shakePx: 0 });
  });

  it('holds the bar until the blow lands, then drops it and starts the slash', () => {
    const trail = new HealthBarTrail(MAX);
    const lost = MAX * 0.3;
    const input = { health: MAX - lost, maxHealth: MAX, hit: { at: 1000, change: -lost }, impactMs: 200 };

    expect(trail.step({ ...input, now: 1000 })).toMatchObject({ health: MAX, started: undefined, ghost: undefined });
    expect(trail.step({ ...input, now: 1199 }).health).toBe(MAX);
    const landed = trail.step({ ...input, now: 1200 });
    expect(landed).toMatchObject({ health: MAX - lost, started: 'slash', ghost: { from: MAX - lost, to: MAX } });
    expect(trail.step({ ...input, now: 1201 }).started).toBeUndefined();
  });

  it('keeps the lost strip for a moment, drains it to the new edge, and shakes the bar meanwhile', () => {
    const trail = new HealthBarTrail(MAX);
    const lost = MAX * 0.3;
    const input = { health: MAX - lost, maxHealth: MAX, hit: { at: 0, change: -lost }, impactMs: 0 };
    trail.step({ ...input, now: 0 });

    expect(trail.step({ ...input, now: GHOST_HOLD_MS - 1 }).ghost).toEqual({ from: MAX - lost, to: MAX });
    const half = trail.step({ ...input, now: GHOST_HOLD_MS + GHOST_DRAIN_MS / 2 }).ghost;
    expect(half?.to).toBeCloseTo(MAX - lost / 2);
    expect(trail.step({ ...input, now: GHOST_HOLD_MS + GHOST_DRAIN_MS }).ghost).toBeUndefined();
  });

  it('grows a big heal over its time and starts the plus signs at once', () => {
    const trail = new HealthBarTrail(5000);
    const input = { health: 8000, maxHealth: MAX, hit: { at: 0, change: 3000 }, impactMs: 0 };

    expect(trail.step({ ...input, now: 0 })).toMatchObject({ health: 5000, started: 'restore' });
    const middle = trail.step({ ...input, now: HEAL_MS / 2 }).health;
    expect(middle).toBeGreaterThan(6500);
    expect(middle).toBeLessThan(8000);
    expect(trail.step({ ...input, now: HEAL_MS }).health).toBe(8000);
  });

  it('shows nothing for a change that no hit told of', () => {
    const trail = new HealthBarTrail(MAX);
    expect(trail.step({ health: 1000, maxHealth: MAX, hit: undefined, impactMs: 0, now: 0 })).toMatchObject({
      health: 1000, started: undefined, ghost: undefined,
    });
  });
});
