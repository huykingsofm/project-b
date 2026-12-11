import { describe, expect, it } from 'vitest';
import { leafProgresses } from '../src/ui/book/pageTurn.js';

describe('leafProgresses', () => {
  it('has every leaf up at the start and every leaf down at the end', () => {
    expect(leafProgresses(2, 0)).toEqual([0, 0]);
    expect(leafProgresses(2, 1)).toEqual([1, 1]);
  });

  it('starts each leaf after the one before it, so that they are in the air together', () => {
    const middle = leafProgresses(2, 0.5);
    for (let k = 1; k < middle.length; k++) expect(middle[k]).toBeLessThanOrEqual(middle[k - 1] as number);
    expect(middle[0]).toBeGreaterThan(0.5);
    expect(middle.filter((leaf) => leaf > 0 && leaf < 1).length).toBeGreaterThan(1);
  });

  it('puts the last leaf down exactly when the flurry ends', () => {
    expect(leafProgresses(2, 0.99)[1]).toBeLessThan(1);
    expect(leafProgresses(2, 1)[1]).toBe(1);
  });
});
