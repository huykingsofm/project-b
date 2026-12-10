import {
  MORTAL_PILL_LEVEL, breakthroughChance, breakthroughRefusal, nextStepOf, type BreakthroughRefusal,
} from '../../game/breakthrough.js';
import { qiToGoUpAt, stepAt, type Cultivation, type PotentialGroup } from '../../game/cultivation.js';
import type { CharacterDetail } from '../../world/model.js';
import type { OwnItems } from '../../world/ownItems.js';
import { wholePoints } from '../points.js';
import { HUD_STAT_ICON, HUD_STAT_NAME, statValues, type HudStatId } from '../hudModel.js';

// What the pages of the book show, worked out from the character of the player. Nothing here draws.

// BookItem is a stack in a slot: the URL of its picture and how many it holds.
export interface BookItem {
  image: string;
  count: number;
}

// BookSlot is a slot of the equipment, with the name of what goes in it.
export interface BookSlot {
  label: string;
  item: BookItem | undefined;
}

// BookStat is a row of the stat pages: its name, its value as it is written, and the URL of its
// icon when it has one.
export interface BookStat {
  name: string;
  value: string;
  icon: string | undefined;
}

// BookGroup is a group of potential: what its seal shows, its color, and what each point adds, in
// lines.
export interface BookGroup {
  // name is the name of the group in the content, which the commands are told by, and title what the
  // player reads
  name: string;
  title: string;
  seal: string;
  color: string;
  lines: string[];
}

// BookTexts are the words of the pages, in the language of the player, and the fonts they are
// written in.
export interface BookTexts {
  textFont: string;
  titleFont: string;
  inventoryKicker: string;
  cultivationKicker: string;
  cultivatorKicker: string;
  profileTitle: string;
  profileSubtitle: string;
  inventoryTitle: string;
  inventorySubtitle: string;
  potentialTitle: string;
  potentialSubtitle: string;
  effectTitle: string;
  effectSubtitle: string;
  statsTitle: string;
  statsSubtitle: string;
  agilityTitle: string;
  agilitySubtitle: string;
  spendOne: string;
  spendAll: string;
  reset: string;
  spentOf: string;
  turnLeft: string;
  turnRight: string;
  scrollUp: string;
  scrollDown: string;
  footers: readonly [string, string, string, string, string, string, string, string];
  seals: {
    profile: string; inventory: string; potential: string; stats: string; agility: string; breakthrough: string;
  };
  breakthroughTitle: string;
  breakthroughSubtitle: string;
  nextStepTitle: string;
  nextStepSubtitle: string;
  breakthroughButton: string;
  pillPlace: string;
  heldPills: string;
  noPills: string;
  chance: string;
  nextStepNone: string;
}

// BookView is all that the pages show.
export interface BookView {
  texts: BookTexts;
  // equipment is by the index of the slot on the server, 0 to 7
  equipment: BookSlot[];
  inventory: (BookItem | undefined)[];
  // inventoryRow is the first row of the inventory that the page shows
  inventoryRow: number;
  unspent: number;
  spent: number;
  groups: BookGroup[];
  statsLeft: BookStat[];
  statsRight: BookStat[];
  // name and realm of the character, written under the title of the first page
  who: string;
  breakthrough: BookBreakthrough;
}

// BookPill is a stack of breakthrough pills that the character holds: its picture, how many of it
// are not put in the breakthrough yet, and the id of the stack the server knows it by.
export interface BookPill {
  name: string;
  item: BookItem;
  left: number;
  inventoryItemId: bigint;
}

// BookBreakthrough is what the breakthrough pages show.
export interface BookBreakthrough {
  currentName: string;
  // qi and qiToGoUp are in hundredths; qiToGoUp is 0 for a step that has none
  qi: number;
  qiToGoUp: number;
  // nextName is nothing at the last step of the ladder
  nextName: string | undefined;
  nextLines: string[];
  // places are what the pill places hold, in order; each is the stack it was taken from
  places: (BookItem | undefined)[];
  held: BookPill[];
  // chance is in basis points
  chance: number;
  // status is the line under the button: the wait, the last result, or why it cannot be tried
  status: string;
  canTry: boolean;
}

// StatNames is what the book asks of the words: the name of a stat of the content, and of a group of
// potential.
export interface StatNames {
  statName(name: string): string;
  groupName(name: string): string;
}

// COLORS_OF_GROUPS is the color of the seal of each group of potential, by its name.
const COLORS_OF_GROUPS: Readonly<Record<string, string>> = {
  strength: '#8e4f40', spell: '#3c665b', agility: '#52714a', critical: '#7b5a44',
};
const OTHER_GROUP_COLOR = '#6b5a44';

// BASIS_POINTS_SUFFIX ends the name of a stat that is told in basis points: 100 of them are a percent.
const BASIS_POINTS_SUFFIX = '_basis_points';

// effectText is what a point adds of the stat, as it is written: "+10 Health", or "+0.1% Crit rate" for a
// stat in basis points.
export function effectText(names: StatNames, language: string, stat: string, perPoint: number): string {
  const name = names.statName(stat);
  if (!stat.endsWith(BASIS_POINTS_SUFFIX)) return `+${perPoint} ${name}`;
  const percent = (perPoint / 100).toLocaleString(language, { maximumFractionDigits: 2 });
  return `+${percent}% ${name}`;
}

// effectLines are the effects of a point of the group, two to a line.
export function effectLines(names: StatNames, language: string, group: PotentialGroup): string[] {
  const parts = group.stats.map((effect) => effectText(names, language, effect.stat, effect.perPoint));
  const lines: string[] = [];
  for (let at = 0; at < parts.length; at += 2) lines.push(parts.slice(at, at + 2).join(' · '));
  return lines;
}

// groupsOf are the groups of potential as the pages show them; sealOf is the mark on the seal of
// a group.
export function groupsOf(
  cultivation: Cultivation, names: StatNames, language: string, sealOf: (group: string) => string,
): BookGroup[] {
  return cultivation.groups.map((group) => ({
    name: group.name,
    title: names.groupName(group.name),
    seal: sealOf(group.name),
    color: COLORS_OF_GROUPS[group.name] ?? OTHER_GROUP_COLOR,
    lines: effectLines(names, language, group),
  }));
}

// The stats of the left page and of the right page, in order. `own` stats take their value from the
// stats of the character, and the others from the numbers of the HUD.
const LEFT_ROWS: readonly (HudStatId | 'max-health' | 'max-energy' | 'max-stamina')[] = [
  'max-health', 'max-energy', 'max-stamina',
  'physical-attack', 'magic-attack', 'physical-defense', 'magic-defense',
];
const RIGHT_ROWS: readonly HudStatId[] = [
  'critical-rate', 'critical-damage', 'accuracy', 'dodge', 'speed', 'sight', 'enlightenment', 'luck',
];
const OWN_ROW_NAMES = { 'max-health': 'max_health', 'max-energy': 'max_energy', 'max-stamina': 'max_stamina' } as const;
const PERCENT_ROWS: ReadonlySet<string> = new Set(['critical-rate', 'critical-damage']);

// statRowsOf are the rows of the two stat pages for the character.
export function statRowsOf(
  names: StatNames, urlOf: (picture: string) => string, detail: CharacterDetail,
  cellUnit: number, speedDelta: number, speedPercent: number,
): { left: BookStat[]; right: BookStat[] } {
  const values = statValues(detail, cellUnit, speedDelta, speedPercent);
  const own = {
    'max-health': wholePoints(detail.stats.maxHealth),
    'max-energy': wholePoints(detail.stats.maxEnergy),
    'max-stamina': wholePoints(detail.stats.maxStamina),
  };
  const row = (id: HudStatId | keyof typeof own): BookStat => {
    if (id in own) {
      const key = id as keyof typeof own;
      return { name: names.statName(OWN_ROW_NAMES[key]), value: String(own[key]), icon: undefined };
    }
    const stat = id as HudStatId;
    return {
      name: names.statName(HUD_STAT_NAME[stat]),
      value: `${values[stat]}${PERCENT_ROWS.has(stat) ? '%' : ''}`,
      icon: urlOf(`ui/icon/stat/${HUD_STAT_ICON[stat]}`),
    };
  };
  return { left: LEFT_ROWS.map(row), right: RIGHT_ROWS.map(row) };
}

// slotsOf are the stacks of the inventory in the order of its slots; a slot with none is nothing.
export function slotsOf(own: OwnItems, itemUrl: (itemId: number) => string): (BookItem | undefined)[] {
  return own.inventory.map((slot) => (slot.count > 0 ? { image: itemUrl(slot.itemId), count: slot.count } : undefined));
}

// BreakthroughInput is what the pages of the breakthrough are worked out from.
export interface BreakthroughInput {
  cultivation: Cultivation;
  majorRealm: number;
  minorRealm: number;
  qi: number;
  enlightenment: number;
  dead: boolean;
  cooldownLeftMilliseconds: number;
  // chosen are the stacks put in the places, by the id of the stack, one entry for each pill
  chosen: readonly bigint[];
  // stacks are the stacks of breakthrough pills that the character holds, with the level of the pill
  stacks: readonly { inventoryItemId: bigint; count: number; pillLevel: number; name: string; item: BookItem }[];
  // the words
  stepName(majorRealm: number, minorRealm: number): string;
  statLine(stat: string, amount: number): string;
  refusal(reason: BreakthroughRefusal | 'mortalPill', wait: string): string;
  lastResult: string;
  waitLabel(milliseconds: number): string;
}

// statLines are the stats of a step as lines of text, two to a line.
function statLines(input: BreakthroughInput, stats: Readonly<Record<string, number>>): string[] {
  const parts = Object.entries(stats).map(([stat, amount]) => input.statLine(stat, amount));
  const lines: string[] = [];
  for (let at = 0; at < parts.length; at += 2) lines.push(parts.slice(at, at + 2).join(' · '));
  return lines;
}

// breakthroughOf works out the pages of the breakthrough.
export function breakthroughOf(input: BreakthroughInput): BookBreakthrough {
  const { cultivation } = input;
  const current = stepAt(cultivation, input.majorRealm, input.minorRealm);
  const next = nextStepOf(cultivation, input.majorRealm, input.minorRealm);
  const qiToGoUp = qiToGoUpAt(cultivation, input.majorRealm, input.minorRealm);
  const used = new Map<bigint, number>();
  const taken = input.chosen.flatMap((id) => {
    const stack = input.stacks.find((each) => each.inventoryItemId === id);
    if (stack === undefined || (used.get(id) ?? 0) >= stack.count) return [];
    used.set(id, (used.get(id) ?? 0) + 1);
    return [stack];
  });
  const mortal = input.majorRealm === 0;
  const wrongPill = mortal && taken.some((stack) => stack.pillLevel !== MORTAL_PILL_LEVEL);
  const chance = next === undefined ? 0 : breakthroughChance(cultivation.breakthrough, {
    baseBasisPoints: current?.breakthroughBaseBasisPoints ?? 0,
    enlightenment: input.enlightenment,
    qi: input.qi,
    qiToGoUp,
    level: next.majorRealm,
    minorStepsEntered: next.minorRealm,
    pillLevels: taken.map((stack) => stack.pillLevel),
  });
  const refusal = wrongPill ? 'mortalPill' : breakthroughRefusal(
    input.dead, next, input.cooldownLeftMilliseconds, input.qi, qiToGoUp,
  );
  const wait = input.waitLabel(input.cooldownLeftMilliseconds);
  const status = [input.lastResult, refusal === undefined ? '' : input.refusal(refusal, wait)]
    .filter((part) => part !== '').join('  ·  ');
  return {
    currentName: input.stepName(input.majorRealm, input.minorRealm),
    qi: input.qi,
    qiToGoUp,
    nextName: next === undefined ? undefined : input.stepName(next.majorRealm, next.minorRealm),
    nextLines: next === undefined ? [] : statLines(input, next.stats),
    places: Array.from({ length: cultivation.breakthrough.pillsAtMost }, (_, place) => taken[place]?.item),
    held: input.stacks
      .map((stack) => ({ name: stack.name, item: stack.item, left: stack.count - (used.get(stack.inventoryItemId) ?? 0), inventoryItemId: stack.inventoryItemId }))
      .filter((pill) => pill.left > 0),
    chance,
    status,
    canTry: refusal === undefined,
  };
}
