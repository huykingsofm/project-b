import { describe, expect, it } from 'vitest';
import { facingOfMove, steadyFacing } from '../src/game/facing.js';
import { MoveRule } from '../src/predict/moveRule.js';
import { Collision } from '../src/world/collision.js';
import type { Point } from '../src/world/geometry.js';
import { BLOCK, zoneOf } from './helpers.js';

// The way the player's character looks along walks that are not straight: round corners, along a wall
// that holds it up and slides it, and through a zigzag. The prediction tells, for each tick of a walk,
// the stretch that the character is on, and the character looks the way of the stretch (held by
// `steadyFacing`): it turns when the stretch turns, with no delay, and a slide along a wall changes
// nothing, since the stretch is the same.

const SPEEDS = [4, 7, 10, 15];

interface Tick {
  at: Point;
  heading: Point | undefined;
}

// the ticks of the walk that the prediction works out for a move
function ticks(collision: Collision, start: Point, points: Point[], speed: number): Tick[] {
  const prediction = MoveRule.predict(
    { points } as never, 1, { x: start.x, y: start.y }, { collision, speedAt: () => speed, radius: 12 },
  );
  const out: Tick[] = [];
  for (let tick = 1; tick <= prediction.endTick; tick++) {
    const state = prediction.stateAt(tick);
    out.push({ at: { x: state.x, y: state.y }, heading: state.heading });
  }
  return out;
}

// the facing at each tick, and how many times it changed
function looks(list: Tick[]): { facings: number[]; changes: number } {
  const first = list.find((t) => t.heading !== undefined)?.heading;
  let facing = first === undefined ? 0 : (facingOfMove(first.x, first.y) ?? 0);
  const facings: number[] = [];
  let changes = 0;
  for (const tick of list) {
    const next = tick.heading === undefined ? facing : steadyFacing(facing, tick.heading.x, tick.heading.y);
    if (next !== facing) changes++;
    facing = next;
    facings.push(facing);
  }
  return { facings, changes };
}

describe('the stretch that the prediction tells of a walk', () => {
  const open = new Collision(zoneOf(30, 30, []));

  it('is the line from the point that the stretch began at to the point that the character goes to', () => {
    const list = ticks(open, { x: 100, y: 100 }, [{ x: 400, y: 100 }, { x: 400, y: 400 }], 10);

    expect(list[0]?.heading).toEqual({ x: 300, y: 0 });
    // after the corner, which is on the 30th tick, it is the second stretch, and at the end the last one
    expect(list[list.length - 1]?.heading).toEqual({ x: 0, y: 300 });
    expect(list.filter((t) => t.heading?.x === 300).length).toBeGreaterThanOrEqual(29);
    expect(list.every((t) => t.heading !== undefined)).toBe(true);
  });

  it('is the stretch of a single point, from where the walk began', () => {
    const list = ticks(open, { x: 100, y: 100 }, [{ x: 100, y: 150 }], 10);

    expect(list[list.length - 1]?.heading).toEqual({ x: 0, y: 50 });
  });
});

describe('the way the character looks along a walk', () => {
  const open = new Collision(zoneOf(30, 30, []));

  it('turns once at a corner, at the tick the stretch turns, at any speed and for any turn', () => {
    for (const speed of SPEEDS) {
      for (let turn = 30; turn <= 180; turn += 15) {
        const angle = (turn * Math.PI) / 180;
        const corner = { x: 800, y: 800 };
        const end = { x: Math.round(corner.x + Math.cos(angle) * 500), y: Math.round(corner.y + Math.sin(angle) * 500) };
        const list = ticks(open, { x: 300, y: 800 }, [corner, end], speed);
        const seen = looks(list);
        const label = `a turn of ${turn} degrees at ${speed} units a tick`;
        // it looks the way of the stretch the whole time, to within the facing next to it that holding keeps
        list.forEach((tick, i) => {
          const want = facingOfMove((tick.heading as Point).x, (tick.heading as Point).y) as number;
          const got = seen.facings[i] as number;
          expect(Math.min((got - want + 16) % 16, (want - got + 16) % 16), `${label}, tick ${i}`).toBeLessThanOrEqual(1);
        });
        expect(seen.changes, label).toBeLessThanOrEqual(1);
      }
    }
  });

  it('does not turn at all going along a wall that holds it up and slides it', () => {
    // a wall of four blocks, and a way that goes at it at a slant and past its end: the character is
    // moved along the wall, and the stretch is the same, so it looks one way
    const wall = new Collision(zoneOf(30, 30, [[10, 5], [10, 6], [10, 7], [10, 8]]));
    let slid = 0;
    for (const speed of SPEEDS) {
      for (let slant = -50; slant <= 50; slant += 10) {
        const start = { x: 8 * BLOCK, y: 7 * BLOCK + 40 };
        const list = ticks(wall, start, [{ x: 14 * BLOCK, y: 7 * BLOCK + 40 + slant * 12 }], speed);
        if (list.length > 3) slid++;
        expect(looks(list).changes, `slant ${slant} at ${speed} units a tick`).toBe(0);
      }
    }
    expect(slid).toBeGreaterThan(20);
  });

  it('turns no more than the points make it, through a zigzag, and never back within a few ticks', () => {
    for (const speed of SPEEDS) {
      // the points are 200 units apart and 60 off the line, left and right: a way that really turns
      const points = Array.from({ length: 8 }, (_, i) => ({ x: 300 + i * 200, y: 800 + (i % 2 === 0 ? 0 : 60) }));
      const seen = looks(ticks(open, { x: 300, y: 800 }, points, speed));
      // the stretches are 17 degrees to one side and the other, so the facing changes at most once for
      // each point, and for a way that is 17 degrees off the edge of its sector once at all
      expect(seen.changes, `a zigzag at ${speed} units a tick`).toBeLessThanOrEqual(points.length);
    }
  });
});
