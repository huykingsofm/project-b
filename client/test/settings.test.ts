import { describe, expect, it } from 'vitest';
import { create } from '@bufbuild/protobuf';
import { settingsOf, SettingsError } from '../src/game/settings.js';
import { LimitsSchema } from '../src/proto/transport/v1/transport_pb.js';

const told = {
  'world.tile_unit': '64',
  'world.cell_unit': '16',
  'zonelayer.normal_attack.range': '64',
  'zonelayer.normal_attack.cooldown_ticks': '16',
  'world.join.speed': '10',
};


const limits = create(LimitsSchema, { maxMovePoints: 512, maxTextBytes: 200 });

describe('settingsOf', () => {
  it('reads the numbers that the server tells in Welcome', () => {
    expect(settingsOf({ config: told, limits })).toEqual({
      attackRange: 64, attackCooldownTicks: 16, speed: 10, cellUnit: 16, tileUnit: 64,
      maxMovePoints: 512, maxTextBytes: 200,
    });
  });

  it('takes the sizes of the tile and the cell that the server tells, whatever they are', () => {
    const settings = settingsOf({ config: { ...told, 'world.tile_unit': '32', 'world.cell_unit': '8' }, limits });

    expect(settings).toMatchObject({ tileUnit: 32, cellUnit: 8 });
  });

  it('refuses a server that does not tell a number', () => {
    const { 'zonelayer.normal_attack.range': _range, ...rest } = told;

    expect(() => settingsOf({ config: rest, limits })).toThrow(/zonelayer.normal_attack.range/);
    expect(() => settingsOf({ config: told, limits: undefined })).toThrow(SettingsError);
  });

  it('refuses a value that is not a number, or a size that is not a whole number above 0', () => {
    expect(() => settingsOf({ config: { ...told, 'zonelayer.normal_attack.range': '"far"' }, limits })).toThrow(/not a number/);
    expect(() => settingsOf({ config: { ...told, 'world.cell_unit': '0' }, limits })).toThrow(/world.cell_unit/);
  });

  it('takes a server that tells no limit of the text, which is only a hint', () => {
    const noText = create(LimitsSchema, { maxMovePoints: 512 });

    expect(settingsOf({ config: told, limits: noText }).maxTextBytes).toBeUndefined();
  });
});
