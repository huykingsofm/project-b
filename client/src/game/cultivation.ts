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

// Cultivation is the numbers of the ladder, of the levels and of the groups of potential.
export interface Cultivation {
  // qiToGoUp is, for each major realm and each minor step in it, the qi that the step needs to go
  // up, in hundredths; the last step of the last realm has none to go up to but the number is told
  qiToGoUp: readonly (readonly number[])[];
  // experienceToGoUp is, for each level from 0, the experience that it needs to go up
  experienceToGoUp: readonly number[];
  groups: readonly PotentialGroup[];
}

// QI_UNITS is how many units of spiritual qi a whole point has.
export const QI_UNITS = 100;

interface LadderText {
  steps: { qi_to_go_up: number }[];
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
  const ladder = read<LadderText[]>('cultivation.person.ladder');
  const levels = read<LevelsText>('cultivation.person.levels');
  const groups = read<GroupText[]>('potential.groups');
  return {
    qiToGoUp: ladder.map((realm) => realm.steps.map((step) => step.qi_to_go_up)),
    experienceToGoUp: levels.experience_to_go_up,
    groups: groups.map((group) => ({
      name: group.name,
      stats: group.stats.map((effect) => ({ stat: effect.stat, perPoint: effect.per_point })),
    })),
  };
}

// qiToGoUpAt is the qi that the step needs to go up, in hundredths; 0 for a step that the ladder has
// not (a major realm past the last shows the last).
export function qiToGoUpAt(cultivation: Cultivation, majorRealm: number, minorRealm: number): number {
  const realm = cultivation.qiToGoUp[Math.min(Math.max(majorRealm, 0), cultivation.qiToGoUp.length - 1)];
  return realm?.[Math.min(Math.max(minorRealm, 0), realm.length - 1)] ?? 0;
}

// experienceToGoUpAt is the experience that the level needs to go up, 0 at the greatest level.
export function experienceToGoUpAt(cultivation: Cultivation, level: number): number {
  return cultivation.experienceToGoUp[level] ?? 0;
}
