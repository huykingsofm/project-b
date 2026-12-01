import { describe, expect, it } from 'vitest';
import { appearanceOf } from '../src/render/appearance.js';
import { bodyRegion } from '../src/render/bodyLayout.js';
import { CAST_MS, RUN_STRIDE, STRIDE, poseOf } from '../src/render/pose.js';

const STILL = { travel: 0, moving: false, castAge: undefined, seconds: 0, phase: 0 };

describe('poseOf', () => {
  it('stands with the breath: four poses over a turn', () => {
    const lifts = [0.125, 0.375, 0.625, 0.875].map((turn) => poseOf({ ...STILL, seconds: turn / 1.3 }).lift);
    expect(lifts.map((lift) => Math.round(lift * 1e6) / 1e6)).toEqual([0, -1, -2, -1]);
  });

  it('walks with each foot by itself: on the ground and back, then lifted and swung forward', () => {
    const at = (turn: number) => poseOf({ ...STILL, moving: true, travel: turn * STRIDE });
    const start = at(0);
    expect(start.sweep).toBeCloseTo(3, 6);
    expect(start.feet?.[0]).toEqual([9, 0]);
    expect(start.feet?.[1]?.[0]).toBeCloseTo(-9, 6);
    expect(start.feet?.[1]?.[1]).toBeCloseTo(0, 6);
    // a quarter turn: the first foot is under the body, the other is at the top of its swing
    const quarter = at(0.25);
    expect(quarter.sweep).toBeCloseTo(0, 6);
    expect(quarter.feet?.[0]?.[0]).toBeCloseTo(0, 6);
    expect(quarter.feet?.[1]?.[0]).toBeCloseTo(0, 6);
    expect(quarter.feet?.[1]?.[1]).toBeCloseTo(4, 6);
  });

  it('goes round from the end of the walk to its beginning without a jump', () => {
    const at = (turn: number) => poseOf({ ...STILL, moving: true, travel: turn * STRIDE });
    expect(at(1 - 1e-9).sweep).toBeCloseTo(at(0).sweep, 6);
    expect(at(1 - 1e-9).feet?.[0]?.[0]).toBeCloseTo(at(0).feet?.[0]?.[0] ?? NaN, 5);
    expect(at(3.25).sweep).toBeCloseTo(at(0.25).sweep, 6);
  });

  it('swings through seven poses while it attacks, whatever else it does', () => {
    const swings = Array.from({ length: 7 }, (_, i) =>
      poseOf({ ...STILL, moving: true, castAge: ((i + 0.5) / 7) * CAST_MS }).swing,
    );
    swings.forEach((swing, i) => expect(swing).toBeCloseTo([-0.52, -1.15, 0.76, 1.04, 0.7, 0.37, 0.14][i] ?? NaN, 6));
  });

  it('runs through its own eight poses, faster for the same way, when it is told to run', () => {
    const sweeps = Array.from({ length: 8 }, (_, i) =>
      poseOf({ ...STILL, moving: true, running: true, travel: ((i + 0.5) / 8) * RUN_STRIDE }).sweep,
    );
    sweeps.forEach((sweep, i) => expect(sweep).toBeCloseTo([0, 4, 7, 4, 0, -4, -7, -4][i] ?? NaN, 6));
    expect(poseOf({ ...STILL, moving: true, running: true, travel: 10 }).feet).toBeUndefined();
  });

  it('is over the attack when its time has passed', () => {
    expect(poseOf({ ...STILL, castAge: CAST_MS }).lean).toBe(0);
  });
});

describe('appearanceOf', () => {
  it('gives a character the same look every time, and the schools differ', () => {
    expect(appearanceOf(5n)).toEqual(appearanceOf(5n));
    const bases = new Set(Array.from({ length: 9 }, (_, i) => appearanceOf(BigInt(i)).hue));
    expect(bases.size).toBeGreaterThan(4);
  });

  it('gives a cape and a crown to every realm above the first, and none to the first', () => {
    const low = appearanceOf(0n);
    const high = appearanceOf(36n * 2n);
    expect([low.realm, low.cape, low.crown]).toEqual([0, -1, -1]);
    expect([high.realm, high.cape, high.crown]).toEqual([2, 5, 7]);
  });
});

describe('bodyRegion', () => {
  it('cuts the part of the sheet that lies in the cell, when the body is as big as the cell', () => {
    const region = bodyRegion(96, 0, 0, 96, 96);
    expect(region).toMatchObject({ x: 0, y: 10, width: 96, height: 86 });
  });

  it('cuts the legs of a body of 76 pixels from the lower part of the sheet', () => {
    const legs = bodyRegion(76, 0, 72, 48, 24);
    expect(legs.left).toBe(10);
    expect(legs.top).toBe(72);
    expect(legs.y).toBeGreaterThan(70);
    expect(legs.x).toBe(0);
  });
});
