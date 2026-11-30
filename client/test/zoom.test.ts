import { describe, expect, it } from 'vitest';
import { ZOOM_MAX, ZOOM_MIN, wheelFactor, zoomedBy } from '../src/render/zoom.js';

describe('the zoom', () => {
  it('stays between its limits', () => {
    expect(zoomedBy(1, 100)).toBe(ZOOM_MAX);
    expect(zoomedBy(1, 0.001)).toBe(ZOOM_MIN);
    expect(zoomedBy(1, 1.28)).toBeCloseTo(1.28);
  });

  it('zooms in when the wheel goes forward, and out when it goes back', () => {
    expect(wheelFactor(-100)).toBeGreaterThan(1);
    expect(wheelFactor(100)).toBeLessThan(1);
    expect(wheelFactor(-100) * wheelFactor(100)).toBeCloseTo(1);
  });
});
