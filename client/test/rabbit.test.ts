import { describe, expect, it } from 'vitest';
import { CAST_MS } from '../src/render/pose.js';
import { RABBIT_CLIPS, rabbitColumnOf, rabbitRowOf } from '../src/render/rabbitAtlas.js';
import { RABBIT_HOP, rabbitFrameOf } from '../src/render/rabbitFrame.js';

const STILL = { travel: 0, moving: false, castAge: undefined, seconds: 0, phase: 0 };

describe('the sheet of the rabbit', () => {
  it('has the clips side by side in the 12 columns, and a row for each view', () => {
    const columns = Object.values(RABBIT_CLIPS).flatMap((clip) =>
      Array.from({ length: clip.frames }, (_, i) => clip.column + i),
    );
    expect(columns).toEqual(Array.from({ length: 12 }, (_, i) => i));
    const rows = (['east', 'ese', 'southeast', 'sse', 'south', 'ene', 'northeast', 'nne', 'north'] as const).map(rabbitRowOf);
    expect(rows).toEqual([0, 1, 2, 3, 4, 5, 6, 7, 8]);
    expect(rabbitColumnOf('walk', 7)).toBe(2 + 2);
    expect(rabbitColumnOf('attack', 0)).toBe(7);
  });
});

describe('rabbitFrameOf', () => {
  it('walks five frames for each hop of its way', () => {
    const frames = [0.1, 0.3, 0.5, 0.7, 0.9].map((turn) => rabbitFrameOf({ ...STILL, moving: true, travel: turn * RABBIT_HOP }).index);
    expect(frames).toEqual([0, 1, 2, 3, 4]);
    expect(rabbitFrameOf({ ...STILL, moving: true, travel: RABBIT_HOP * 3.2 })).toEqual({ clip: 'walk', index: 1 });
  });

  it('attacks over the time of the attack, whatever else it does, and then stands again', () => {
    const at = (ms: number) => rabbitFrameOf({ ...STILL, moving: true, castAge: ms });
    expect(at(0)).toEqual({ clip: 'attack', index: 0 });
    expect(at(CAST_MS * 0.99).index).toBe(4);
    expect(rabbitFrameOf({ ...STILL, castAge: CAST_MS }).clip).toBe('idle');
  });

  it('stands with two frames in turn', () => {
    const seen = new Set(Array.from({ length: 20 }, (_, i) => rabbitFrameOf({ ...STILL, seconds: i * 0.3 }).index));
    expect(seen).toEqual(new Set([0, 1]));
  });
});
