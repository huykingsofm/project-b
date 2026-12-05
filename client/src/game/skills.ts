import type { SkillSlot } from '../world/ownItems.js';
import { DRAGON_FLIGHT_SKILL_ID, NORMAL_ATTACK_SKILL_ID, type SkillDetail } from '../world/model.js';

// A Skill is a skill that the character owns, as a key aims it: the numbers that the server told of
// it for the character, and what it aims at, a character or a point of the ground. Its range is
// shown while the player aims it.
export interface Skill {
  detail: SkillDetail;
  aims: SkillAim;
  // repeats says that a cast on a character is made again each time the skill is ready, until the
  // target dies or another order comes
  repeats: boolean;
}

// SkillAim is what a kind of skill is cast at: a character, which the caster goes to until it is in
// reach, or a point of the ground, which it is cast toward from where the caster is.
export type SkillAim = 'character' | 'point';

// CAST_OF_SKILL is how each kind of skill that the client can cast is cast, by the number of the
// kind that the server tells (R0: a new kind is a new entry): what it is aimed at, and whether it is
// made again. A kind that is not here is not cast.
const CAST_OF_SKILL: ReadonlyMap<number, { aims: SkillAim; repeats: boolean }> = new Map([
  [NORMAL_ATTACK_SKILL_ID, { aims: 'character', repeats: true }],
  [DRAGON_FLIGHT_SKILL_ID, { aims: 'point', repeats: false }],
]);

// skillOfSlot is the skill in the slot of the skills when it is one that is cast, or nothing.
export function skillOfSlot(slotIndex: number, slots: readonly SkillSlot[]): Skill | undefined {
  const detail = slots[slotIndex]?.skill;
  return detail === undefined ? undefined : castableSkill(detail);
}

// normalAttackOf is the normal attack of the character, when it owns it.
export function normalAttackOf(owned: readonly SkillDetail[]): Skill | undefined {
  const detail = owned.find((skill) => skill.skillId === NORMAL_ATTACK_SKILL_ID);
  return detail === undefined ? undefined : castableSkill(detail);
}

// castableSkill is the skill as it is cast, or nothing for a skill that is not cast (a passive one)
// or that the client does not know how to aim.
function castableSkill(detail: SkillDetail): Skill | undefined {
  const cast = CAST_OF_SKILL.get(detail.skillId);
  return !detail.castable || cast === undefined ? undefined : { detail, ...cast };
}
