import type { CharacterDetail } from '../world/model.js';
import { wholePoints } from './points.js';

// The numbers of the HUD, worked out from the character of the player. Nothing here draws.

// The realms of the HUD, in order: the major realm that the server tells counts from 0, and one
// beyond the last shows the last. `ink` is the color of the arc of the spiritual qi.
export const HUD_REALMS = [
  { id: 'mortal', ink: '#f5ecd9', showsMinorRealm: false },
  { id: 'qi-refining', ink: '#6dcfff', showsMinorRealm: true },
  { id: 'foundation', ink: '#8de3a2', showsMinorRealm: true },
  { id: 'golden-core', ink: '#ffc364', showsMinorRealm: true },
  { id: 'nascent-soul', ink: '#c799ef', showsMinorRealm: true },
  { id: 'spirit-transformation', ink: '#f48272', showsMinorRealm: true },
] as const;

// TODO: the experience that a level needs and the spiritual qi that a realm needs have no rule yet.
// Until they do, each arc is filled by its number over this one.
export const EXPERIENCE_ARC_FULL = 1000;
export const SPIRITUAL_QI_ARC_FULL = 1000;

export type HudStatId =
  | 'physical-attack' | 'magic-attack' | 'physical-defense' | 'magic-defense'
  | 'critical-rate' | 'critical-damage' | 'accuracy' | 'dodge'
  | 'speed' | 'sight' | 'enlightenment' | 'luck';

// HUD_STAT_ORDER is the order of the grid, a column after a column of four.
export const HUD_STAT_ORDER: readonly HudStatId[] = [
  'physical-attack', 'magic-attack', 'physical-defense', 'magic-defense',
  'critical-rate', 'critical-damage', 'accuracy', 'dodge',
  'speed', 'sight', 'enlightenment', 'luck',
];

// HUD_STAT_NAME is the name of each stat in the content of the world, which its word is keyed by
// (`stat.<name>.name`).
export const HUD_STAT_NAME: Readonly<Record<HudStatId, string>> = {
  'physical-attack': 'physical_attack', 'magic-attack': 'magic_attack',
  'physical-defense': 'physical_defense', 'magic-defense': 'magic_defense',
  'critical-rate': 'critical_rate_basis_points', 'critical-damage': 'critical_damage_basis_points',
  accuracy: 'accuracy', dodge: 'dodge', speed: 'walk_speed_per_second', sight: 'sight_units',
  enlightenment: 'enlightenment', luck: 'luck',
};

// The icon of each stat is the file of this name.
export const HUD_STAT_ICON: Readonly<Record<HudStatId, string>> = {
  'physical-attack': 'physical-attack', 'magic-attack': 'magic-attack',
  'physical-defense': 'physical-defense', 'magic-defense': 'spell-defense',
  'critical-rate': 'critical-chance', 'critical-damage': 'critical-damage',
  accuracy: 'accuracy', dodge: 'dodge', speed: 'speed', sight: 'vision-range',
  enlightenment: 'insight', luck: 'luck',
};

// fromBasisPoints is a number in basis points as the HUD shows it: 10,000 is 100, rounded to the
// nearest whole number.
export function fromBasisPoints(basisPoints: number): number {
  return Math.round(basisPoints / 100);
}

// statValues are the numbers that the grid shows, each rounded to a whole number. The speed is in
// units a second: the speed that the server tells, cut to the percent that its activities keep
// (`speedPercent`, 100 for none), with what the ground under the character adds to it
// (`speedDelta`, also units a second); and the sight in cells of the zone (0 when its size is not known).
export function statValues(
  detail: CharacterDetail, cellUnit: number, speedDelta: number, speedPercent: number,
): Record<HudStatId, number> {
  const { stats } = detail;
  return {
    'physical-attack': wholePoints(stats.physicalAttack),
    'magic-attack': wholePoints(stats.magicAttack),
    'physical-defense': wholePoints(stats.physicalDefense),
    'magic-defense': wholePoints(stats.magicDefense),
    'critical-rate': fromBasisPoints(stats.criticalRateBasisPoints),
    'critical-damage': fromBasisPoints(stats.criticalDamageBasisPoints),
    accuracy: fromBasisPoints(stats.accuracy),
    dodge: fromBasisPoints(stats.dodge),
    speed: stats.walkSpeedPerSecond > 0
      ? Math.max(0, Math.round((speedOf(detail) * speedPercent) / 100 + speedDelta)) : 0,
    sight: cellUnit > 0 ? Math.round(stats.sightUnits / cellUnit) : 0,
    enlightenment: stats.enlightenment,
    luck: stats.luck,
  };
}

// realmIndexOf is the realm of the HUD that a major realm of the server is shown as.
export function realmIndexOf(majorRealm: number): number {
  return Math.min(Math.max(majorRealm, 0), HUD_REALMS.length - 1);
}

// share is how full a bar is, from 0 to 1, of `value` over `full`.
export function share(value: number, full: number): number {
  return full > 0 ? Math.min(1, Math.max(0, value / full)) : 0;
}

// speedOf is how many units a second the character goes now: the walk speed, and the run speed
// bonus too while the server says that it runs.
function speedOf(detail: CharacterDetail): number {
  return detail.stats.walkSpeedPerSecond + (detail.running ? detail.stats.runSpeedBonusPerSecond : 0);
}

// hudKey is a text that is the same for two states of the character that the HUD shows the same.
// The ID is a bigint, which JSON cannot write, so it goes in as text.
export function hudKey(
  detail: CharacterDetail, cellUnit: number, speedDelta: number, speedPercent: number,
): string {
  return JSON.stringify([
    detail.id.toString(), detail.health, detail.energy, detail.stamina, detail.running, detail.stats, detail.progress, cellUnit,
    speedDelta, speedPercent,
  ]);
}
