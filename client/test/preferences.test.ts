import { describe, expect, it } from 'vitest';
import { Preferences, type KeptPreferences } from '../src/app/preferences.js';
import { PAN_PIXELS_PER_SECOND, PAN_SPEED } from '../src/render/cameraFocus.js';

describe('the preferences of the player', () => {
  it('start with the speed of the camera and the keys of the start when nothing was kept', () => {
    const preferences = new Preferences({ load: () => undefined, save: () => undefined });

    expect(preferences.panPixelsPerSecond).toBe(PAN_PIXELS_PER_SECOND);
    expect(preferences.keys.keyOf({ row: 'skill', index: 0 })).toBe('q');
  });

  it('keep each change at once and tell it', () => {
    const saved: KeptPreferences[] = [];
    let told = 0;
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) });
    preferences.onChange(() => told++);

    preferences.setPanSpeed(1200);
    preferences.bindKey({ row: 'usable', index: 0 }, 'z');

    expect(told).toBe(2);
    expect(saved.at(-1)).toEqual({
      panPixelsPerSecond: 1200,
      keys: { skill: ['q', 'w', 'e', 'r', 't', 'y'], usable: ['z', '2', '3', '4', '5', '6'] },
    });
  });

  it('keep a slot that was left with no key', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) });

    preferences.clearKey({ row: 'skill', index: 5 });

    expect(saved.at(-1)?.keys.skill).toEqual(['q', 'w', 'e', 'r', 't', '']);
  });

  it('keep nothing for a key that is refused', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) });

    expect(preferences.bindKey({ row: 'usable', index: 0 }, 'q')).toMatchObject({ reason: 'taken' });

    expect(saved).toEqual([]);
  });

  it('hold the speed of the camera in its range', () => {
    const preferences = new Preferences({ load: () => undefined, save: () => undefined });

    preferences.setPanSpeed(10);
    expect(preferences.panPixelsPerSecond).toBe(PAN_SPEED.min);
    preferences.setPanSpeed(99_999);
    expect(preferences.panPixelsPerSecond).toBe(PAN_SPEED.max);
  });

  it('start from what was kept', () => {
    const kept = {
      panPixelsPerSecond: 600,
      keys: { skill: ['z', 'x', 'c', 'v', 'g', 'h'], usable: ['1', '2', '3', '4', '5', '6'] },
    };
    const preferences = new Preferences({ load: () => kept, save: () => undefined });

    expect(preferences.panPixelsPerSecond).toBe(600);
    expect(preferences.keys.slotOf('z')).toEqual({ row: 'skill', index: 0 });
  });
});
