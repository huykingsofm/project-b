import { describe, expect, it } from 'vitest';
import { cooldownLeft, cooldownOf, cooldownPassed, secondsLeftLabel } from '../src/game/cooldown.js';

describe('a cooldown', () => {
  it('tells what is left and what has passed of it, and none once it is over', () => {
    const cooldown = cooldownOf(1000, 3000);

    expect(cooldownLeft(cooldown, 1000)).toBe(3000);
    expect(cooldownPassed(cooldown, 1000)).toBe(0);
    expect(cooldownPassed(cooldown, 2500)).toBe(0.5);
    expect(cooldownLeft(cooldown, 4000)).toBe(0);
    expect(cooldownPassed(cooldown, 5000)).toBe(1);
    expect(cooldownLeft(undefined, 0)).toBe(0);
  });

  it('writes the seconds left rounded up, then tenths under a second, never 0', () => {
    expect([3000, 2001, 1000, 999, 901, 900, 150, 1].map(secondsLeftLabel))
      .toEqual(['3', '3', '1', '1', '1', '0.9', '0.2', '0.1']);
  });
});
