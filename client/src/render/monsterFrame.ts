import type { Atlas } from './catalog.js';
import { framesOf, type MonsterClip } from './monsterSheet.js';

// CAST_MS is how long the clip of an attack of a monster lasts, in milliseconds.
export const CAST_MS = 380;

// MONSTER_SCALE is how large a cell of the sheet of a monster is drawn: a rabbit is about as high
// as a tile.
export const MONSTER_SCALE = 0.5;
// MONSTER_HOP is how far a monster goes, in units, for one turn of the frames of its walk.
export const MONSTER_HOP = 60;
const IDLE_TURNS_PER_SECOND = 0.8;

// scaleOf is how large a cell of the sheet is drawn.
export function scaleOf(atlas: Atlas): number {
  return atlas.scale ?? MONSTER_SCALE;
}

// headHeightOf is how high the head of the monster of the sheet is over its feet, in the units of
// the screen, or nothing when the sheet does not say where its highest pixel is.
export function headHeightOf(atlas: Atlas): number | undefined {
  if (atlas.top === undefined) return undefined;
  return ((atlas.baseline ?? atlas.cell) - atlas.top) * scaleOf(atlas);
}

export interface MonsterFrame {
  clip: MonsterClip;
  index: number;
}

export interface MonsterInput {
  // travel is how far the monster has gone in all, in units
  travel: number;
  moving: boolean;
  // running is whether the server says that it runs: the run clip is drawn, and the walk clip when
  // the sheet has no run clip
  running: boolean;
  // castAge is the milliseconds since the attack began, or undefined when there is none
  castAge: number | undefined;
  // struckAge is the milliseconds since a blow landed on it, or undefined when none did
  struckAge?: number | undefined;
  seconds: number;
  phase: number;
}

// hurtMsOf is how long the clip `hurt` of the sheet lasts, or 0 when the sheet has none.
export function hurtMsOf(atlas: Atlas): number {
  const clip = atlas.clips?.hurt;
  return clip === undefined || clip.fps === undefined ? 0 : (clip.frames * 1000) / clip.fps;
}

// monsterFrameOf is the frame of the monster of the sheet: being hit while that lasts, then the
// attack while it lasts, then the walk by how far it goes, and the frames of standing in turn.
export function monsterFrameOf(input: MonsterInput, atlas: Atlas): MonsterFrame {
  const turnOf = (clip: MonsterClip, turn: number): MonsterFrame => {
    const frames = framesOf(atlas, clip);
    return { clip, index: Math.min(frames - 1, Math.floor((turn - Math.floor(turn)) * frames)) };
  };
  const hurtMs = hurtMsOf(atlas);
  if (input.struckAge !== undefined && input.struckAge >= 0 && input.struckAge < hurtMs) {
    return turnOf('hurt', input.struckAge / hurtMs);
  }
  if (input.castAge !== undefined && input.castAge >= 0 && input.castAge < CAST_MS) {
    return turnOf('attack', input.castAge / CAST_MS);
  }
  // a clip that says its fps plays by the time, else by how far the monster goes
  const turnOfTime = (clip: MonsterClip, fallback: number): MonsterFrame => {
    const fps = atlas.clips?.[clip]?.fps;
    if (fps === undefined) return turnOf(clip, fallback);
    return turnOf(clip, (input.seconds * fps) / framesOf(atlas, clip) + input.phase);
  };
  if (input.moving) {
    if (input.running && atlas.clips?.run !== undefined) return turnOfTime('run', 0);
    return turnOfTime('walk', input.travel / MONSTER_HOP);
  }
  return turnOfTime('idle', input.seconds * IDLE_TURNS_PER_SECOND + input.phase);
}
