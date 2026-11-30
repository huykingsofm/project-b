import { describe, expect, it } from 'vitest';
import { facingOfMove, steadyFacing } from '../src/game/facing.js';
import { waypointsOn } from '../src/game/waypoints.js';

// The same vectors as TestTheFacingOfAMoveIsOneOfSixteenAndWorkedOutWithIntegersOnly in
// server/game/sim/state/geometry_test.go: the client and the server give the same facing.
const VECTORS: Array<[number, number, number]> = [
  [100, 0, 0], [100, 41, 1], [100, 100, 2], [41, 100, 3],
  [0, 100, 4], [-41, 100, 5], [-100, 100, 6], [-100, 41, 7],
  [-100, 0, 8], [-100, -41, 9], [-100, -100, 10], [-41, -100, 11],
  [0, -100, 12], [41, -100, 13], [100, -100, 14], [100, -41, 15],
  [100, 19, 0], [100, 21, 1], [3, 0, 0], [3, 3, 2],
];

describe('facingOfMove', () => {
  it.each(VECTORS)('a move of (%i, %i) looks %i', (dx, dy, facing) => {
    expect(facingOfMove(dx, dy)).toBe(facing);
  });

  it('has no facing for a move that goes nowhere', () => {
    expect(facingOfMove(0, 0)).toBeUndefined();
  });
});

describe('steadyFacing', () => {
  it('does not turn back and forth along a straight way cut into stretches of whole points, whatever way it goes', () => {
    // the points that the game puts on a stretch, one every 64 units, are whole positions: the way from
    // one to the next is a degree off the line, and that must not turn a body that goes along an edge
    for (const length of [300, 640, 1500]) {
      for (let heading = 0; heading < 360; heading++) {
        const angle = (heading * Math.PI) / 180;
        const from = { x: 1000, y: 1000 };
        const to = { x: Math.round(1000 + Math.cos(angle) * length), y: Math.round(1000 + Math.sin(angle) * length) };
        const points = [from, ...waypointsOn(from, to, 64), to];
        const first = points[1] as { x: number; y: number };
        let facing = facingOfMove(first.x - from.x, first.y - from.y) ?? 0;
        const seen = new Set<number>([facing]);
        for (let i = 1; i < points.length; i++) {
          const a = points[i - 1] as { x: number; y: number };
          const b = points[i] as { x: number; y: number };
          facing = steadyFacing(facing, b.x - a.x, b.y - a.y);
          seen.add(facing);
        }
        expect(seen.size, `heading ${heading}, length ${length}: ${[...seen]}`).toBe(1);
      }
    }
  });

  it('turns when the way turns past the edge of the sector, and keeps the facing within it', () => {
    expect(steadyFacing(0, 100, 0)).toBe(0);
    // 14 degrees from east is still the first sector (11.25 is its edge) held a little further
    expect(steadyFacing(0, 100, 25)).toBe(0);
    expect(steadyFacing(0, 100, 27)).toBe(1); // 15.1 degrees: past the hold
    // 40 degrees is two sectors away from east
    expect(steadyFacing(0, 100, 84)).toBe(2);
    // going the other way round
    expect(steadyFacing(8, -100, 0)).toBe(8);
    expect(steadyFacing(8, 0, -100)).toBe(12);
  });

  it('holds a facing against a way that is a degree or two past the edge, and turns for one that is not', () => {
    expect(steadyFacing(1, 100, 67)).toBe(1); // 33.8 degrees: the edge of the sector is 33.75
    expect(steadyFacing(1, 100, 71)).toBe(1); // 35.4 degrees
    expect(steadyFacing(1, 100, 80)).toBe(2); // 38.7 degrees: past it by more than 3
  });

  it('keeps its facing for a way that goes nowhere', () => {
    expect(steadyFacing(5, 0, 0)).toBe(5);
  });
});
