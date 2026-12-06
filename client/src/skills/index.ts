import type { AreaOnGround } from '../game/skillArea.js';
import type { Point } from '../world/geometry.js';
import type { SkillSlot } from '../world/ownItems.js';
import {
  NORMAL_ATTACK_SKILL_ID, type Flight, type ShownActivity, type SkillDetail,
} from '../world/model.js';
import type { SkillCaster } from './caster.js';
import { DRAGON_FLIGHT } from './dragonFlight.js';
import type { SkillLook } from './look.js';
import { NORMAL_ATTACK } from './normalAttack.js';

// SkillAim is what a kind of skill is cast at: a character, which the caster goes to until it is in
// reach, or a point of the ground, which it is cast toward from where the caster is.
export type SkillAim = 'character' | 'point';

// SkillPress is how the key of a skill casts it: `aim` aims it, and a click casts it; `hold` casts
// it at once toward the mouse, and its release, or a left click, casts it again (a charge let go).
export type SkillPress = 'aim' | 'hold';

// ClientSkill is what the client knows of a kind of skill, in the file of the skill: how it is
// aimed and pressed, whether it is made again, what its press predicts, what of the activities of
// the caster refuses it, its formulas, and its look. Each skill decides these for itself, with the
// helpers of activities.ts and formulas.ts; the server decides what comes of a press.
export interface ClientSkill {
  skillId: number;
  aims: SkillAim;
  presses: SkillPress;
  // repeats says that a cast on a character is made again each time the skill is ready, until the
  // target dies or another order comes
  repeats: boolean;
  // keepsWalk says that a cast leaves the walk of the caster going (and an order to walk leaves its
  // held key down): the server's `beginCharacterSkillKeepingWalk`
  keepsWalk: boolean;
  // cooldownAtPress says whether a press, with the activities of the caster, starts the cooldown, as
  // the server starts it; one whose cooldown starts later (when its charge ends) waits for the server
  cooldownAtPress(activities: readonly ShownActivity[] | undefined): boolean;
  // refusedBy is the kind of the activity of the caster that refuses a press, 0 for none
  refusedBy(activities: readonly ShownActivity[] | undefined): number;
  // rangeUnits is how far it reaches from the caster now, a formula of the skill
  rangeUnits(caster: SkillCaster, activities: readonly ShownActivity[] | undefined, now: number): number;
  // cooldownMilliseconds is how long after its cast it cannot be cast again, a formula of the skill
  cooldownMilliseconds(caster: SkillCaster): number;
  // area is what it hits when it is cast from a place at the point aimed, drawn while it is aimed;
  // none for a skill that hits only its target
  area?(
    caster: SkillCaster, from: Point, aimedAt: Point, activities: readonly ShownActivity[] | undefined, now: number,
  ): AreaOnGround | undefined;
  // predictedActivity is the activity that a press starts, as the client shows it at once, from
  // where the caster stands toward the point aimed at; none for a press that starts none
  predictedActivity?(
    activities: readonly ShownActivity[] | undefined, from: Point, aimedAt: Point, caster: SkillCaster,
    now: number,
  ): ShownActivity | undefined;
  // predictedFlight is what a press throws, as the client shows it at once from the place where the
  // cast takes effect toward the point aimed at; none for a press that throws nothing
  predictedFlight?(
    activities: readonly ShownActivity[] | undefined, from: Point, toward: Point, caster: SkillCaster,
    now: number,
  ): Flight | undefined;
  look?: SkillLook;
}

// A Skill is a skill that the player's character owns, as a key aims it: its kind, what the client
// knows of the kind, and the character as the formulas read it.
export interface Skill {
  detail: SkillDetail;
  client: ClientSkill;
  caster: SkillCaster;
}

// CLIENT_SKILLS are the kinds of skill that the client knows, by the number that the server tells
// (R0: a new kind is a new file and an entry here). A kind that is not here (a passive skill) is not
// cast, and nothing of it is drawn.
const CLIENT_SKILLS: ReadonlyMap<number, ClientSkill> = new Map(
  [NORMAL_ATTACK, DRAGON_FLIGHT].map((skill) => [skill.skillId, skill]),
);

// clientSkillOf is what the client knows of the kind of skill, none for a kind it does not cast.
export function clientSkillOf(skillId: number): ClientSkill | undefined {
  return CLIENT_SKILLS.get(skillId);
}

// lookOfSkill is how what the kind of skill does is drawn, none for a kind that draws nothing.
export function lookOfSkill(skillId: number): SkillLook | undefined {
  return CLIENT_SKILLS.get(skillId)?.look;
}

// skillOfSlot is the skill in the slot of the skills when it is one that is cast, or nothing.
export function skillOfSlot(slotIndex: number, slots: readonly SkillSlot[], caster: SkillCaster): Skill | undefined {
  const detail = slots[slotIndex]?.skill;
  return detail === undefined ? undefined : castableSkill(detail, caster);
}

// normalAttackOf is the normal attack of the character, when it owns it.
export function normalAttackOf(owned: readonly SkillDetail[], caster: SkillCaster): Skill | undefined {
  const detail = owned.find((skill) => skill.skillId === NORMAL_ATTACK_SKILL_ID);
  return detail === undefined ? undefined : castableSkill(detail, caster);
}

// castableSkill is the skill as it is cast, or nothing for a kind that the client does not cast.
function castableSkill(detail: SkillDetail, caster: SkillCaster): Skill | undefined {
  const client = CLIENT_SKILLS.get(detail.skillId);
  return client === undefined ? undefined : { detail, client, caster };
}
