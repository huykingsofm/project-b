import { SPECIES_PERSON, SPECIES_TOWNSFOLK, type Entity } from './model.js';

// What one character is to another, as the minimap tells it apart: itself, one that is in the
// same group (an ally), a townsfolk, a monster, or a person that is in another group or in none (an
// enemy).
export type Relation = 'self' | 'ally' | 'enemy' | 'monster' | 'townsfolk';

// relationOf is what the character of `other` is to the character of `self`. A character that is
// in no group (group 0) is the ally of nobody, not even of another that is in no group.
export function relationOf(self: Entity, other: Entity): Relation | undefined {
  const them = other.character;
  const us = self.character;
  if (them === undefined || us === undefined) return undefined;
  if (other.id === self.id) return 'self';
  if (them.species === SPECIES_TOWNSFOLK) return 'townsfolk';
  if (them.species !== SPECIES_PERSON) return 'monster';
  if (us.groupId !== 0n && them.groupId === us.groupId) return 'ally';
  return 'enemy';
}
