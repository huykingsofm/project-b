import type { View } from './directions.js';

// How the sheet of the rabbit (public/assets/rabbit.webp, from the art draft) is read: cells of 96 by
// 96 pixels, 12 columns (two frames of standing, five of walking, five of attacking) and 18 rows
// (nine views, then the same nine in another colour). The feet are on the line BASELINE of the cell.
// The views are the ones of the characters, mirrored for the west.

export const RABBIT_CELL = 96;
export const RABBIT_BASELINE = 81;
export const RABBIT_COLUMNS = 12;

export const RABBIT_CLIPS = {
  idle: { column: 0, frames: 2 },
  walk: { column: 2, frames: 5 },
  attack: { column: 7, frames: 5 },
} as const;

export type RabbitClip = keyof typeof RABBIT_CLIPS;

// RABBIT_ROWS is the row of each view in the sheet, in the first colour.
const RABBIT_ROWS: Record<View, number> = {
  east: 0, ese: 1, southeast: 2, sse: 3, south: 4, ene: 5, northeast: 6, nne: 7, north: 8,
};

// rabbitRowOf is the row of the sheet that a view is in.
export function rabbitRowOf(view: View): number {
  return RABBIT_ROWS[view];
}

// rabbitColumnOf is the column of a frame of a clip.
export function rabbitColumnOf(clip: RabbitClip, index: number): number {
  const { column, frames } = RABBIT_CLIPS[clip];
  return column + (((index % frames) + frames) % frames);
}
