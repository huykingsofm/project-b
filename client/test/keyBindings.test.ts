import { describe, expect, it } from 'vitest';
import { DEFAULT_KEYS, KeyBindings, keyLabel, NO_KEY } from '../src/game/keyBindings.js';

describe('the keys of the slots', () => {
  it('start as Q to Y for the skills and 1 to 6 for the items that are used', () => {
    const keys = new KeyBindings();

    expect(keys.current).toEqual({ skill: [...DEFAULT_KEYS.skill], usable: [...DEFAULT_KEYS.usable] });
    expect(keys.slotOf('e')).toEqual({ row: 'skill', index: 2 });
    expect(keys.slotOf('4')).toEqual({ row: 'usable', index: 3 });
    expect(keys.slotOf('z')).toBeUndefined();
  });

  it('give a free key to a slot, which then no longer answers to its old key', () => {
    const keys = new KeyBindings();

    expect(keys.bind({ row: 'skill', index: 0 }, 'z')).toBeUndefined();

    expect(keys.slotOf('z')).toEqual({ row: 'skill', index: 0 });
    expect(keys.slotOf('q')).toBeUndefined();
  });

  it.each([
    ['a key that another slot has', 'w', { reason: 'taken', by: { row: 'skill', index: 1 } }],
    ['a key of the other row', '1', { reason: 'taken', by: { row: 'usable', index: 0 } }],
    ['the key of the normal attack', 'a', { reason: 'fixed' }],
    ['the key of the seclusion', 'm', { reason: 'fixed' }],
    ['the key of the settings', 'escape', { reason: 'fixed' }],
    ['the key of the camera', ' ', { reason: 'fixed' }],
    ['a key with a name', 'arrowup', { reason: 'unusable' }],
  ])('refuse %s and keep the key the slot had', (_name, key, refusal) => {
    const keys = new KeyBindings();

    expect(keys.bind({ row: 'skill', index: 0 }, key)).toEqual(refusal);

    expect(keys.keyOf({ row: 'skill', index: 0 })).toBe('q');
  });

  it('take a slot its own key again with no refusal', () => {
    expect(new KeyBindings().bind({ row: 'usable', index: 2 }, '3')).toBeUndefined();
  });

  it('leave a slot with no key, which no key reaches, until one is set again', () => {
    const keys = new KeyBindings();

    keys.clear({ row: 'skill', index: 1 });

    expect(keys.keyOf({ row: 'skill', index: 1 })).toBe(NO_KEY);
    expect(keys.slotOf('w')).toBeUndefined();
    expect(keys.slotOf(NO_KEY)).toBeUndefined();
    expect(keys.bind({ row: 'skill', index: 0 }, 'w')).toBeUndefined();
    expect(keys.bind({ row: 'skill', index: 1 }, 'z')).toBeUndefined();
    expect(keys.slotOf('z')).toEqual({ row: 'skill', index: 1 });
  });

  it('give every slot its key of the start when they are reset', () => {
    const keys = new KeyBindings();
    keys.bind({ row: 'usable', index: 0 }, 'z');

    keys.reset();

    expect(keys.keyOf({ row: 'usable', index: 0 })).toBe('1');
  });

  it('take the keys that were kept with several slots that have none', () => {
    const kept = { skill: ['', 'x', '', 'v', 'g', 'h'], usable: ['1', '', '3', '4', '5', '6'] };

    expect(new KeyBindings(kept).current).toEqual(kept);
  });

  it('take the keys that were kept when they are all valid', () => {
    const kept = { skill: ['z', 'x', 'c', 'v', 'g', 'h'], usable: ['1', '2', '3', '4', '5', '6'] };

    expect(new KeyBindings(kept).current).toEqual(kept);
  });

  it.each([
    ['nothing', undefined],
    ['a row too short', { skill: ['z'], usable: ['1', '2', '3', '4', '5', '6'] }],
    ['a key twice', { skill: ['z', 'z', 'c', 'v', 'g', 'h'], usable: ['1', '2', '3', '4', '5', '6'] }],
    ['a fixed key', { skill: ['a', 'x', 'c', 'v', 'g', 'h'], usable: ['1', '2', '3', '4', '5', '6'] }],
    ['a key that is no text', { skill: [1, 'x', 'c', 'v', 'g', 'h'], usable: ['1', '2', '3', '4', '5', '6'] }],
  ])('start from the keys of the start when what was kept has %s', (_name, kept) => {
    expect(new KeyBindings(kept).current).toEqual({ skill: [...DEFAULT_KEYS.skill], usable: [...DEFAULT_KEYS.usable] });
  });

  it('are written in upper case, with Esc and Space by name', () => {
    expect([keyLabel('q'), keyLabel('escape'), keyLabel(' '), keyLabel('1'), keyLabel(NO_KEY)])
      .toEqual(['Q', 'Esc', 'Space', '1', '']);
  });
});
