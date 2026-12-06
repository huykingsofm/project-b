import { describe, expect, it } from 'vitest';
import { bandToward, outlineOf } from '../src/game/skillArea.js';

const caster = { x: 100, y: 100 };

describe('bandToward', () => {
  it('turns a band toward the point that is aimed, from its start to its end', () => {
    expect(bandToward(caster, { x: 100, y: 0 }, 42, 443, 42)).toEqual({
      shape: 'band', from: { x: 100, y: 58 }, to: { x: 100, y: -343 }, radiusUnits: 42,
    });
  });

  it('points a band to the right when the point is where the caster stands', () => {
    expect(bandToward(caster, caster, 0, 10, 2)).toEqual({
      shape: 'band', from: caster, to: { x: 110, y: 100 }, radiusUnits: 2,
    });
  });
});

describe('outlineOf', () => {
  it('goes around a circle at its radius', () => {
    const outline = outlineOf({ shape: 'circle', at: caster, radiusUnits: 30 });

    for (const point of outline) expect(Math.hypot(point.x - 100, point.y - 100)).toBeCloseTo(30);
  });

  it('keeps a band within its radius of the line between its ends, and reaches past each end', () => {
    const outline = outlineOf({ shape: 'band', from: { x: 0, y: 0 }, to: { x: 100, y: 0 }, radiusUnits: 10 });

    for (const point of outline) {
      const nearest = { x: Math.min(100, Math.max(0, point.x)), y: 0 };
      expect(Math.hypot(point.x - nearest.x, point.y - nearest.y)).toBeCloseTo(10);
    }
    expect(Math.max(...outline.map((point) => point.x))).toBeCloseTo(110);
    expect(Math.min(...outline.map((point) => point.x))).toBeCloseTo(-10);
  });
});
