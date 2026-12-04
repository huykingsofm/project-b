import type { Atlas } from './catalog.js';
import { framesOf, type MonsterClip } from './monsterSheet.js';
import { CAST_MS } from './pose.js';

// MONSTER_SCALE is how large a cell of the sheet of a monster is drawn: a rabbit is about as high
// as a tile.
export const MONSTER_SCALE = 0.5;
// MONSTER_HOP is how far a monster goes, in units, for one turn of the frames of its walk.
export const MONSTER_HOP = 60;
const IDLE_TURNS_PER_SECOND = 0.8;

export interface MonsterFrame {
  clip: MonsterClip;
  index: number;
}

export interface MonsterInput {
  // travel is how far the monster has gone in all, in units
  travel: number;
  moving: boolean;
  // castAge is the milliseconds since the attack began, or undefined when there is none
  castAge: number | undefined;
  seconds: number;
  phase: number;
}

// monsterFrameOf is the frame of the monster of the sheet: the attack while it lasts, then the walk
// by how far it goes, and the frames of standing in turn.
export function monsterFrameOf(input: MonsterInput, atlas: Atlas): MonsterFrame {
  const turnOf = (clip: MonsterClip, turn: number): MonsterFrame => {
    const frames = framesOf(atlas, clip);
    return { clip, index: Math.min(frames - 1, Math.floor((turn - Math.floor(turn)) * frames)) };
  };
  if (input.castAge !== undefined && input.castAge >= 0 && input.castAge < CAST_MS) {
    return turnOf('attack', input.castAge / CAST_MS);
  }
  if (input.moving) return turnOf('walk', input.travel / MONSTER_HOP);
  return turnOf('idle', input.seconds * IDLE_TURNS_PER_SECOND + input.phase);
}
