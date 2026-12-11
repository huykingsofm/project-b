import { describe, expect, it } from 'vitest';
import { DEFAULT_SOUND, Preferences, type KeptPreferences } from '../src/app/preferences.js';
import { PAN_PIXELS_PER_SECOND, PAN_SPEED } from '../src/render/cameraFocus.js';

describe('the preferences of the player', () => {
  it('start with the speed of the camera and the keys of the start when nothing was kept', () => {
    const preferences = new Preferences({ load: () => undefined, save: () => undefined }, 'vi');

    expect(preferences.panPixelsPerSecond).toBe(PAN_PIXELS_PER_SECOND);
    expect(preferences.keys.keyOf({ row: 'skill', index: 0 })).toBe('q');
  });

  it('keep each change at once and tell it', () => {
    const saved: KeptPreferences[] = [];
    let told = 0;
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) }, 'vi');
    preferences.onChange(() => told++);

    preferences.setPanSpeed(1200);
    preferences.bindKey({ row: 'usable', index: 0 }, 'z');

    expect(told).toBe(2);
    expect(saved.at(-1)).toEqual({
      language: 'vi',
      panPixelsPerSecond: 1200,
      keys: { skill: ['q', 'w', 'e', 'r', 't', 'y'], usable: ['z', '2', '3', '4', '5', '6'] },
      sound: DEFAULT_SOUND,
      showBubbles: true,
      overlays: {},
    });
  });

  it('show the bubbles at the start, and keep the choice to hide them', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) }, 'vi');

    expect(preferences.showBubbles).toBe(true);
    preferences.setShowBubbles(false);

    expect(saved.at(-1)?.showBubbles).toBe(false);
    expect(new Preferences({ load: () => saved.at(-1), save: () => undefined }, 'vi').showBubbles).toBe(false);
  });

  it('keep a slot that was left with no key', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) }, 'vi');

    preferences.clearKey({ row: 'skill', index: 5 });

    expect(saved.at(-1)?.keys.skill).toEqual(['q', 'w', 'e', 'r', 't', '']);
  });

  it('keep nothing for a key that is refused', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) }, 'vi');

    expect(preferences.bindKey({ row: 'usable', index: 0 }, 'q')).toMatchObject({ reason: 'taken' });

    expect(saved).toEqual([]);
  });

  it('hold the speed of the camera in its range', () => {
    const preferences = new Preferences({ load: () => undefined, save: () => undefined }, 'vi');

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
    const preferences = new Preferences({ load: () => kept, save: () => undefined }, 'vi');

    expect(preferences.panPixelsPerSecond).toBe(600);
    expect(preferences.keys.slotOf('z')).toEqual({ row: 'skill', index: 0 });
  });

  it('start with the sound of the start, and keep a change of it', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) }, 'vi');

    expect(preferences.sound).toEqual({ masterVolume: 0.8, musicVolume: 0.6, soundEffectsVolume: 0.7, muted: false });

    preferences.setSound({ masterVolume: 0.5, musicVolume: 1, soundEffectsVolume: 0.2, muted: true });

    expect(saved.at(-1)?.sound).toEqual({ masterVolume: 0.5, musicVolume: 1, soundEffectsVolume: 0.2, muted: true });
  });

  it('take the sound of the start for each value that was kept wrong, and hold a volume from 0 to 1', () => {
    const preferences = new Preferences({
      load: () => ({ sound: { masterVolume: 'loud', musicVolume: 3, soundEffectsVolume: 'x', muted: 1 } }),
      save: () => undefined,
    }, 'vi');

    expect(preferences.sound).toEqual({ masterVolume: 0.8, musicVolume: 1, soundEffectsVolume: 0.7, muted: false });

    preferences.setSound({ masterVolume: -1, musicVolume: Number.NaN, soundEffectsVolume: 2, muted: true });

    expect(preferences.sound).toEqual({ masterVolume: 0, musicVolume: 0.6, soundEffectsVolume: 1, muted: true });
  });

  it('keep the language that the player chose, and start from the first one when none was kept', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => ({ language: 'xx' }), save: (kept) => saved.push(kept) }, 'en');
    expect(preferences.language).toBe('en');
    preferences.setLanguage('vi');
    preferences.setLanguage('xx');
    expect(preferences.language).toBe('vi');
    expect(saved.map((kept) => kept.language)).toEqual(['vi']);
    expect(new Preferences({ load: () => ({ language: 'vi' }), save: () => undefined }, 'en').language).toBe('vi');
  });

  it('keep how far each overlay was moved, and start it in its middle', () => {
    const saved: KeptPreferences[] = [];
    const preferences = new Preferences({ load: () => undefined, save: (kept) => saved.push(kept) }, 'vi');

    expect(preferences.overlayOffset('settings')).toEqual({ x: 0, y: 0 });
    preferences.setOverlayOffset('settings', { x: -40, y: 25 });

    expect(preferences.overlayOffset('settings')).toEqual({ x: -40, y: 25 });
    expect(saved.at(-1)?.overlays).toEqual({ settings: { x: -40, y: 25 } });
  });

  it('read again the offsets of the overlays that were kept, leaving out one that is wrong', () => {
    const preferences = new Preferences({
      load: () => ({ overlays: { items: { x: 12, y: -8 }, settings: { x: 'far', y: 1 }, broken: 3 } }),
      save: () => undefined,
    }, 'vi');

    expect(preferences.overlayOffset('items')).toEqual({ x: 12, y: -8 });
    expect(preferences.overlayOffset('settings')).toEqual({ x: 0, y: 0 });
  });
});
