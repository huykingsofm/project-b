// What a blow that hits feels like, picked by how much of its health the target lost: the picture of
// the hit, the flash of the body, the push back and the shake of the screen. Every number here is
// the client's own: the server tells none of it (rule R2).

// HitWeight says how hard a blow was, by the share of the maximum health of the target that it took.
export type HitWeight = 'light' | 'medium' | 'heavy';

// MEDIUM_SHARE and HEAVY_SHARE are the least share of the maximum health that makes a blow medium
// and heavy; under MEDIUM_SHARE it is light.
export const MEDIUM_SHARE = 0.05;
export const HEAVY_SHARE = 0.15;

// DEFAULT_HIT_TINT is the colour that the picture of a hit is drawn in (the green of the swirl that
// the first effect had), for a skill that has no colour of its own.
export const DEFAULT_HIT_TINT = 0x85e4a0;

// HIT_TINT_BY_SKILL is the colour of the hit of a skill, by its number, for the skills that want
// another than the default.
export const HIT_TINT_BY_SKILL: ReadonlyMap<number, number> = new Map();

// hitTintOf is the colour that the picture of the hit of a skill is drawn in.
export function hitTintOf(skillId: number): number {
  return HIT_TINT_BY_SKILL.get(skillId) ?? DEFAULT_HIT_TINT;
}

// hitWeightOf is how hard a blow was that took `lost` points of a target with `maxHealth`.
export function hitWeightOf(lost: number, maxHealth: number): HitWeight {
  const share = maxHealth > 0 ? Math.abs(lost) / maxHealth : 0;
  if (share >= HEAVY_SHARE) return 'heavy';
  return share >= MEDIUM_SHARE ? 'medium' : 'light';
}

interface HitFeel {
  // flashMs is how long the body of the target flashes white, from FLASH_PEAK down to none
  flashMs: number;
  // pushPx and pushMs are how far the body goes back, out and in again, and how long that takes
  pushPx: number;
  pushMs: number;
  // shakePx and shakeMs are how far the screen shakes at first, down to none, and for how long
  shakePx: number;
  shakeMs: number;
}

export const HIT_FEEL: Readonly<Record<HitWeight, HitFeel>> = {
  light: { flashMs: 60, pushPx: 3, pushMs: 120, shakePx: 1, shakeMs: 90 },
  medium: { flashMs: 80, pushPx: 5, pushMs: 140, shakePx: 2, shakeMs: 120 },
  heavy: { flashMs: 110, pushPx: 8, pushMs: 180, shakePx: 4, shakeMs: 180 },
};

// FLASH_PEAK is how white the body is at the moment of the blow, from 0 to 1.
export const FLASH_PEAK = 0.75;

// flashOf is how white the body of the target is, from 0 to 1, `age` milliseconds after the blow.
export function flashOf(weight: HitWeight, age: number): number {
  const { flashMs } = HIT_FEEL[weight];
  return age < 0 || age >= flashMs ? 0 : FLASH_PEAK * (1 - age / flashMs);
}

// pushOf is how far the body of the target is pushed back, in pixels, `age` milliseconds after the
// blow: out and in again along one half wave.
export function pushOf(weight: HitWeight, age: number): number {
  const { pushPx, pushMs } = HIT_FEEL[weight];
  return age < 0 || age >= pushMs ? 0 : pushPx * Math.sin((Math.PI * age) / pushMs);
}

// shakeOf is by how much the screen is moved, in pixels, `age` milliseconds after a blow that was
// felt: it dies away as time goes.
export function shakeOf(weight: HitWeight, age: number): { x: number; y: number } {
  const { shakePx, shakeMs } = HIT_FEEL[weight];
  if (age < 0 || age >= shakeMs) return { x: 0, y: 0 };
  const left = 1 - age / shakeMs;
  return { x: shakePx * left * Math.sin(age * 0.9), y: shakePx * left * 0.6 * Math.cos(age * 1.3) };
}
