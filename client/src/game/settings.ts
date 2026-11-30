import type { Welcome } from '../proto/transport/v1/transport_pb.js';
import { CELL, TILE } from '../world/collision.js';

// Settings are the numbers of the game that the server tells the client when it logs in (the
// public variables of its configuration), so that the client acts at once on the same numbers.
export interface Settings {
  // attackRange is how far the nearest unit of the body of a target may be from the middle of the
  // attacker, in units
  attackRange: number;
  // attackCooldownTicks is how many ticks the cooldown of the normal attack is
  attackCooldownTicks: number;
  // speed is how far a character goes in a tick, in units
  speed: number;
}

// settingsOf reads the settings from Welcome. It throws an Error that says what is wrong when the
// server gives no value, a value that is not a number, or a size of the tile or the cell that this
// client is not built for.
export function settingsOf(welcome: Pick<Welcome, 'config'>): Settings {
  const number = (name: string): number => {
    const text = welcome.config[name];
    if (text === undefined) throw new Error(`the server did not tell ${name}`);
    const value: unknown = JSON.parse(text);
    if (typeof value !== 'number') throw new Error(`${name} is not a number: ${text}`);
    return value;
  };
  for (const [name, built] of [['world.tile_unit', TILE], ['world.cell_unit', CELL]] as const) {
    if (number(name) !== built) {
      throw new Error(`the server says ${name} is ${number(name)}; this client is built for ${built}`);
    }
  }
  return {
    attackRange: number('zonelayer.normal_attack.range'),
    attackCooldownTicks: number('zonelayer.normal_attack.cooldown_ticks'),
    speed: number('world.join.speed'),
  };
}
