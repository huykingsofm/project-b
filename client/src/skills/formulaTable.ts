import { dragonFlightChargedRangeUnits } from './dragonFlight.js';
import { partOfCooldown } from './formulas.js';
import { normalAttackRangeUnitsOf } from './normalAttack.js';

// SKILL_FORMULAS are the formulas of the skills that the server runs as well, by the names of
// action/skill_formula.go, each given its inputs by name: the vectors that Go writes
// (server/game/worldfile/testdata/skill_formula_vectors.json) give each its inputs and what the
// server found, and test/skillFormulaVectors.test.ts finds the same here (R0: a new formula of the
// server is a new entry).
export const SKILL_FORMULAS: ReadonlyMap<string, (inputs: Readonly<Record<string, number>>) => number> = new Map([
  ['normal_attack.range_units', (inputs) =>
    normalAttackRangeUnitsOf(inputs.min_range_units ?? 0, inputs.weapon_attack_range_units ?? 0)],
  ['dragon_flight.range_units', (inputs) => dragonFlightChargedRangeUnits(
    inputs.range_units ?? 0, inputs.max_range_units ?? 0, inputs.charge_milliseconds ?? 0,
    inputs.charged_milliseconds ?? 0,
  )],
  ['charge.broken_cooldown_milliseconds', (inputs) =>
    partOfCooldown(inputs.cooldown_milliseconds ?? 0, inputs.broken_cooldown_percent ?? 0)],
]);
