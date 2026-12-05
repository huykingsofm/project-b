import { describe, expect, it } from 'vitest';
import { areaOnGround, outlineOf } from '../src/game/skillArea.js';

const caster = { x: 100, y: 100 };

describe('areaOnGround', () => {
  it('turns a line toward the point that is aimed, from its start to its end', () => {
    const line = { shape: 'line', startUnits: 42, endUnits: 443, radiusUnits: 42 } as const;

    expect(areaOnGround(line, caster, { x: 100, y: 0 }, 443)).toEqual({
      shape: 'band', from: { x: 100, y: 58 }, to: { x: 100, y: -343 }, radiusUnits: 42,
    });
  });

  it('points a line to the right when the point is where the caster stands', () => {
    const line = { shape: 'line', startUnits: 0, endUnits: 10, radiusUnits: 2 } as const;

    expect(areaOnGround(line, caster, caster, 10)).toEqual({
      shape: 'band', from: caster, to: { x: 110, y: 100 }, radiusUnits: 2,
    });
  });

  it('puts a circle at the point that is aimed when it is in the range', () => {
    const area = { shape: 'at_point', radiusUnits: 30 } as const;

    expect(areaOnGround(area, caster, { x: 150, y: 100 }, 200)).toEqual({
      shape: 'circle', at: { x: 150, y: 100 }, radiusUnits: 30,
    });
  });

  it('holds a circle at the edge of the range when the point is past it', () => {
    const area = { shape: 'at_point', radiusUnits: 30 } as const;

    expect(areaOnGround(area, caster, { x: 100, y: 900 }, 200)).toEqual({
      shape: 'circle', at: { x: 100, y: 300 }, radiusUnits: 30,
    });
  });

  it('puts a circle around the caster wherever the point is', () => {
    const area = { shape: 'around_caster', radiusUnits: 80 } as const;

    expect(areaOnGround(area, caster, { x: 500, y: 500 }, 200)).toEqual({
      shape: 'circle', at: caster, radiusUnits: 80,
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
