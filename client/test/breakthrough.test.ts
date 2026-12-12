import { describe, expect, it } from 'vitest';
import {
  breakthroughChance, breakthroughRefusal, nextStepOf, waitLabel, type BreakthroughAttempt,
} from '../src/game/breakthrough.js';
import type { BreakthroughNumbers, Cultivation } from '../src/game/cultivation.js';
import { breakthroughOf, type BreakthroughInput } from '../src/ui/book/bookView.js';

const NUMBERS: BreakthroughNumbers = {
  enlightenmentBasisPoints: 20, surplusBasisPoints: 2000, greatestBasisPoints: 9500, pillBasisPoints: 1000,
  pillMinorStepLossBasisPoints: 100, pillHigherLevelBasisPoints: 1000, pillsAtMost: 3,
};

const attempt = (changes: Partial<BreakthroughAttempt>): BreakthroughAttempt => ({
  baseBasisPoints: 0, enlightenment: 0, qi: 0, qiToGoUp: 0, level: 0, minorStepsEntered: 0, pillLevels: [], ...changes,
});

// the same cases as the test of the chance on the server
describe('breakthroughChance', () => {
  it.each([
    ['the base alone', { baseBasisPoints: 7000 }, 7000],
    ['10 points of enlightenment add 200', { baseBasisPoints: 5000, enlightenment: 10 }, 5200],
    ['a surplus of half of what the step asks adds a tenth', { baseBasisPoints: 5000, qi: 3000, qiToGoUp: 2000 }, 6000],
    ['no qi to go up adds no surplus', { baseBasisPoints: 5000, qi: 3000 }, 5000],
    ['a pill of the level adds 10 points', { level: 2, pillLevels: [2] }, 1000],
    ['the third step of the realm takes 2 points off', { level: 2, minorStepsEntered: 2, pillLevels: [2] }, 800],
    ['a pill a level lower adds a tenth', { level: 2, pillLevels: [1] }, 100],
    ['a pill two levels lower adds a hundredth', { level: 3, pillLevels: [1] }, 10],
    ['a pill two levels higher adds 30 points', { level: 1, pillLevels: [3] }, 3000],
    ['three pills add up', { level: 1, pillLevels: [1, 1, 1] }, 3000],
    ['the chance is held at the greatest', { baseBasisPoints: 9000, level: 0, pillLevels: [0, 0] }, 9500],
  ] as const)('%s', (_name, changes, want) => {
    expect(breakthroughChance(NUMBERS, attempt(changes))).toBe(want);
  });
});

const step = (qiToGoUp: number, stats: Record<string, number> = {}) => ({
  name: '', qiToGoUp, stats, breakthroughBaseBasisPoints: 0, breakthroughCooldownMilliseconds: 0,
});

const CULTIVATION: Cultivation = {
  realms: [
    { name: 'mortal', entryStats: {}, steps: [step(0)] },
    { name: 'qi_refining', entryStats: { max_health: 1000 }, steps: [step(2000), step(0, { max_health: 500 })] },
  ],
  breakthrough: NUMBERS, experienceToGoUp: [], groups: [],
};

describe('nextStepOf', () => {
  it('goes from the last step of a realm to the first of the next, with what the realm adds', () => {
    expect(nextStepOf(CULTIVATION, 0, 0)).toEqual({ majorRealm: 1, minorRealm: 0, stats: { max_health: 1000 } });
  });

  it('goes to the next minor step with what it adds, and has none after the last step of the ladder', () => {
    expect(nextStepOf(CULTIVATION, 1, 0)).toEqual({ majorRealm: 1, minorRealm: 1, stats: { max_health: 500 } });
    expect(nextStepOf(CULTIVATION, 1, 1)).toBeUndefined();
  });
});

describe('breakthroughRefusal', () => {
  const next = { majorRealm: 1, minorRealm: 0, stats: {} };

  it.each([
    ['dead', [true, next, 0, 5000, 2000], 'dead'],
    ['the last step', [false, undefined, 0, 5000, 2000], 'lastStep'],
    ['the wait', [false, next, 1, 5000, 2000], 'waiting'],
    ['too little qi', [false, next, 0, 1999, 2000], 'tooLittleQi'],
    ['nothing to refuse', [false, next, 0, 2000, 2000], undefined],
  ] as const)('%s', (_name, [dead, following, left, qi, toGoUp], want) => {
    expect(breakthroughRefusal(dead, following, left, qi, toGoUp)).toBe(want);
  });
});

describe('waitLabel', () => {
  it('writes minutes and seconds under an hour, and hours from an hour', () => {
    expect(waitLabel(599_100)).toBe('10:00');
    expect(waitLabel(1_000)).toBe('0:01');
    expect(waitLabel(4_805_000)).toBe('1:20:05');
  });
});

describe('breakthroughOf', () => {
  const stack = (inventoryItemId: bigint, count: number, pillLevel: number) => ({
    inventoryItemId, count, pillLevel, name: `pill ${pillLevel}`, item: { image: 'x', count },
  });
  const input = (changes: Partial<BreakthroughInput>): BreakthroughInput => ({
    cultivation: CULTIVATION, majorRealm: 0, minorRealm: 0, qi: 0, enlightenment: 0, dead: false,
    cooldownLeftMilliseconds: 0, chosen: [], stacks: [stack(1n, 2, 1), stack(2n, 1, 2)],
    stepName: (major, minor) => `${major}.${minor}`, statLine: (stat, amount) => `${stat}+${amount}`,
    refusal: (reason, wait) => `${reason}:${wait}`, lastResult: '', waitLabel, ...changes,
  });

  it('puts the chosen pills in the places and lets a stack be put in as many times as it holds', () => {
    const view = breakthroughOf(input({ chosen: [1n, 1n, 1n] }));
    expect(view.places.map((place) => place !== undefined)).toEqual([true, true, false]);
    expect(view.held.map((pill) => [pill.inventoryItemId, pill.left])).toEqual([[2n, 1]]);
  });

  it('works out the chance of a mortal with a qi refining pill, and the stats of the step it reaches', () => {
    const view = breakthroughOf(input({ chosen: [1n] }));
    expect(view.chance).toBe(1000);
    expect(view.nextName).toBe('1.0');
    expect(view.nextLines).toEqual(['max_health+1000']);
    expect(view.canTry).toBe(true);
  });

  it('refuses a mortal that puts in a pill of another level, and tells why', () => {
    const view = breakthroughOf(input({ chosen: [2n] }));
    expect(view.canTry).toBe(false);
    expect(view.status).toBe('mortalPill:0:00');
  });

  it('shows the last result with the wait', () => {
    const view = breakthroughOf(input({ cooldownLeftMilliseconds: 61_000, lastResult: 'failed' }));
    expect(view.status).toBe('failed  ·  waiting:1:01');
    expect(view.canTry).toBe(false);
  });
});
