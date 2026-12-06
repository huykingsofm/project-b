// POINT_UNITS is how many units a whole point of health, energy, stamina, attack and defense has: the
// server counts in units, so that a part of a point can be paid and healed.
export const POINT_UNITS = 100;

// wholePoints is an amount of units as the whole points that the player reads, rounded up (a
// character with 40 units of health has 1 point). An amount below 0 is rounded the same way
// from 0, so a change of -40 units is -1.
export function wholePoints(units: number): number {
  return units < 0 ? -Math.ceil(-units / POINT_UNITS) : Math.ceil(units / POINT_UNITS);
}
