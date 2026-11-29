import { describe, expect, it } from 'vitest';
import { facingOfMove } from '../src/game/facing.js';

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
