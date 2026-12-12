import { describe, expect, it } from 'vitest';
import {
  CameraFocus, DOUBLE_PRESS_MS, EDGE_RELEASE_SHARE, EDGE_SHARE, PAN_PIXELS_PER_SECOND,
} from '../src/render/cameraFocus.js';

const SPACE = { screen: { width: 1000, height: 800 }, coveredBottom: 0, map: { width: 5000, height: 5000 }, zoom: 1 };

// a camera that has been looking at a character at (1000, 1000)
function started() {
  const camera = new CameraFocus();
  camera.update(0, { x: 1000, y: 1000 }, SPACE);
  return camera;
}

describe('CameraFocus', () => {
  it('looks at the character again in a new zone, unlocked as it was', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1000 + DOUBLE_PRESS_MS);
    camera.pointerAt({ x: 995, y: 400 });
    camera.update(2000, { x: 1000, y: 1000 }, SPACE);
    camera.pointerAt(undefined);
    camera.leaveZone();
    expect(camera.update(2100, { x: 300, y: 4000 }, SPACE)).toEqual({ x: 500, y: 4000 });
    expect(camera.isLocked).toBe(false);
  });


  it('lets the bottom edge of the map come up above the strip that the HUD covers, and no other edge', () => {
    const covered = { ...SPACE, coveredBottom: 200 };
    const camera = new CameraFocus();
    expect(camera.update(0, { x: 2500, y: 5000 }, covered)).toEqual({ x: 2500, y: 4800 });
    expect(new CameraFocus().update(0, { x: 2500, y: 5000 }, SPACE)).toEqual({ x: 2500, y: 4600 });
    expect(new CameraFocus().update(0, { x: 2500, y: 0 }, covered)).toEqual({ x: 2500, y: 400 });
  });

  it('is free where it was while the character is not on the ground, and follows it again when it is', () => {
    const camera = started();
    camera.pointerAt({ x: 995, y: 400 });
    const pushed = camera.update(100, undefined, SPACE);
    expect(pushed?.x).toBeGreaterThan(1000);
    camera.pointerAt(undefined);
    expect(camera.update(200, { x: 1500, y: 1500 }, SPACE)).toEqual({ x: 1500, y: 1500 });
  });

  it('shows nothing when the character was never on the ground', () => {
    expect(new CameraFocus().update(0, undefined, SPACE)).toBeUndefined();
  });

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

  it('goes with the mouse at the speed that the player set', () => {
    const camera = started();
    camera.panPixelsPerSecond = 400;
    camera.space(1000);
    camera.space(1100);
    camera.update(1200, { x: 1500, y: 1000 }, SPACE);
    camera.pointerAt({ x: 999, y: 400 });
    expect(camera.update(1300, { x: 1500, y: 1000 }, SPACE).x).toBeCloseTo(1000 + 400 * 0.1, 6);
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
    // inside the outer 20% is enough, and just outside it is not
    camera.pointerAt({ x: 1000 * 0.79, y: 400 });
    const still = camera.update(1600, { x: 1500, y: 1000 }, SPACE);
    expect(camera.update(1700, { x: 1500, y: 1000 }, SPACE)).toEqual(still);
    camera.pointerAt({ x: 1000 * 0.801, y: 400 });
    expect(camera.update(1800, { x: 1500, y: 1000 }, SPACE).x).toBeGreaterThan(still.x);
  });

  it('keeps pushing after the mouse leaves the edge, until it is farther in by the release share', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    camera.pointerAt({ x: 1000 * (1 - EDGE_SHARE) + 1, y: 400 });
    const first = camera.update(1200, { x: 1500, y: 1000 }, SPACE);
    expect(first.x).toBeGreaterThan(1000);
    // inside the release share: still pushing
    camera.pointerAt({ x: 1000 * (1 - EDGE_SHARE - EDGE_RELEASE_SHARE) + 1, y: 400 });
    const second = camera.update(1300, { x: 1500, y: 1000 }, SPACE);
    expect(second.x).toBeGreaterThan(first.x);
    // past it: stopped, and it takes the edge share again to start
    camera.pointerAt({ x: 1000 * (1 - EDGE_SHARE - EDGE_RELEASE_SHARE) - 1, y: 400 });
    expect(camera.update(1400, { x: 1500, y: 1000 }, SPACE)).toEqual(second);
    camera.pointerAt({ x: 1000 * (1 - EDGE_SHARE) - 1, y: 400 });
    expect(camera.update(1500, { x: 1500, y: 1000 }, SPACE)).toEqual(second);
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

  it('is kept where the screen shows only the map', () => {
    const camera = started();
    camera.space(1000);
    camera.space(1100);
    camera.pointerAt({ x: 0, y: 0 });
    let at = { x: 0, y: 0 };
    for (let now = 2000; now < 8000; now += 16) at = camera.update(now, { x: 1000, y: 1000 }, SPACE);
    expect(at).toEqual({ x: 500, y: 400 });
  });

  it('holds the middle of the screen half a screen from the edge of the map, locked or not', () => {
    const camera = new CameraFocus();
    // half a screen is 500 by 400 at a zoom of 1: a character at the corner is not followed there
    expect(camera.update(0, { x: 10, y: 20 }, SPACE)).toEqual({ x: 500, y: 400 });
    expect(camera.update(16, { x: 4990, y: 4990 }, SPACE)).toEqual({ x: 4500, y: 4600 });
    camera.space(1000);
    camera.space(1100);
    camera.pointerAt({ x: 999, y: 799 });
    for (let t = 1200; t < 20000; t += 100) camera.update(t, { x: 0, y: 0 }, SPACE);
    expect(camera.update(20000, { x: 0, y: 0 }, SPACE)).toEqual({ x: 4500, y: 4600 });
    camera.pointerAt({ x: 1, y: 1 });
    for (let t = 20100; t < 40000; t += 100) camera.update(t, { x: 0, y: 0 }, SPACE);
    expect(camera.update(40000, { x: 0, y: 0 }, SPACE)).toEqual({ x: 500, y: 400 });
  });

  it('follows from where it was held when it is unlocked, and counts the zoom in the half screen', () => {
    const camera = new CameraFocus();
    camera.update(0, { x: 10, y: 10 }, SPACE);
    camera.space(1000);
    camera.space(1100);
    expect(camera.update(1200, { x: 3000, y: 3000 }, SPACE)).toEqual({ x: 500, y: 400 });
    // at a zoom of 2 the screen shows half as much of the ground
    const zoomed = { ...SPACE, zoom: 2 };
    expect(new CameraFocus().update(0, { x: 10, y: 10 }, zoomed)).toEqual({ x: 250, y: 200 });
  });

  it('puts the middle of the map in the middle of the screen on an axis where the map is smaller', () => {
    const small = { screen: { width: 1000, height: 800 }, coveredBottom: 0, map: { width: 600, height: 5000 }, zoom: 1 };
    const camera = new CameraFocus();
    expect(camera.update(0, { x: 10, y: 2000 }, small)).toEqual({ x: 300, y: 2000 });
    expect(camera.update(16, { x: 590, y: 2000 }, small)).toEqual({ x: 300, y: 2000 });
  });
});
