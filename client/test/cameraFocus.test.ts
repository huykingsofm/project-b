import { describe, expect, it } from 'vitest';
import { CameraFocus, DOUBLE_PRESS_MS, EDGE_SHARE, PAN_PIXELS_PER_SECOND } from '../src/render/cameraFocus.js';

const SPACE = { screen: { width: 1000, height: 800 }, map: { width: 5000, height: 5000 }, zoom: 1 };

// a camera that has been looking at a character at (1000, 1000)
function started() {
  const camera = new CameraFocus();
  camera.update(0, { x: 1000, y: 1000 }, SPACE);
  return camera;
}

describe('CameraFocus', () => {
  it('follows the character at first', () => {
    const camera = started();
    expect(camera.isLocked).toBe(true);
    expect(camera.update(16, { x: 1200, y: 900 }, SPACE)).toEqual({ x: 1200, y: 900 });
  });

  it('unlocks with two spaces in a row, and locks again with two more', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1000 + DOUBLE_PRESS_MS);
    expect(camera.isLocked).toBe(false);
    camera.space(5000);
    camera.space(5100);
    expect(camera.isLocked).toBe(true);
  });

  it('takes two spaces that are too far apart for two single ones, and does nothing when it is locked', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1000 + DOUBLE_PRESS_MS + 1);
    expect(camera.isLocked).toBe(true);
    expect(camera.update(2000, { x: 1100, y: 1000 }, SPACE)).toEqual({ x: 1100, y: 1000 });
  });

  it('does not take three spaces for a second pair', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    camera.space(1200);
    expect(camera.isLocked).toBe(false);
  });

  it('stays where it is when it is unlocked, and goes with the mouse at the edge of the screen', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    expect(camera.update(1200, { x: 1500, y: 1000 }, SPACE)).toEqual({ x: 1000, y: 1000 });
    camera.pointerAt({ x: 999, y: 400 });
    const moved = camera.update(1300, { x: 1500, y: 1000 }, SPACE);
    expect(moved.x).toBeCloseTo(1000 + PAN_PIXELS_PER_SECOND * 0.1, 6);
    expect(moved.y).toBe(1000);
    camera.pointerAt({ x: 500, y: 400 });
    expect(camera.update(1400, { x: 1500, y: 1000 }, SPACE)).toEqual(moved);
    camera.pointerAt({ x: 500, y: 800 * EDGE_SHARE });
    expect(camera.update(1500, { x: 1500, y: 1000 }, SPACE).y).toBeLessThan(1000);
    // inside the outer 10% is enough, and just outside it is not
    camera.pointerAt({ x: 1000 * 0.89, y: 400 });
    const still = camera.update(1600, { x: 1500, y: 1000 }, SPACE);
    expect(camera.update(1700, { x: 1500, y: 1000 }, SPACE)).toEqual(still);
    camera.pointerAt({ x: 1000 * 0.901, y: 400 });
    expect(camera.update(1800, { x: 1500, y: 1000 }, SPACE).x).toBeGreaterThan(still.x);
  });

  it('comes back to the character with one space, and stays unlocked', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    camera.space(3000);
    let at = camera.update(3000, { x: 1500, y: 1400 }, SPACE);
    for (let now = 3016; now < 3600; now += 16) at = camera.update(now, { x: 1500, y: 1400 }, SPACE);
    expect(at).toEqual({ x: 1500, y: 1400 });
    expect(camera.isLocked).toBe(false);
    expect(camera.update(4000, { x: 1800, y: 1400 }, SPACE)).toEqual({ x: 1500, y: 1400 });
  });

  it('does not follow a character that goes on walking once it has come back', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    camera.space(3000);
    // the character walks the whole time, 10 pixels a frame
    let self = { x: 1500, y: 1400 };
    let at = camera.update(3000, self, SPACE);
    for (let now = 3016; now <= 3400; now += 16) {
      self = { x: self.x + 10, y: self.y };
      at = camera.update(now, self, SPACE);
    }
    const stopped = at;
    for (let now = 3416; now <= 4000; now += 16) {
      self = { x: self.x + 10, y: self.y };
      at = camera.update(now, self, SPACE);
    }
    expect(at).toEqual(stopped);
    expect(self.x - at.x).toBeGreaterThan(300);
  });

  it('is kept in the map', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    camera.pointerAt({ x: 0, y: 0 });
    let at = { x: 0, y: 0 };
    for (let now = 2000; now < 8000; now += 16) at = camera.update(now, { x: 1000, y: 1000 }, SPACE);
    expect(at).toEqual({ x: 0, y: 0 });
  });
});
