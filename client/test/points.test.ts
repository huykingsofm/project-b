import { describe, expect, it } from 'vitest';
import { wholePoints } from '../src/ui/points.js';

describe('wholePoints', () => {
  it('rounds the units up to the whole points', () => {
    expect(wholePoints(0)).toBe(0);
    expect(wholePoints(1)).toBe(1);
    expect(wholePoints(100)).toBe(1);
    expect(wholePoints(101)).toBe(2);
    expect(wholePoints(10_000)).toBe(100);
  });

  it('rounds a change below 0 the same way from 0', () => {
    expect(wholePoints(-1)).toBe(-1);
    expect(wholePoints(-100)).toBe(-1);
    expect(wholePoints(-250)).toBe(-3);
  });
});
