import { describe, expect, it } from 'vitest';
import {
  DEFAULT_HIT_TINT, FLASH_PEAK, HEAVY_SHARE, HIT_FEEL, hitTintOf, hitWeightOf, MEDIUM_SHARE, flashOf, pushOf, shakeOf,
} from '../src/render/hitFeel.js';

describe('how hard a blow was', () => {
  it('goes by the share of the maximum health that it took', () => {
    expect(hitWeightOf(-100, 10000)).toBe('light');
    expect(hitWeightOf(-10000 * MEDIUM_SHARE, 10000)).toBe('medium');
    expect(hitWeightOf(-10000 * HEAVY_SHARE + 1, 10000)).toBe('medium');
    expect(hitWeightOf(-10000 * HEAVY_SHARE, 10000)).toBe('heavy');
  });

  it('is light for a target with no maximum health', () => {
    expect(hitWeightOf(-500, 0)).toBe('light');
  });

  it('draws every skill in the default colour until it has one of its own', () => {
    expect(hitTintOf(1)).toBe(DEFAULT_HIT_TINT);
  });
});

describe('what a blow feels like', () => {
  it('whitens the body at the blow and fades to none in its time', () => {
    expect(flashOf('heavy', 0)).toBeCloseTo(FLASH_PEAK);
    expect(flashOf('heavy', HIT_FEEL.heavy.flashMs / 2)).toBeCloseTo(FLASH_PEAK / 2);
    expect(flashOf('heavy', HIT_FEEL.heavy.flashMs)).toBe(0);
    expect(flashOf('heavy', -1)).toBe(0);
  });

  it('pushes the body back to its farthest in the middle and home again at the end', () => {
    expect(pushOf('medium', 0)).toBeCloseTo(0);
    expect(pushOf('medium', HIT_FEEL.medium.pushMs / 2)).toBeCloseTo(HIT_FEEL.medium.pushPx);
    expect(pushOf('medium', HIT_FEEL.medium.pushMs)).toBe(0);
  });

  it('shakes the screen more for a heavy blow, and not at all when it is over', () => {
    const reach = (weight: 'light' | 'heavy'): number => {
      let most = 0;
      for (let age = 0; age < HIT_FEEL[weight].shakeMs; age++) most = Math.max(most, Math.abs(shakeOf(weight, age).x));
      return most;
    };
    expect(reach('heavy')).toBeGreaterThan(reach('light'));
    expect(shakeOf('heavy', HIT_FEEL.heavy.shakeMs)).toEqual({ x: 0, y: 0 });
  });
});
