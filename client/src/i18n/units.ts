import { wholePoints } from '../ui/points.js';
import type { ClientKey } from './clientWords.js';

// UnitWord is how an amount in a unit is written: the key of its message and the value that the
// message is given as `{value}`.
export interface UnitWord {
  readonly key: ClientKey;
  readonly value: number | Date;
}

// UNITS are the units of the quantities that the server tells, each with how its amount is written
// (R0: a new unit is a row).
export const UNITS: Readonly<Record<string, (amount: number) => UnitWord>> = {
  count: (amount) => ({ key: 'unit.count', value: amount }),
  flat: (amount) => ({ key: 'unit.flat', value: amount }),
  basis_points: (amount) => ({ key: 'unit.percent', value: amount / 100 }),
  permille: (amount) => ({ key: 'unit.percent', value: amount / 10 }),
  milliseconds: (amount) => ({ key: 'unit.seconds', value: amount / 1000 }),
  units: (amount) => ({ key: 'unit.units', value: amount }),
  units_per_second: (amount) => ({ key: 'unit.units_per_second', value: amount }),
  health: (amount) => ({ key: 'unit.health', value: wholePoints(amount) }),
  points: (amount) => ({ key: 'unit.flat', value: wholePoints(amount) }),
  instant_unix_milliseconds: (amount) => ({ key: 'unit.instant', value: new Date(amount) }),
};
