import { NORMAL_ATTACK_SKILL_ID } from '../world/model.js';
import { skillRefusedBy } from './activities.js';
import { skillNumber } from './caster.js';
import type { ClientSkill } from './index.js';

const NAME = 'normal_attack';

// normalAttackRangeUnitsOf is how far the normal attack reaches: its least range, and the range of
// the weapon worn added to it (the formula `normal_attack.range_units`).
export function normalAttackRangeUnitsOf(minRangeUnits: number, weaponAttackRangeUnits: number): number {
  return minRangeUnits + weaponAttackRangeUnits;
}

// NORMAL_ATTACK hits one character within reach, again each time it is ready. It is instant: it
// starts no activity, and a busy activity of the caster refuses it.
export const NORMAL_ATTACK: ClientSkill = {
  skillId: NORMAL_ATTACK_SKILL_ID,
  aims: 'character',
  presses: 'aim',
  repeats: true,
  keepsWalk: false,
  cooldownAtPress: () => true,
  refusedBy: skillRefusedBy,
  rangeUnits: (caster) => normalAttackRangeUnitsOf(
    skillNumber(caster.numbers, NAME, 'min_range_units'), caster.weaponAttackRangeUnits,
  ),
  cooldownMilliseconds: (caster) => skillNumber(caster.numbers, NAME, 'cooldown_milliseconds'),
};
