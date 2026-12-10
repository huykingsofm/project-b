import type { Point } from '../world/geometry.js';

// SmootherSettings say how a drawn character is brought back to where it should be. None of them is
// a distance or a time in units or milliseconds of its own: they are ticks, shares of the speed of
// the character, and a number of cells, so that what they mean follows the speed of the character
// and the size of the cell, whatever they are at the moment.
export interface SmootherSettings {
  // tauTicks is how many ticks it takes to take away the share 1 - 1/e of a small error
  tauTicks: number;
  // floor is the least share of its speed that the character is drawn at while the one it follows
  // walks: above 0, so that it never goes back
  floor: number;
  // extra is how much more than its speed the character may be drawn at to catch up
  extra: number;
  // snapUnits is how far off the character may be and still be brought back by walking; farther, it
  // is drawn where it should be at once
  snapUnits: number;
}

// smoothingFor is the settings of a world whose cell is `cellUnits` units: a difference of less than
// eight cells is walked away.
export function smoothingFor(cellUnits: number): SmootherSettings {
  return { tauTicks: 3, floor: 0.5, extra: 0.5, snapUnits: 8 * cellUnits };
}

// What the drawn character follows: where it should be, how fast that goes, and how fast the
// character goes (its speed now, which is not the speed of the place that it follows when that stands
// still).
export interface Pursuit {
  target: Point;
  // velocity is in units for each millisecond
  velocity: Point;
  // speed is the speed of the character now, in units for each millisecond
  speed: number;
}

// Smoother makes the position at which a character is drawn follow the position that the
// prediction says, and take away the difference between them without a jump and without going back
// while the character walks. What it does is a share of the speed of the character, so it works for
// any speed and any size of error, and a speed that changes is read again in each frame.
//
// A difference is taken away at a rate that is at most (1 - floor) of the speed of the character, so
// that an error of E units is gone after the character has gone E / (1 - floor) units: the distance
// does not depend on how fast it goes, and the time follows its speed. An error of more than
// `snapUnits` is not walked away.
export class Smoother {
  private drawn: Point | undefined;
  private at = 0;

  constructor(
    private readonly tickMs: number,
    private readonly settings: SmootherSettings,
  ) {}

  // reset forgets where the character was drawn: it is drawn where it is told next.
  reset(): void {
    this.drawn = undefined;
  }

  // step is where the character is drawn at the time. `place` says where a step from one place to
  // another may end, for the body of the character at the moment (a wall stops it); without it the
  // step is taken whole.
  step(now: number, pursuit: Pursuit, place?: (from: Point, to: Point) => Point): Point {
    const { target } = pursuit;
    const drawn = this.drawn;
    // a first frame, a clock that went back, and a long time with no frame draw the target
    if (drawn === undefined || now < this.at || now - this.at > MAX_GAP_TICKS * this.tickMs) {
      return this.set(now, target);
    }
    const dt = now - this.at;
    if (dt === 0) return drawn;
    // the error is what is left once the character has gone with the place that it follows
    const ex = target.x - (drawn.x + pursuit.velocity.x * dt);
    const ey = target.y - (drawn.y + pursuit.velocity.y * dt);
    if (Math.hypot(ex, ey) > this.settings.snapUnits) return this.set(now, target);

    // the part of the error that is taken away in this step, as a share of it
    const share = 1 - Math.exp(-dt / (this.settings.tauTicks * this.tickMs));
    let cx = ex * share;
    let cy = ey * share;
    const walking = Math.hypot(pursuit.velocity.x, pursuit.velocity.y);
    if (walking > EPSILON) {
      // along the way the correction may take away at most (1 - floor) of the step, and add at most
      // `extra` of it; across the way it may move the character `extra` of its speed
      const ux = pursuit.velocity.x / walking;
      const uy = pursuit.velocity.y / walking;
      const stepLength = walking * dt;
      const along = clamp(cx * ux + cy * uy, -(1 - this.settings.floor) * stepLength, this.settings.extra * stepLength);
      const px = cx - (cx * ux + cy * uy) * ux;
      const py = cy - (cx * ux + cy * uy) * uy;
      const across = Math.hypot(px, py);
      const acrossMax = this.settings.extra * Math.max(walking, pursuit.speed) * dt;
      const scale = across > acrossMax ? acrossMax / across : 1;
      cx = along * ux + px * scale;
      cy = along * uy + py * scale;
    } else {
      // the place that it follows stands still: the character goes on to it at its own speed, the
      // whole of the distance that is left, and stops there. It does not slow down on the way: the
      // walk of a character has no ease-out, and a share of the distance that is left would make it
      // slower and slower as it comes near.
      const length = Math.hypot(ex, ey);
      const step = Math.min(length, pursuit.speed * dt);
      cx = length > 0 ? (ex / length) * step : 0;
      cy = length > 0 ? (ey / length) * step : 0;
    }
    const next = { x: drawn.x + pursuit.velocity.x * dt + cx, y: drawn.y + pursuit.velocity.y * dt + cy };
    return this.set(now, place === undefined ? next : place(drawn, next));
  }

  private set(now: number, at: Point): Point {
    this.drawn = { x: at.x, y: at.y };
    this.at = now;
    return this.drawn;
  }
}

// MAX_GAP_TICKS is how many ticks without a frame make the character be drawn where it should be, as
// after a tab that was hidden.
const MAX_GAP_TICKS = 6;
const EPSILON = 1e-9;

function clamp(value: number, low: number, high: number): number {
  return Math.max(low, Math.min(high, value));
}
