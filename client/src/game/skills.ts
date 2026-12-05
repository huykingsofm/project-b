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

// NORMAL_ATTACK_KEY aims the normal attack, which is not in a slot.
export const NORMAL_ATTACK_KEY = 'a';
// SKILL_SLOT_KEYS are the keys of the slots of the skills, in order, as KeyboardEvent.key says them
// in lower case.
export const SKILL_SLOT_KEYS: readonly string[] = ['q', 'w', 'e', 'r', 't', 'y'];

// CAST_OF_SKILL is how each kind of skill that the client can cast is cast, by the number of the
// kind that the server tells (R0: a new kind is a new entry): what it is aimed at, and whether it is
// made again. A kind that is not here is not cast.
const CAST_OF_SKILL: ReadonlyMap<number, { aims: SkillAim; repeats: boolean }> = new Map([
  [NORMAL_ATTACK_SKILL_ID, { aims: 'character', repeats: true }],
  [DRAGON_FLIGHT_SKILL_ID, { aims: 'point', repeats: false }],
]);

// skillOfKey is the skill that a key aims: the normal attack for NORMAL_ATTACK_KEY when the
// character owns it, or the skill in the slot of the key when it is one that is cast. Nothing for
// any other key.
export function skillOfKey(
  key: string, owned: readonly SkillDetail[], slots: readonly SkillSlot[],
): Skill | undefined {
  const slotIndex = SKILL_SLOT_KEYS.indexOf(key);
  const detail = key === NORMAL_ATTACK_KEY
    ? owned.find((skill) => skill.skillId === NORMAL_ATTACK_SKILL_ID)
    : slotIndex >= 0 ? slots[slotIndex]?.skill : undefined;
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
