import type { CharacterProgress, CharacterStats } from '../src/world/model.js';

// aStats is the stats of a character with nothing but what is given: every other number is 0.
export function aStats(given: Partial<CharacterStats> = {}): CharacterStats {
  return {
    maxHealth: 0,
    maxEnergy: 0,
    physicalAttack: 0,
    magicAttack: 0,
    physicalDefense: 0,
    magicDefense: 0,
    criticalRateBasisPoints: 0,
    criticalDamageBasisPoints: 0,
    accuracy: 0,
    dodge: 0,
    walkSpeedPerSecond: 0,
    sightUnits: 0,
    radius: 0,
    enlightenment: 0,
    luck: 0,
    maxStamina: 0,
    runSpeedBonusPerSecond: 0,
    visibility: 0,
    ...given,
  };
}

// aProgress is the progress of a character with nothing but what is given: every other number is 0.
export function aProgress(given: Partial<CharacterProgress> = {}): CharacterProgress {
  return { spiritualQi: 0, majorRealm: 0, minorRealm: 0, experience: 0, level: 0, potentialPoints: 0, potentialSpentPoints: 0,
    ...given };
}
