import type { Cultivation, BreakthroughNumbers } from './cultivation.js';

// What a breakthrough is, as the client works it out to show it: the step that it reaches, the chance
// of what the player put in, and why it cannot be tried. The server decides all of it; the chance is
// the same function as the server's, tested against the same cases.

// BASIS_POINTS_WHOLE is a whole, in basis points.
export const BASIS_POINTS_WHOLE = 10_000;

// BreakthroughAttempt is what decides the chance of a breakthrough.
export interface BreakthroughAttempt {
  // baseBasisPoints is the base of the step that the character is at
  baseBasisPoints: number;
  enlightenment: number;
  // qi and qiToGoUp are in hundredths
  qi: number;
  qiToGoUp: number;
  // level is the major realm of the step that the breakthrough reaches, and minorStepsEntered how far
  // into its realm it goes (0 for the first step)
  level: number;
  minorStepsEntered: number;
  // pillLevels are the levels of the pills put in, one for each pill
  pillLevels: readonly number[];
}

// pillBonus is the chance in basis points that a pill of the level adds to a breakthrough of the
// level that has gone into its realm by minorStepsEntered minor steps: a pill of the same level adds
// its number less what each minor step takes off; one n levels lower adds that over 10 to the n; one
// n levels higher adds that and n times what a higher level adds.
export function pillBonus(numbers: BreakthroughNumbers, pillLevel: number, level: number, minorStepsEntered: number): number {
  const same = Math.max(0, numbers.pillBasisPoints - minorStepsEntered * numbers.pillMinorStepLossBasisPoints);
  if (pillLevel === level) return same;
  if (pillLevel < level) return Math.trunc(same / 10 ** (level - pillLevel));
  return same + (pillLevel - level) * numbers.pillHigherLevelBasisPoints;
}

// breakthroughChance is the chance of the attempt in basis points, held between 0 and the greatest.
export function breakthroughChance(numbers: BreakthroughNumbers, attempt: BreakthroughAttempt): number {
  let chance = attempt.baseBasisPoints + attempt.enlightenment * numbers.enlightenmentBasisPoints;
  if (attempt.qiToGoUp > 0 && attempt.qi > attempt.qiToGoUp) {
    chance += Math.trunc(((attempt.qi - attempt.qiToGoUp) * numbers.surplusBasisPoints) / attempt.qiToGoUp);
  }
  for (const pillLevel of attempt.pillLevels) {
    chance += pillBonus(numbers, pillLevel, attempt.level, attempt.minorStepsEntered);
  }
  return Math.max(0, Math.min(chance, numbers.greatestBasisPoints));
}

// NextStep is the step that a breakthrough reaches, with the stats that reaching it adds.
export interface NextStep {
  majorRealm: number;
  minorRealm: number;
  stats: Readonly<Record<string, number>>;
}

// nextStepOf is the step after the one at the realm and the minor step, or nothing at the last step
// of the ladder.
export function nextStepOf(cultivation: Cultivation, majorRealm: number, minorRealm: number): NextStep | undefined {
  const realm = cultivation.realms[majorRealm];
  if (realm === undefined || minorRealm >= realm.steps.length) return undefined;
  if (minorRealm + 1 < realm.steps.length) {
    return { majorRealm, minorRealm: minorRealm + 1, stats: realm.steps[minorRealm + 1]?.stats ?? {} };
  }
  const following = cultivation.realms[majorRealm + 1];
  return following === undefined ? undefined : { majorRealm: majorRealm + 1, minorRealm: 0, stats: following.entryStats };
}

// BreakthroughRefusal is why a breakthrough cannot be tried now.
export type BreakthroughRefusal = 'dead' | 'lastStep' | 'waiting' | 'tooLittleQi';

// breakthroughRefusal is why the character cannot try a breakthrough now, or nothing when it can.
// qi and qiToGoUp are in hundredths, and cooldownLeft in milliseconds.
export function breakthroughRefusal(
  dead: boolean, next: NextStep | undefined, cooldownLeft: number, qi: number, qiToGoUp: number,
): BreakthroughRefusal | undefined {
  if (dead) return 'dead';
  if (next === undefined) return 'lastStep';
  if (cooldownLeft > 0) return 'waiting';
  if (qi < qiToGoUp) return 'tooLittleQi';
  return undefined;
}

// MORTAL_PILL_LEVEL is the only level of pill that a mortal may put in.
export const MORTAL_PILL_LEVEL = 1;

// waitLabel is how long a wait is written: "9:59" under an hour, "1:20:05" from an hour.
export function waitLabel(milliseconds: number): string {
  const total = Math.ceil(Math.max(milliseconds, 0) / 1000);
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = String(total % 60).padStart(2, '0');
  return hours > 0 ? `${hours}:${String(minutes).padStart(2, '0')}:${seconds}` : `${minutes}:${seconds}`;
}
