import { describe, expect, it } from 'vitest';
import { blockContextMenu, blockToolKeys, opensTools } from '../src/input/browserTools.js';

const press = (key: string, held: Partial<Record<'ctrlKey' | 'shiftKey' | 'altKey' | 'metaKey', boolean>> = {}) =>
  ({ key, ctrlKey: false, shiftKey: false, altKey: false, metaKey: false, ...held });

describe('opensTools', () => {
  it('knows the keys that open the tools of the browser', () => {
    expect(opensTools(press('F12'))).toBe(true);
    expect(opensTools(press('I', { ctrlKey: true, shiftKey: true }))).toBe(true);
    expect(opensTools(press('j', { ctrlKey: true, shiftKey: true }))).toBe(true);
    expect(opensTools(press('c', { metaKey: true, altKey: true }))).toBe(true);
    expect(opensTools(press('u', { ctrlKey: true }))).toBe(true);
  });

  it('leaves the other keys, and the keys of the game, alone', () => {
    expect(opensTools(press('i'))).toBe(false);
    expect(opensTools(press('v', { ctrlKey: true }))).toBe(false);
    expect(opensTools(press('c', { ctrlKey: true }))).toBe(false);
    expect(opensTools(press('u'))).toBe(false);
    expect(opensTools(press(' '))).toBe(false);
    expect(opensTools(press('F11'))).toBe(false);
  });
});

describe('blocking the browser', () => {
  const event = (type: string, extra: object = {}): Event => Object.assign(new Event(type, { cancelable: true }), extra);

  it('cancels the menu of the right button, and no key, and stops when it is told to', () => {
    const target = new EventTarget();
    const stop = blockContextMenu(target);
    const menu = event('contextmenu');
    const f12 = event('keydown', press('F12'));
    target.dispatchEvent(menu);
    target.dispatchEvent(f12);

    expect([menu.defaultPrevented, f12.defaultPrevented]).toEqual([true, false]);
    stop();
    const after = event('contextmenu');
    target.dispatchEvent(after);
    expect(after.defaultPrevented).toBe(false);
  });

  it('cancels the keys of the tools and not the others, and stops when it is told to', () => {
    const target = new EventTarget();
    const stop = blockToolKeys(target);
    const f12 = event('keydown', press('F12'));
    const paste = event('keydown', press('v', { ctrlKey: true }));
    target.dispatchEvent(f12);
    target.dispatchEvent(paste);

    expect([f12.defaultPrevented, paste.defaultPrevented]).toEqual([true, false]);
    stop();
    const after = event('keydown', press('F12'));
    target.dispatchEvent(after);
    expect(after.defaultPrevented).toBe(false);
  });
});
