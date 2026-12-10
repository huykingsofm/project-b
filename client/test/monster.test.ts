import { describe, expect, it } from 'vitest';
import type { Atlas } from '../src/render/catalog.js';
import { headHeightOf, hurtMsOf, MONSTER_HOP, monsterFrameOf, scaleOf, CAST_MS } from '../src/render/monsterFrame.js';
import { columnOf, rowOf, rowOfFacing } from '../src/render/monsterSheet.js';

// SHEET is how the sheet of the rabbit is cut.
const SHEET: Atlas = {
  cell: 96,
  columns: 12,
  baseline: 81,
  rows: { east: 0, ese: 1, southeast: 2, sse: 3, south: 4, ene: 5, northeast: 6, nne: 7, north: 8 },
  clips: { idle: { column: 0, frames: 2 }, walk: { column: 2, frames: 5 }, attack: { column: 7, frames: 5 } },
};

// PIG_SHEET is a sheet that draws all sixteen facings, whose clips play by the time, and whose run
// plays from a speed.
const PIG_SHEET: Atlas = {
  cell: 192,
  columns: 24,
  baseline: 180,
  facings: 16,
  scale: 0.5,
  clips: {
    idle: { column: 0, frames: 8, fps: 6 },
    walk: { column: 8, frames: 8, fps: 10 },
    run: { column: 16, frames: 8, fps: 16 },
  },
};

const STILL = { travel: 0, moving: false, running: false, castAge: undefined, seconds: 0, phase: 0 };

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

  it('plays the hurt clip once, over its time, before an attack, and then goes on', () => {
    const pig: Atlas = {
      ...SHEET, clips: { ...SHEET.clips, idle: { column: 0, frames: 2 }, hurt: { column: 12, frames: 8, fps: 32, loop: false } },
    };
    expect(hurtMsOf(pig)).toBe(250);
    const at = (ms: number) => monsterFrameOf({ ...STILL, castAge: 0, struckAge: ms }, pig);
    expect(at(0)).toEqual({ clip: 'hurt', index: 0 });
    expect(at(249)).toEqual({ clip: 'hurt', index: 7 });
    expect(at(250).clip).toBe('attack');
    expect(monsterFrameOf({ ...STILL, struckAge: 250 }, pig).clip).toBe('idle');
    expect(hurtMsOf(SHEET)).toBe(0);
    expect(monsterFrameOf({ ...STILL, struckAge: 10 }, SHEET).clip).toBe('idle');
  });

  it('stands with the frames of standing in turn', () => {
    const seen = new Set(
      Array.from({ length: 20 }, (_, i) => monsterFrameOf({ ...STILL, seconds: i * 0.3 }, SHEET).index),
    );
    expect(seen).toEqual(new Set([0, 1]));
  });
});

describe('the sheet of sixteen facings', () => {
  it('has a row for the index of each facing, and mirrors nothing', () => {
    expect(Array.from({ length: 16 }, (_, heading) => rowOfFacing(PIG_SHEET, heading, 'south')))
      .toEqual(Array.from({ length: 16 }, (_, heading) => heading));
    expect(rowOfFacing(PIG_SHEET, -4, 'south')).toBe(12);
    expect(rowOfFacing(SHEET, 9, 'ene')).toBe(5);
  });

  it('is drawn at the scale that it says, and the rabbit at the scale of the monsters', () => {
    expect(scaleOf(PIG_SHEET)).toBe(0.5);
    expect(scaleOf({ ...PIG_SHEET, scale: 0.75 })).toBe(0.75);
    expect(scaleOf(SHEET)).toBe(0.5);
  });

  it('plays a clip by the time at the fps that the clip says', () => {
    const idleAt = (seconds: number) => monsterFrameOf({ ...STILL, seconds }, PIG_SHEET);
    expect(idleAt(0)).toEqual({ clip: 'idle', index: 0 });
    expect(idleAt(0.5)).toEqual({ clip: 'idle', index: 3 });
    const walkAt = (seconds: number) =>
      monsterFrameOf({ ...STILL, moving: true, seconds }, PIG_SHEET);
    expect(walkAt(0.35)).toEqual({ clip: 'walk', index: 3 });
  });

  it('runs when the server says it runs, walks when it says walk, and walks with no run clip', () => {
    const at = (running: boolean, sheet = PIG_SHEET) =>
      monsterFrameOf({ ...STILL, moving: true, running, seconds: 0.5 }, sheet);
    expect(at(false).clip).toBe('walk');
    expect(at(true)).toEqual({ clip: 'run', index: 0 });
    const { run: _run, ...clips } = PIG_SHEET.clips ?? {};
    const noRun = { ...PIG_SHEET, clips };
    expect(at(true, noRun).clip).toBe('walk');
    expect(monsterFrameOf({ ...STILL, running: true }, PIG_SHEET).clip).toBe('idle');
  });

});

describe('headHeightOf', () => {
  it('is the height from the baseline to the highest pixel, drawn at the scale', () => {
    expect(headHeightOf({ ...PIG_SHEET, top: 60, scale: 0.5 })).toBe(60);
    expect(headHeightOf({ ...PIG_SHEET, top: 5, scale: 0.375 })).toBe(65.625);
  });

  it('is nothing for a sheet that does not say where its highest pixel is', () => {
    expect(headHeightOf(SHEET)).toBeUndefined();
  });
});
