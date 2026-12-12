// What the server tells of how a person cultivates (the public variables `cultivation.person.ladder`,
// `cultivation.person.levels` and `potential.groups` of Welcome): the client only reads how far each
// bar goes and which groups the points go to; the server holds the rules and decides.

// PotentialEffect is how much of a stat (by its name in the content) a point of potential in a group
// adds.
export interface PotentialEffect {
  stat: string;
  perPoint: number;
}

// PotentialGroup is a group of stats that the points of potential go to, by the name that its words
// are keyed by (`potential_group.<name>.name`), with what each point adds.
export interface PotentialGroup {
  name: string;
  stats: readonly PotentialEffect[];
}

// CultivationStep is a minor step of a major realm: its name, the qi that it needs to go up, in
// hundredths (the last step of the last realm has none to go up to), the stats that reaching it adds
// by their names (the first step of a realm adds none: the realm does), the chance of a breakthrough
// from it before anything adds to it, in basis points, and how long its attempt makes the character
// wait.
export interface CultivationStep {
  name: string;
  qiToGoUp: number;
  stats: Readonly<Record<string, number>>;
  breakthroughBaseBasisPoints: number;
  breakthroughCooldownMilliseconds: number;
}

// CultivationRealm is a major realm: its name, what reaching its first step adds, and its steps.
export interface CultivationRealm {
  name: string;
  entryStats: Readonly<Record<string, number>>;
  steps: readonly CultivationStep[];
}

// BreakthroughNumbers are the numbers of a breakthrough that are the same for every step, in basis
// points (`cultivation.person.breakthrough.*`), and how many pills a breakthrough takes at most.
export interface BreakthroughNumbers {
  enlightenmentBasisPoints: number;
  surplusBasisPoints: number;
  greatestBasisPoints: number;
  pillBasisPoints: number;
  pillMinorStepLossBasisPoints: number;
  pillHigherLevelBasisPoints: number;
  pillsAtMost: number;
}

// Cultivation is the numbers of the ladder, of the levels, of the breakthrough and of the groups of
// potential.
export interface Cultivation {
  realms: readonly CultivationRealm[];
  breakthrough: BreakthroughNumbers;
  // experienceToGoUp is, for each level from 0, the experience that it needs to go up
  experienceToGoUp: readonly number[];
  groups: readonly PotentialGroup[];
}

// QI_UNITS is how many units of spiritual qi a whole point has.
export const QI_UNITS = 100;

interface LadderText {
  name: string;
  entry_stats: Record<string, number>;
  steps: {
    name: string;
    qi_to_go_up: number;
    stats: Record<string, number>;
    breakthrough_base_basis_points: number;
    breakthrough_cooldown_milliseconds: number;
  }[];
}

interface LevelsText {
  experience_to_go_up: number[];
}

interface GroupText {
  name: string;
  stats: { stat: string; per_point: number }[];
}

// cultivationOf reads the cultivation from the public configuration of Welcome. It throws an error
// that says what is wrong when the server does not tell it, or tells it as no list.
export function cultivationOf(config: Readonly<Record<string, string>>): Cultivation {
  const read = <T>(name: string): T => {
    const text = config[name];
    if (text === undefined) throw new Error(`the server did not tell ${name}`);
    return JSON.parse(text) as T;
  };
  const number = (name: string): number => read<number>(`cultivation.person.breakthrough.${name}`);
  const ladder = read<LadderText[]>('cultivation.person.ladder');
  const levels = read<LevelsText>('cultivation.person.levels');
  const groups = read<GroupText[]>('potential.groups');
  return {
    realms: ladder.map((realm) => ({
      name: realm.name,
      entryStats: realm.entry_stats ?? {},
      steps: realm.steps.map((step) => ({
        name: step.name,
        qiToGoUp: step.qi_to_go_up,
        stats: step.stats ?? {},
        breakthroughBaseBasisPoints: step.breakthrough_base_basis_points,
        breakthroughCooldownMilliseconds: step.breakthrough_cooldown_milliseconds,
      })),
    })),
    breakthrough: {
      enlightenmentBasisPoints: number('enlightenment_basis_points'),
      surplusBasisPoints: number('surplus_basis_points'),
      greatestBasisPoints: number('greatest_basis_points'),
      pillBasisPoints: number('pill_basis_points'),
      pillMinorStepLossBasisPoints: number('pill_minor_step_loss_basis_points'),
      pillHigherLevelBasisPoints: number('pill_higher_level_basis_points'),
      pillsAtMost: number('pills_at_most'),
    },
    experienceToGoUp: levels.experience_to_go_up,
    groups: groups.map((group) => ({
      name: group.name,
      stats: group.stats.map((effect) => ({ stat: effect.stat, perPoint: effect.per_point })),
    })),
  };
}

// stepAt is the step of the ladder at the realm and the minor step, a realm past the last shown as the
// last and a minor step past the last of its realm as the last of it; none when the ladder is empty.
export function stepAt(cultivation: Cultivation, majorRealm: number, minorRealm: number): CultivationStep | undefined {
  const realm = cultivation.realms[Math.min(Math.max(majorRealm, 0), cultivation.realms.length - 1)];
  return realm?.steps[Math.min(Math.max(minorRealm, 0), realm.steps.length - 1)];
}

// qiToGoUpAt is the qi that the step needs to go up, in hundredths; 0 for a step that the ladder has
// not.
export function qiToGoUpAt(cultivation: Cultivation, majorRealm: number, minorRealm: number): number {
  return stepAt(cultivation, majorRealm, minorRealm)?.qiToGoUp ?? 0;
}

// experienceToGoUpAt is the experience that the level needs to go up, 0 at the greatest level.
export function experienceToGoUpAt(cultivation: Cultivation, level: number): number {
  return cultivation.experienceToGoUp[level] ?? 0;
}
