import { describe, expect, it } from 'vitest';
import { create } from '@bufbuild/protobuf';
import { settingsOf, SettingsError } from '../src/game/settings.js';
import { LimitsSchema } from '../src/proto/transport/v1/transport_pb.js';

const told = {
  'world.cell_unit': '16',
  'terrain.road.speed_delta_per_second': '20',
  'zonelayer.pickup.radius': '128',
  'cultivation.person.ladder': '[{"name":"mortal","steps":[{"qi_to_go_up":1000},{"qi_to_go_up":2000}]}]',
  'cultivation.person.levels': '{"experience_to_go_up":[50,100],"points_per_level":5}',
  'potential.groups': '[{"name":"strength","stats":[]}]',
};


const limits = create(LimitsSchema, { maxMovePoints: 512, maxTextBytes: 200 });

describe('settingsOf', () => {
  it('reads the numbers that the server tells in Welcome', () => {
    expect(settingsOf({ config: told, limits })).toEqual({
      cellUnit: 16,
      speedDeltas: new Map([[1, 20]]),
      pickupRadius: 128,
      maxMovePoints: 512, maxTextBytes: 200,
      configNumbers: new Map([
        ['world.cell_unit', 16], ['terrain.road.speed_delta_per_second', 20],
        ['zonelayer.pickup.radius', 128],
      ]),
      cultivation: { qiToGoUp: [[1000, 2000]], experienceToGoUp: [50, 100], groups: [{ name: 'strength', stats: [] }] },
    });
  });

  it('keeps every value that is a number, by its name, and leaves out the others', () => {
    const settings = settingsOf({
      config: { ...told, 'skills.dragon_flight.range_units': '400', 'world.name': '"village"', 'bad': '{' },
      limits,
    });

    expect(settings.configNumbers.get('skills.dragon_flight.range_units')).toBe(400);
    expect(settings.configNumbers.has('world.name')).toBe(false);
    expect(settings.configNumbers.has('bad')).toBe(false);
  });

  it('reads how far the bars go from the ladder and the levels, and refuses a server that tells none', () => {
    const { 'potential.groups': _groups, ...rest } = told;

    expect(() => settingsOf({ config: rest, limits })).toThrow(/potential.groups/);
  });

  it('takes the size of the cell that the server tells, whatever it is', () => {
    const settings = settingsOf({ config: { ...told, 'world.cell_unit': '8' }, limits });

    expect(settings).toMatchObject({ cellUnit: 8 });
  });

  it('refuses a server that does not tell a number', () => {
    const { 'world.cell_unit': _cell, ...rest } = told;

    expect(() => settingsOf({ config: rest, limits })).toThrow(/world.cell_unit/);
    expect(() => settingsOf({ config: told, limits: undefined })).toThrow(SettingsError);
  });

  it('takes the speed that a road adds, which may be less than 0, and refuses a fraction', () => {
    const slow = { ...told, 'terrain.road.speed_delta_per_second': '-30' };

    expect(settingsOf({ config: slow, limits }).speedDeltas.get(1)).toBe(-30);
    expect(() => settingsOf({ config: { ...told, 'terrain.road.speed_delta_per_second': '1.5' }, limits }))
      .toThrow(/whole number/);
  });

  it('refuses a value that is not a number, or a size that is not a whole number above 0', () => {
    expect(() => settingsOf({ config: { ...told, 'world.cell_unit': '"far"' }, limits })).toThrow(/not a number/);
    expect(() => settingsOf({ config: { ...told, 'world.cell_unit': '0' }, limits })).toThrow(/world.cell_unit/);
  });

  it('takes a server that tells no limit of the text, which is only a hint', () => {
    const noText = create(LimitsSchema, { maxMovePoints: 512 });

    expect(settingsOf({ config: told, limits: noText }).maxTextBytes).toBeUndefined();
  });
});
