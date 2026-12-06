import type { WorldModel } from '../world/model.js';

// SkillCaster is what the formulas of a skill read of the player's own character : the
// public numbers of the configuration that Welcome told, and what the character wears. The client
// works a formula out only for its own character; what others must see exactly, the server tells.
export interface SkillCaster {
  // numbers are the public numbers of the configuration, by their names (`skills.<skill>.<field>`)
  numbers: ReadonlyMap<string, number>;
  // weaponAttackRangeUnits is how much the weapon that the character wears adds to the reach of the
  // normal attack (its property `attack_range`), 0 for none
  weaponAttackRangeUnits: number;
}

// skillNumber is the number of the skill that the configuration gives, `skills.<skill>.<field>`: 0
// when the server did not tell it, as the server reads a number that is not set.
export function skillNumber(numbers: ReadonlyMap<string, number>, skillName: string, field: string): number {
  return numbers.get(`skills.${skillName}.${field}`) ?? 0;
}

// casterOf is the player's own character as the formulas of the skills read it, with the numbers.
export function casterOf(world: WorldModel, numbers: ReadonlyMap<string, number>): SkillCaster {
  const weapon = world.selfEntity()?.character?.weaponItemId ?? 0;
  const reach = world.content.thingOf('item', weapon)?.properties
    .find((property) => property.name === 'attack_range')?.value;
  return { numbers, weaponAttackRangeUnits: reach?.kind === 'quantity' ? reach.amount : 0 };
}
