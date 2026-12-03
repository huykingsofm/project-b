import type { Point } from './geometry.js';
import type { ZoneModel } from './model.js';

// The rules of walking that the client holds so that it can plan a way the server will take: the
// server goes straight along the line to each point of the way, and these are its rules in
// TypeScript, from server/game/sim/tilemap (PointAlong, CanGo, FreeForBody, canMove). They are tested against the same vectors
// as the Go tests. Positions are whole units. The size of a cell, the grain of the walls that the
// rules work at, is the one that the server tells (ZoneModel.cellUnit).

// roundedPerTick is how many units a body that goes `perSecond` units a second goes in a tick of
// `tickMs`: rounded to the nearest unit with a half up, worked out in whole numbers so that it comes
// to what the server's does. A tick of 0 counts as a second.
export function roundedPerTick(perSecond: number, tickMs: number): number {
  if (perSecond <= 0) return 0;
  return Math.floor((perSecond * (tickMs === 0 ? 1000 : tickMs) + 500) / 1000);
}

// Collision answers where a body can stand and go in the map of a zone.
export class Collision {
  constructor(private readonly zone: ZoneModel) {}

  // cell is how many units a cell of the walls is wide and high.
  get cell(): number {
    return this.zone.cellUnit;
  }

  // speedDeltaAt is how many units a second the ground at the position adds to the speed.
  speedDeltaAt(at: Point): number {
    return this.zone.speedDeltaAt(this.cellOf(at.x), this.cellOf(at.y));
  }

  // stepAt is how far a body of the speed (units a second, off any ground) goes in a tick from the
  // position: the speed plus what the ground adds, over the ticks in a second, rounded to the nearest
  // unit with a half up, the same rule as the server's (state.RoundedPerTick), and never as far as a
  // cell. A body with no speed stays with none.
  stepAt(speedPerSecond: number, at: Point): number {
    if (speedPerSecond <= 0) return 0;
    const delta = this.speedDeltaAt(at);
    return Math.max(1, Math.min(roundedPerTick(speedPerSecond + delta, this.zone.tickMs), this.cell - 1));
  }

  // freeForBody says whether a body of the radius, a square that reaches `radius` units from its
  // middle on every side, fits at the position: every cell it touches is in the map and no wall.
  freeForBody(at: Point, radius: number): boolean {
    if (radius < 0) return false;
    return this.freeCells(
      this.cellOf(at.x - radius), this.cellOf(at.y - radius), this.cellOf(at.x + radius), this.cellOf(at.y + radius),
    );
  }

  // canGo says whether a body of the radius can go from one position to another that is a step
  // away (less than a cell on each axis): the same rule as the server's.
  canGo(from: Point, to: Point, radius: number): boolean {
    return this.freeForBody(from, radius) && this.canMove(from, to, radius);
  }

  // go is where a body of the radius is after it goes from one position toward another that is a
  // step away, and whether it moved: the same as the server's. It goes to the position when it can;
  // else the part of the step along x alone, then the part along y alone, so a body that grazes a
  // corner slides along it; else it stays. A step is never a cell or more.
  go(from: Point, to: Point, radius: number): { at: Point; moved: boolean } {
    const limit = this.cell - 1;
    const clamped = {
      x: from.x + Math.max(-limit, Math.min(limit, to.x - from.x)),
      y: from.y + Math.max(-limit, Math.min(limit, to.y - from.y)),
    };
    for (const step of [clamped, { x: clamped.x, y: from.y }, { x: from.x, y: clamped.y }]) {
      if ((step.x !== from.x || step.y !== from.y) && this.canGo(from, step, radius)) {
        return { at: step, moved: true };
      }
    }
    return { at: from, moved: false };
  }

  // sees says whether a body of the radius can go in a straight line from one position to another:
  // it looks at the line every 8 units, so no wall is jumped over.
  sees(from: Point, to: Point, radius: number): boolean {
    if (!this.freeForBody(from, radius)) return false;
    const steps = Math.ceil(Math.max(Math.abs(to.x - from.x), Math.abs(to.y - from.y)) / SEE_STEP);
    let previous = from;
    for (let k = 1; k <= steps; k++) {
      const next = {
        x: from.x + Math.trunc(((to.x - from.x) * k) / steps),
        y: from.y + Math.trunc(((to.y - from.y) * k) / steps),
      };
      if (!this.canMove(previous, next, radius)) return false;
      previous = next;
    }
    return true;
  }

  // cellOf is the cell that a unit is in.
  private cellOf(unit: number): number {
    return Math.floor(unit / this.cell);
  }

  // canMove says whether a body at the first position can be at the second, which is no farther
  // than the next row or column of cells on each axis: it looks only at the cells that its front
  // enters, and when it enters a new row and a new column at once, the two cells beside that corner
  // must be free as well.
  private canMove(from: Point, to: Point, radius: number): boolean {
    const dx = Math.sign(to.x - from.x);
    const dy = Math.sign(to.y - from.y);
    const loX = this.cellOf(to.x - radius);
    const loY = this.cellOf(to.y - radius);
    const hiX = this.cellOf(to.x + radius);
    const hiY = this.cellOf(to.y + radius);
    const beforeX = this.cellOf(from.x + dx * radius);
    const beforeY = this.cellOf(from.y + dy * radius);
    const afterX = this.cellOf(to.x + dx * radius);
    const afterY = this.cellOf(to.y + dy * radius);
    if (beforeX !== afterX && !this.freeCells(afterX, loY, afterX, hiY)) return false;
    if (beforeY !== afterY && !this.freeCells(loX, afterY, hiX, afterY)) return false;
    if (beforeX !== afterX && beforeY !== afterY) {
      return !this.zone.isWall(afterX, beforeY) && !this.zone.isWall(beforeX, afterY);
    }
    return true;
  }

  private freeCells(minX: number, minY: number, maxX: number, maxY: number): boolean {
    for (let y = minY; y <= maxY; y++) {
      for (let x = minX; x <= maxX; x++) {
        if (this.zone.isWall(x, y)) return false;
      }
    }
    return true;
  }
}

// How many units apart `sees` looks at a line: less than a cell.
const SEE_STEP = 8;
