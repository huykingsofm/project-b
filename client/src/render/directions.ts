// A character is drawn in sixteen directions, from nine views that were drawn: the others are the
// views mirrored. The index 0 is east, and the indexes go round clockwise on the screen (south is
// 4, west 8, north 12).

export type View =
  | 'east' | 'ese' | 'southeast' | 'sse' | 'south' | 'north' | 'nne' | 'northeast' | 'ene';

const VIEWS: readonly View[] = [
  'east', 'ese', 'southeast', 'sse', 'south', 'sse', 'southeast', 'ese',
  'east', 'ene', 'northeast', 'nne', 'north', 'nne', 'northeast', 'ene',
];

const STEP = Math.PI / 8;

// headingOf is the direction, of the sixteen, of a movement on the screen, or `fallback` for no
// movement.
export function headingOf(dx: number, dy: number, fallback: number): number {
  if (Math.abs(dx) + Math.abs(dy) < 0.01) return fallback;
  return (Math.round(Math.atan2(dy, dx) / STEP) + 16) % 16;
}

export interface Facing {
  view: View;
  mirror: boolean;
}

// facingOf is the view to draw for a direction, and whether to mirror it: the directions that go
// to the west are the views of the east, mirrored.
export function facingOf(heading: number): Facing {
  const index = ((heading % 16) + 16) % 16;
  const view = VIEWS[index] ?? 'south';
  const angle = STEP * (index > 8 ? index - 16 : index);
  return { view, mirror: Math.cos(angle) < -1e-9 };
}
