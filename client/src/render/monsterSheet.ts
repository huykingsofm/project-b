import type { Atlas } from './catalog.js';
import type { View } from './directions.js';

// How the sheet of a monster (the atlas `character/monster/<species>` of the catalog) is read: a row
// for each view, the clips of standing, walking and attacking side by side in the columns, and the
// feet on the line `baseline` of the cell. The views are the ones of the characters, mirrored for
// the west.

export type MonsterClip = 'idle' | 'walk' | 'attack';

// rowOf is the row of the sheet that a view is in.
export function rowOf(atlas: Atlas, view: View): number {
  const row = atlas.rows?.[view];
  if (row === undefined) throw new Error(`the sheet of the monster has no row for the view ${view}`);
  return row;
}

// framesOf is how many frames a clip has.
export function framesOf(atlas: Atlas, clip: MonsterClip): number {
  const frames = atlas.clips?.[clip]?.frames;
  if (frames === undefined) throw new Error(`the sheet of the monster has no clip ${clip}`);
  return frames;
}

// columnOf is the column of a frame of a clip.
export function columnOf(atlas: Atlas, clip: MonsterClip, index: number): number {
  const frames = framesOf(atlas, clip);
  return (atlas.clips?.[clip]?.column ?? 0) + (((index % frames) + frames) % frames);
}
