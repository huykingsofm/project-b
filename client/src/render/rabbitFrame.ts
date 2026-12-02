import { CAST_MS } from './pose.js';
import type { RabbitClip } from './rabbitAtlas.js';

// RABBIT_SCALE is how large a cell of the sheet is drawn: a rabbit is about as high as a tile.
export const RABBIT_SCALE = 0.5;
// RABBIT_HOP is how far a rabbit goes, in units, for one turn of its five frames of walking.
export const RABBIT_HOP = 60;
const IDLE_FRAMES_PER_SECOND = 0.8;

export interface RabbitFrame {
  clip: RabbitClip;
  index: number;
}

export interface RabbitInput {
  // travel is how far the rabbit has gone in all, in units
  travel: number;
  moving: boolean;
  // castAge is the milliseconds since the attack began, or undefined when there is none
  castAge: number | undefined;
  seconds: number;
  phase: number;
}

// rabbitFrameOf is the frame of the rabbit: the attack while it lasts, then the walk by how far it
// goes, and the two frames of standing in turn.
export function rabbitFrameOf(input: RabbitInput): RabbitFrame {
  if (input.castAge !== undefined && input.castAge >= 0 && input.castAge < CAST_MS) {
    return { clip: 'attack', index: Math.min(4, Math.floor((input.castAge / CAST_MS) * 5)) };
  }
  if (input.moving) {
    const turn = input.travel / RABBIT_HOP;
    return { clip: 'walk', index: Math.floor((turn - Math.floor(turn)) * 5) };
  }
  const beat = input.seconds * IDLE_FRAMES_PER_SECOND + input.phase;
  return { clip: 'idle', index: Math.floor((beat - Math.floor(beat)) * 2) };
}
