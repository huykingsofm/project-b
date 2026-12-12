import { describe, expect, it } from 'vitest';
import {
  bodyAlphaOf, DEATH_GONE_MS, DEATH_MOTES_DELAY_MS, DEATH_MOTES_STAGGER_MS, deathMotesFrames,
} from '../src/render/deathMotes.js';

describe('the motes of a person who died', () => {
  it('begin two seconds after the person went down, at the first frame', () => {
    expect(deathMotesFrames(DEATH_MOTES_DELAY_MS - 1, 46)[0]).toBeUndefined();
    expect(deathMotesFrames(DEATH_MOTES_DELAY_MS, 46)[0]).toEqual({ frame: 0, ageMs: 0 });
  });

  it('play at 30 frames a second, and a copy ends after its last frame', () => {
    expect(deathMotesFrames(DEATH_MOTES_DELAY_MS + 1000, 46)[0]).toEqual({ frame: 30, ageMs: 1000 });
    expect(deathMotesFrames(DEATH_MOTES_DELAY_MS + 1510, 46)[0]?.frame).toBe(45);
    expect(deathMotesFrames(DEATH_MOTES_DELAY_MS + 1540, 46)[0]).toBeUndefined();
  });

  it('begin a new copy every stagger, so that many play at once', () => {
    const frames = deathMotesFrames(DEATH_MOTES_DELAY_MS + 1000, 46);
    expect(frames[1]).toEqual({
      frame: Math.floor(((1000 - DEATH_MOTES_STAGGER_MS) / 1000) * 30), ageMs: 1000 - DEATH_MOTES_STAGGER_MS,
    });
    expect(frames.filter((frame) => frame !== undefined).length).toBeGreaterThanOrEqual(4);
  });

  it('go on until the body is clear: some copy plays at every moment up to then', () => {
    for (let age = DEATH_MOTES_DELAY_MS; age < DEATH_GONE_MS; age += 10) {
      expect(deathMotesFrames(age, 46).some((frame) => frame !== undefined)).toBe(true);
    }
    expect(deathMotesFrames(DEATH_GONE_MS + 2000, 46).every((frame) => frame === undefined)).toBe(true);
  });
});

describe('the body of a person who died', () => {
  it('is whole until the motes begin, fades with them, and is clear when the server takes it away', () => {
    expect(bodyAlphaOf(0)).toBe(1);
    expect(bodyAlphaOf(DEATH_MOTES_DELAY_MS)).toBe(1);
    expect(bodyAlphaOf((DEATH_MOTES_DELAY_MS + DEATH_GONE_MS) / 2)).toBeCloseTo(0.5);
    expect(bodyAlphaOf(DEATH_GONE_MS)).toBe(0);
    expect(bodyAlphaOf(DEATH_GONE_MS + 1000)).toBe(0);
  });
});
