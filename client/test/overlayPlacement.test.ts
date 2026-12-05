import { describe, expect, it } from 'vitest';
import { overlaySpot } from '../src/ui/overlayPlacement.js';

const SCREEN = { width: 1000, height: 800 };
const OVERLAY = { width: 400, height: 300 };

describe('where an overlay stands', () => {
  it('is in the middle across, and in the middle of the space over the HUD down', () => {
    expect(overlaySpot(SCREEN, 700, OVERLAY, { x: 0, y: 0 })).toEqual({ left: 300, top: 200, offset: { x: 0, y: 0 } });
  });

  it('is moved by its offset', () => {
    expect(overlaySpot(SCREEN, 700, OVERLAY, { x: -120, y: 50 })).toEqual({
      left: 180, top: 250, offset: { x: -120, y: 50 },
    });
  });

  it('is held inside the screen, and the offset with it', () => {
    expect(overlaySpot(SCREEN, 700, OVERLAY, { x: 900, y: -900 })).toEqual({
      left: 600, top: 0, offset: { x: 300, y: -200 },
    });
    expect(overlaySpot(SCREEN, 700, OVERLAY, { x: 0, y: 900 })).toEqual({
      left: 300, top: 500, offset: { x: 0, y: 300 },
    });
  });

  it('stands at the top when the space over the HUD is smaller than it', () => {
    expect(overlaySpot(SCREEN, 200, OVERLAY, { x: 0, y: 0 })).toEqual({ left: 300, top: 0, offset: { x: 0, y: 0 } });
  });

  it('stands at the top left when it is larger than the screen', () => {
    expect(overlaySpot({ width: 300, height: 200 }, 150, OVERLAY, { x: 40, y: 40 })).toEqual({
      left: 0, top: 0, offset: { x: 50, y: 0 },
    });
  });
});
