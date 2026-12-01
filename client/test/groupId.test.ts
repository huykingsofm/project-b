import { describe, expect, it } from 'vitest';
import { groupIdOf } from '../src/game/commands.js';

describe('groupIdOf', () => {
  it('is the number that the player typed', () => {
    expect(groupIdOf('7')).toBe(7n);
    expect(groupIdOf('  42 ')).toBe(42n);
    expect(groupIdOf('18446744073709551615')).toBe(18446744073709551615n);
  });

  it('is 0, no group, for nothing and for anything that is not a whole number', () => {
    for (const text of ['', '  ', 'sect', '1.5', '-3', '0x10', '1 2', '18446744073709551616']) {
      expect(groupIdOf(text), text).toBe(0n);
    }
  });
});
