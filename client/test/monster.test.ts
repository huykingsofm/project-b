import { describe, expect, it } from 'vitest';
import type { Atlas } from '../src/render/catalog.js';
import { MONSTER_HOP, monsterFrameOf } from '../src/render/monsterFrame.js';
import { columnOf, rowOf } from '../src/render/monsterSheet.js';
import { CAST_MS } from '../src/render/pose.js';

// SHEET is how the sheet of the rabbit is cut.
const SHEET: Atlas = {
  cell: 96,
  columns: 12,
  baseline: 81,
  rows: { east: 0, ese: 1, southeast: 2, sse: 3, south: 4, ene: 5, northeast: 6, nne: 7, north: 8 },
  clips: { idle: { column: 0, frames: 2 }, walk: { column: 2, frames: 5 }, attack: { column: 7, frames: 5 } },
};

const STILL = { travel: 0, moving: false, castAge: undefined, seconds: 0, phase: 0 };

describe('the sheet of a monster', () => {
  it('has the row of each view, and the column of a frame of a clip, round its frames', () => {
    expect(rowOf(SHEET, 'south')).toBe(4);
    expect(columnOf(SHEET, 'walk', 7)).toBe(2 + 2);
    expect(columnOf(SHEET, 'attack', 0)).toBe(7);
  });

  it('fails with what it lacks', () => {
    const bare: Atlas = { cell: 96, columns: 12 };
    expect(() => rowOf(bare, 'south')).toThrow('south');
    expect(() => columnOf(bare, 'walk', 0)).toThrow('walk');
  });
});

describe('monsterFrameOf', () => {
  it('walks the frames of the walk for each hop of its way', () => {
    const frames = [0.1, 0.3, 0.5, 0.7, 0.9].map(
      (turn) => monsterFrameOf({ ...STILL, moving: true, travel: turn * MONSTER_HOP }, SHEET).index,
    );
    expect(frames).toEqual([0, 1, 2, 3, 4]);
    expect(monsterFrameOf({ ...STILL, moving: true, travel: MONSTER_HOP * 3.2 }, SHEET))
      .toEqual({ clip: 'walk', index: 1 });
  });

  it('attacks over the time of the attack, whatever else it does, and then stands again', () => {
    const at = (ms: number) => monsterFrameOf({ ...STILL, moving: true, castAge: ms }, SHEET);
    expect(at(0)).toEqual({ clip: 'attack', index: 0 });
    expect(at(CAST_MS * 0.99).index).toBe(4);
    expect(monsterFrameOf({ ...STILL, castAge: CAST_MS }, SHEET).clip).toBe('idle');
  });

  it('stands with the frames of standing in turn', () => {
    const seen = new Set(
      Array.from({ length: 20 }, (_, i) => monsterFrameOf({ ...STILL, seconds: i * 0.3 }, SHEET).index),
    );
    expect(seen).toEqual(new Set([0, 1]));
  });
});
