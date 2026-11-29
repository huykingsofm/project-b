import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { directionOf, MOVE_TICKS, MoveController } from '../src/input/moves.js';
import { Dir } from '../src/proto/game/v1/game_pb.js';

describe('directionOf', () => {
  it('reads the arrows and the letters, with the diagonals', () => {
    expect(directionOf(new Set(['w']))).toBe(Dir.NORTH);
    expect(directionOf(new Set(['ArrowRight']))).toBe(Dir.EAST);
    expect(directionOf(new Set(['s', 'd']))).toBe(Dir.SOUTH_EAST);
    expect(directionOf(new Set(['ArrowUp', 'ArrowLeft']))).toBe(Dir.NORTH_WEST);
  });

  it('has none for no key, and for keys that cancel out', () => {
    expect(directionOf(new Set())).toBeUndefined();
    expect(directionOf(new Set(['a', 'd']))).toBeUndefined();
  });
});

describe('MoveController', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('sends a Move at once and then one each time the last is over, for as long as the key is held', () => {
    const sent: Array<[Dir, number]> = [];
    const moves = new MoveController((dir, ticks) => sent.push([dir, ticks]), 50);

    moves.hold(Dir.EAST);
    vi.advanceTimersByTime(MOVE_TICKS * 50 * 2);

    expect(sent).toEqual([[Dir.EAST, MOVE_TICKS], [Dir.EAST, MOVE_TICKS], [Dir.EAST, MOVE_TICKS]]);
  });

  it('sends nothing more when the key is let go, and sends a new direction at once', () => {
    const sent: Dir[] = [];
    const moves = new MoveController((dir) => sent.push(dir), 50);
    moves.hold(Dir.EAST);

    moves.hold(Dir.NORTH);
    moves.hold(undefined);
    vi.advanceTimersByTime(1000);

    expect(sent).toEqual([Dir.EAST, Dir.NORTH]);
  });
});
