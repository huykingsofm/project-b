import type { BreakthroughNumbers, Cultivation } from '../src/game/cultivation.js';

// NO_BREAKTHROUGH is the numbers of a breakthrough that give nothing.
export const NO_BREAKTHROUGH: BreakthroughNumbers = {
  enlightenmentBasisPoints: 0, surplusBasisPoints: 0, greatestBasisPoints: 0, pillBasisPoints: 0,
  pillMinorStepLossBasisPoints: 0, pillHigherLevelBasisPoints: 0, pillsAtMost: 0,
};

// EMPTY_CULTIVATION is a cultivation with no realm, no level and no group.
export const EMPTY_CULTIVATION: Cultivation = {
  realms: [], breakthrough: NO_BREAKTHROUGH, experienceToGoUp: [], groups: [],
};
