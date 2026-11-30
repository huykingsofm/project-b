import { describe, expect, it } from 'vitest';
import { settingsOf } from '../src/game/settings.js';

const told = {
  'world.tile_unit': '64',
  'world.cell_unit': '16',
  'zonelayer.normal_attack.range': '64',
  'zonelayer.normal_attack.cooldown_ticks': '16',
  'world.join.speed': '10',
};

describe('settingsOf', () => {
  it('reads the numbers that the server tells in Welcome', () => {
    expect(settingsOf({ config: told })).toEqual({ attackRange: 64, attackCooldownTicks: 16, speed: 10 });
  });

  it('refuses a server that does not tell a number', () => {
    const { 'zonelayer.normal_attack.range': _range, ...rest } = told;

    expect(() => settingsOf({ config: rest })).toThrow(/zonelayer.normal_attack.range/);
  });

  it('refuses a value that is not a number', () => {
    expect(() => settingsOf({ config: { ...told, 'zonelayer.normal_attack.range': '"far"' } })).toThrow(/not a number/);
  });

  it('refuses a server whose tile or cell is not the size this client is built for', () => {
    expect(() => settingsOf({ config: { ...told, 'world.tile_unit': '32' } })).toThrow(/built for 64/);
    expect(() => settingsOf({ config: { ...told, 'world.cell_unit': '8' } })).toThrow(/built for 16/);
  });
});
