import { frameAt } from '../render/actorClip.js';
import type { LookArt } from '../render/catalog.js';

// The preview of the character in the book: the character standing in the action `stand`, looking at a
// heading that two buttons turn, holding the sword when it holds one.

// FRONT_HEADING is the heading that looks at the player: south.
export const FRONT_HEADING = 4;

// HEADINGS is how many headings the atlases have.
export const HEADINGS = 16;

// PreviewFrame is what the preview draws at a time: the cell of the atlas, and whether the atlas is
// the one of the body holding the sword.
export interface PreviewFrame {
  column: number;
  row: number;
  armed: boolean;
}

// turnedHeading is the heading after a step of the buttons: +1 turns clockwise on the screen, -1
// the other way.
export function turnedHeading(heading: number, step: number): number {
  return (((heading + step) % HEADINGS) + HEADINGS) % HEADINGS;
}

// previewFrameOf is what the preview of the look draws at the time, in the heading, holding the
// sword when the character holds it.
export function previewFrameOf(look: LookArt, heading: number, armed: boolean, now: number): PreviewFrame {
  const stand = look.actions.stand;
  if (stand === undefined) throw new Error('the look has no action stand');
  return { column: frameAt(stand, now), row: heading, armed };
}
