import type { Welcome } from '../proto/transport/v1/transport_pb.js';

// SettingsError says that what the server told in Welcome cannot be used.
export class SettingsError extends Error {}

// Settings are the numbers of the game that the server tells the client when it logs in (the
// public variables of its configuration and its limits), so that the client acts at once on the same
// numbers. The client keeps the algorithm of the rules and none of these numbers.
export interface Settings {
  // attackRange is how far the nearest unit of the body of a target may be from the middle of the
  // attacker, in units
  attackRange: number;
  // attackCooldownTicks is how many ticks the cooldown of the normal attack is
  attackCooldownTicks: number;
  // speed is how far a character goes in a tick, in units, when it enters the world
  speed: number;
  // cellUnit is how many units a cell is wide and high: the grain that the walls are told in
  cellUnit: number;
  // tileUnit is how many units a tile is wide and high
  tileUnit: number;
  // maxMovePoints is how many points a move may go through at most
  maxMovePoints: number;
  // maxTextBytes is how long a line of chat may be; it is no more than a hint, since the server
  // refuses a longer one, and it is not told by every server
  maxTextBytes: number | undefined;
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
  const maxMovePoints = welcome.limits?.maxMovePoints ?? 0;
  if (maxMovePoints <= 0) throw new SettingsError('the server did not tell the points of a move');
  const maxText = welcome.limits?.maxTextBytes ?? 0;
  return {
    attackRange: number('zonelayer.normal_attack.range'),
    attackCooldownTicks: number('zonelayer.normal_attack.cooldown_ticks'),
    speed: number('world.join.speed'),
    cellUnit: positive('world.cell_unit'),
    tileUnit: positive('world.tile_unit'),
    maxMovePoints,
    maxTextBytes: maxText > 0 ? maxText : undefined,
  };
}
