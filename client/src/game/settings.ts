import { cultivationOf, type Cultivation } from './cultivation.js';
import type { Welcome } from '../proto/transport/v1/transport_pb.js';

// TERRAIN_ROAD is the number of the kind of ground that a road is, which the server tells.
export const TERRAIN_ROAD = 1;

// SettingsError says that what the server told in Welcome cannot be used.
export class SettingsError extends Error {}

// Settings are the numbers of the game that the server tells the client when it logs in (the
// public variables of its configuration and its limits), so that the client acts at once on the same
// numbers. The client keeps the algorithm of the rules and none of these numbers.
export interface Settings {
  // cellUnit is how many units a cell is wide and high: the grain that the walls are told in
  cellUnit: number;
  // speedDeltas is, for each kind of ground (the number of the kind), how many units for each second
  // it adds to the speed of whoever stands on it
  speedDeltas: ReadonlyMap<number, number>;
  // pickupRadius is how far, in units, the body of the character reaches an item that it picks up:
  // the square of the body meets the square of the item grown by it
  pickupRadius: number;
  // maxMovePoints is how many points a move may go through at most
  maxMovePoints: number;
  // maxTextBytes is how long a line of chat may be; it is no more than a hint, since the server
  // refuses a longer one, and it is not told by every server
  maxTextBytes: number | undefined;
  // configNumbers are the public numbers of the configuration, by their names, among them the
  // numbers of the skills (`skills.<skill>.<field>`) that their formulas read
  configNumbers: ReadonlyMap<string, number>;
  // cultivation is how a person cultivates: what its bars go up to, and the groups of its potential
  cultivation: Cultivation;
}

// settingsOf reads the settings from Welcome. It throws a SettingsError that says what is wrong
// when the server gives no value, or a value that is not a number or that cannot be used.
export function settingsOf(welcome: Pick<Welcome, 'config' | 'limits'>): Settings {
  const number = (name: string): number => {
    const text = welcome.config[name];
    if (text === undefined) throw new SettingsError(`the server did not tell ${name}`);
    const value: unknown = JSON.parse(text);
    if (typeof value !== 'number') throw new SettingsError(`${name} is not a number: ${text}`);
    return value;
  };
  const positive = (name: string): number => {
    const value = number(name);
    if (!Number.isInteger(value) || value <= 0) {
      throw new SettingsError(`${name} is ${value}, not a whole number above 0`);
    }
    return value;
  };
  const whole = (name: string): number => {
    const value = number(name);
    if (!Number.isInteger(value)) throw new SettingsError(`${name} is ${value}, not a whole number`);
    return value;
  };
  const maxMovePoints = welcome.limits?.maxMovePoints ?? 0;
  if (maxMovePoints <= 0) throw new SettingsError('the server did not tell the points of a move');
  const maxText = welcome.limits?.maxTextBytes ?? 0;
  return {
    cellUnit: positive('world.cell_unit'),
    speedDeltas: new Map([[TERRAIN_ROAD, whole('terrain.road.speed_delta_per_second')]]),
    pickupRadius: whole('zonelayer.pickup.radius'),
    maxMovePoints,
    maxTextBytes: maxText > 0 ? maxText : undefined,
    configNumbers: configNumbersOf(welcome.config),
    cultivation: cultivationWithin(welcome.config),
  };
}

// configNumbersOf is every value of the configuration that is a number, by its name.
function configNumbersOf(config: Readonly<Record<string, string>>): ReadonlyMap<string, number> {
  const numbers = new Map<string, number>();
  for (const [name, text] of Object.entries(config)) {
    try {
      const value: unknown = JSON.parse(text);
      if (typeof value === 'number') numbers.set(name, value);
    } catch {
      // a value that is not JSON is not a number
    }
  }
  return numbers;
}

// cultivationWithin reads the cultivation, and says what is wrong as a SettingsError.
function cultivationWithin(config: Readonly<Record<string, string>>): Cultivation {
  try {
    return cultivationOf(config);
  } catch (error) {
    throw new SettingsError(error instanceof Error ? error.message : String(error));
  }
}
