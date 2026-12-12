import type { Point } from '../world/geometry.js';

// What the camera looks at. It is locked on the player's character at first. Space twice in a row
// within DOUBLE_PRESS_MS unlocks it, and again locks it. Unlocked, the camera goes where the mouse
// pushes it, near the edge of the screen, and one space takes it back to the character without locking
// it; locked, one space does nothing.
//
// Whatever it is looking at, the screen shows nothing outside the map: the middle of the screen is held
// half a screen from each edge of the map, and the middle of the map for an axis on which the map is
// smaller than the screen. The strip at the bottom of the screen that the HUD covers is not counted as
// screen: the bottom edge of the map can come up above it, where the ground can be clicked.

// DOUBLE_PRESS_MS is the longest time between two presses of space that make a double press.
export const DOUBLE_PRESS_MS = 300;
// EDGE_SHARE is how much of the screen, at each side, pushes the camera when the mouse is in it: the
// mouse need not touch the edge, it is enough that it is in the outer part (the last 20%).
export const EDGE_SHARE = 0.2;
// EDGE_RELEASE_SHARE is how much farther in, at each side, the mouse must go to stop a push that
// began: the push holds from EDGE_SHARE until the mouse is EDGE_RELEASE_SHARE past it (the last
// 25%), so a mouse that hovers at the border does not start and stop the camera.
export const EDGE_RELEASE_SHARE = 0.05;
// PAN_PIXELS_PER_SECOND is how fast the camera goes when it is pushed, on the screen, until the
// player sets another speed (panPixelsPerSecond).
export const PAN_PIXELS_PER_SECOND = 900;
// PAN_SPEED is the range of the speed that the player can set, in pixels of the screen a second,
// and the step of the slider.
export const PAN_SPEED = { min: 300, max: 2000, step: 50 } as const;
// RECENTER_MS is how long the camera takes to come back to the character: it goes to where the
// character is as it comes, and stays there when it has come, so it does not follow it after.
const RECENTER_MS = 180;
// the longest time that a frame moves the camera by, so that a frame that came late does not throw it
const FRAME_LIMIT_MS = 100;

interface CameraSpace {
  // width and height of the screen, in pixels
  screen: { width: number; height: number };
  // coveredBottom is the height of the strip at the bottom of the screen that the HUD covers, in pixels
  coveredBottom: number;
  // the size of the map, in the pixels of the ground (the zoom of the ground, not of the camera)
  map: { width: number; height: number };
  // zoom is how much the camera enlarges the ground
  zoom: number;
}

export class CameraFocus {
  // panPixelsPerSecond is how fast the camera goes when it is pushed, on the screen
  panPixelsPerSecond = PAN_PIXELS_PER_SECOND;
  private locked = true;
  private focus: Point | undefined;
  // recentering is the way back to the character that is on: where the camera was and when it began
  private recentering: { from: Point; at: number } | undefined;
  private lastSpaceAt = Number.NEGATIVE_INFINITY;
  private lastFrameAt: number | undefined;
  private pointer: Point | undefined;
  // pushing is the way that the camera is pushed on each axis, kept to hold a push until the release
  private pushing: Point = { x: 0, y: 0 };

  // isLocked says whether the camera follows the character.
  get isLocked(): boolean {
    return this.locked;
  }

  // space is a press of the space key at the time: twice within DOUBLE_PRESS_MS changes between locked
  // and unlocked; once takes an unlocked camera back to the character.
  space(now: number): void {
    if (now - this.lastSpaceAt <= DOUBLE_PRESS_MS) {
      this.lastSpaceAt = Number.NEGATIVE_INFINITY;
      this.locked = !this.locked;
      this.recentering = undefined;
      return;
    }
    this.lastSpaceAt = now;
    if (!this.locked && this.focus !== undefined) {
      this.recentering = { from: { x: this.focus.x, y: this.focus.y }, at: now };
    }
  }

  // jumpTo takes the camera to a place, in the pixels of the ground, at once: it is not locked on the
  // character any more, or it would go back to it. It is held inside the map as any place it looks at.
  jumpTo(place: Point): void {
    this.locked = false;
    this.focus = { x: place.x, y: place.y };
    this.recentering = undefined;
  }

  // leaveZone forgets where the camera looked: the place was of the ground of the zone that is left, and
  // means nothing on the next. The camera looks at the character on the first frame there, and goes on
  // locked or unlocked as it was.
  leaveZone(): void {
    this.focus = undefined;
    this.recentering = undefined;
  }

  // pointerAt is where the mouse is on the screen, or nothing when it is out of the canvas.
  pointerAt(point: Point | undefined): void {
    this.pointer = point;
  }

  // update is the place of the ground, in pixels, that the middle of the screen shows at the time, for
  // a character at `self`. A character that is not on the ground (it died, and waits to come back)
  // has the camera free where it was, to be pushed as an unlocked one is; nothing when it never
  // looked at anything.
  update(now: number, self: Point, space: CameraSpace): Point;
  update(now: number, self: Point | undefined, space: CameraSpace): Point | undefined;
  update(now: number, self: Point | undefined, space: CameraSpace): Point | undefined {
    const elapsed = this.lastFrameAt === undefined ? 0 : Math.min(FRAME_LIMIT_MS, Math.max(0, now - this.lastFrameAt));
    this.lastFrameAt = now;
    if (self !== undefined && (this.locked || this.focus === undefined)) {
      this.focus = within({ x: self.x, y: self.y }, space);
      this.recentering = undefined;
      return { x: this.focus.x, y: this.focus.y };
    }
    if (this.focus === undefined) return undefined;
    const focus = this.focus;
    const push = this.push(space.screen);
    if (push.x !== 0 || push.y !== 0) {
      this.recentering = undefined;
      const step = (this.panPixelsPerSecond * elapsed) / 1000 / space.zoom;
      focus.x += push.x * step;
      focus.y += push.y * step;
    } else if (this.recentering !== undefined && self !== undefined) {
      const { from, at } = this.recentering;
      const progress = Math.min(1, Math.max(0, (now - at) / RECENTER_MS));
      const eased = 1 - (1 - progress) ** 3;
      focus.x = from.x + (self.x - from.x) * eased;
      focus.y = from.y + (self.y - from.y) * eased;
      if (progress >= 1) this.recentering = undefined;
    }
    const kept = within(focus, space);
    focus.x = kept.x;
    focus.y = kept.y;
    return { x: focus.x, y: focus.y };
  }

  // push is the way that the mouse pushes the camera: -1, 0 or 1 on each axis. A push that began holds
  // until the mouse is EDGE_RELEASE_SHARE farther in than where it began.
  private push(screen: { width: number; height: number }): Point {
    const pointer = this.pointer;
    if (pointer === undefined) {
      this.pushing = { x: 0, y: 0 };
      return this.pushing;
    }
    const side = (at: number, size: number, held: number): number => {
      const reach = held === 0 ? EDGE_SHARE : EDGE_SHARE + EDGE_RELEASE_SHARE;
      return at <= size * reach && held <= 0 ? -1 : at >= size * (1 - reach) && held >= 0 ? 1 : 0;
    };
    this.pushing = {
      x: side(pointer.x, screen.width, this.pushing.x),
      y: side(pointer.y, screen.height, this.pushing.y),
    };
    return this.pushing;
  }
}

// within is the place nearest to `focus` that the camera may look at: one where the screen shows
// nothing outside the map. A map that is smaller than the screen on an axis is centred on it.
function within(focus: Point, space: CameraSpace): Point {
  return { x: keep(focus.x, space.map.width, space.screen.width / space.zoom, 0),
    y: keep(focus.y, space.map.height, space.screen.height / space.zoom, space.coveredBottom / space.zoom) };
}

// keep is `at` held so that a view `view` wide, centred on it, stays inside a map `map` wide, but for
// `covered` at its far end, which the view may go past because something covers it.
function keep(at: number, map: number, view: number, covered: number): number {
  if (view >= map) return map / 2;
  return Math.min(map - view / 2 + covered, Math.max(view / 2, at));
}
