import { NORMAL_ATTACK_SKILL_ID, type SkillDetail } from '../world/model.js';

// A Skill is what a key asks the character to do: the keys of the key map are the skills, and every
// skill is made the same way, so a new one is a new entry of CLIENT_SKILLS. What a skill aims at is
// a character or a point of the ground; its range is shown while the player aims it.
export interface Skill {
  name: string;
  // key is the key that starts the aim, as KeyboardEvent.key says it, in lower case
  key: string;
  aims: 'character' | 'point';
  // range is the radius of the circle that is shown around the character while it is aimed, in units
  range: number;
}

// ClientSkill is what the client knows of a kind of skill that does not depend on the character:
// the key that aims it and what it aims at. The range is the one that the character that owns the
// skill has.
interface ClientSkill {
  name: string;
  key: string;
  aims: 'character' | 'point';
}

// CLIENT_SKILLS is the kinds of skill that the client can aim, by the number of the kind that the
// server tells. The normal attack is the first, and a special one: it aims at a character.
const CLIENT_SKILLS: ReadonlyMap<number, ClientSkill> = new Map([
  [NORMAL_ATTACK_SKILL_ID, { name: 'normal attack', key: 'a', aims: 'character' }],
]);

// skillsOf is the skills of the key map, by key, that the character owns: a character can aim only
// the skills that it owns, each with its own range.
export function skillsOf(owned: readonly SkillDetail[]): ReadonlyMap<string, Skill> {
  const skills = new Map<string, Skill>();
  for (const skill of owned) {
    const known = CLIENT_SKILLS.get(skill.skillId);
    if (known === undefined) continue;
    skills.set(known.key, { ...known, range: skill.rangeUnits });
  }
  return skills;
}

// reachOfNormalAttack is how far the normal attack of the character reaches, in units, and
// undefined when the character does not own it.
export function reachOfNormalAttack(owned: readonly SkillDetail[]): number | undefined {
  return owned.find((skill) => skill.skillId === NORMAL_ATTACK_SKILL_ID)?.rangeUnits;
}

// cooldownOfNormalAttack is how long the normal attack of the character cannot be used again after
// it hit, in milliseconds, and undefined when the character does not own it.
export function cooldownOfNormalAttack(owned: readonly SkillDetail[]): number | undefined {
  return owned.find((skill) => skill.skillId === NORMAL_ATTACK_SKILL_ID)?.cooldownMilliseconds;
}
