import type { Settings } from './settings.js';

// A Skill is what a key asks the character to do: the keys of the key map are the skills, and every
// skill is made the same way, so a new one is a new entry. What a skill aims at is a character or a
// point of the ground; its range is shown while the player aims it.
export interface Skill {
  name: string;
  // key is the key that starts the aim, as KeyboardEvent.key says it, in lower case
  key: string;
  aims: 'character' | 'point';
  // range is the radius of the circle that is shown around the character while it is aimed, in units
  range: number;
}

// skillsOf is the skills of the key map, by key, with the numbers that the server told. The normal
// attack is the first, and a special one: it aims at a character, and its range is the range of the
// attack.
export function skillsOf(settings: Settings): ReadonlyMap<string, Skill> {
  const normalAttack: Skill = {
    name: 'normal attack',
    key: 'a',
    aims: 'character',
    range: settings.attackRange,
  };
  return new Map([[normalAttack.key, normalAttack]]);
}
