import { describe, expect, it } from 'vitest';
import { Overlays, type Overlay } from '../src/ui/overlays.js';

function anOverlay(): Overlay {
  let open = false;
  return {
    get isOpen() {
      return open;
    },
    open: () => {
      open = true;
    },
    close: () => {
      open = false;
    },
  };
}

describe('the overlays', () => {
  it('open one in place of the one that was open, so two are never open', () => {
    const bag = anOverlay();
    const settings = anOverlay();
    const overlays = new Overlays([bag, settings]);

    overlays.toggle(settings);
    overlays.toggle(bag);

    expect([bag.isOpen, settings.isOpen]).toEqual([true, false]);
  });

  it('close the one that is open when its own key is pressed again', () => {
    const bag = anOverlay();
    const overlays = new Overlays([bag, anOverlay()]);

    overlays.toggle(bag);
    overlays.toggle(bag);

    expect(bag.isOpen).toBe(false);
  });

  it('close the one that is open and say so, or say that none was', () => {
    const bag = anOverlay();
    const overlays = new Overlays([bag, anOverlay()]);
    overlays.toggle(bag);

    expect(overlays.closeOpen()).toBe(true);
    expect(bag.isOpen).toBe(false);
    expect(overlays.closeOpen()).toBe(false);
  });
});
