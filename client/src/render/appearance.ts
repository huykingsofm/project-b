import type { BodyCell, LookArt } from './catalog.js';

// How a person is drawn: the look that its player chose gives its head, and with its major realm
// its body, a cell of the atlases of the bodies; the realm also gives its size and the ring at its
// feet. The server tells both, so every client draws a character the same. Of what it wears, only
// the weapon is drawn.

export interface Appearance {
  body: BodyCell;
  realm: number;
}

// NO_BODY is the body of a character whose look the catalog does not know.
const NO_BODY: BodyCell = { row: 0, column: 0 };

// REALM_RING_COLORS are the colors of the ring of each major realm from 1; a realm past the last
// takes the last, and the realm 0 has no ring.
export const REALM_RING_COLORS: readonly number[] = [0x6dcfff, 0x8de3a2, 0xffc364, 0xc799ef, 0xf48272];

// appearanceOf is how a person of the look is drawn at the major realm: the body of the look for
// the realm, or its last body past the last.
export function appearanceOf(look: LookArt | undefined, majorRealm: number): Appearance {
  const realm = Math.max(majorRealm, 0);
  const bodies = look?.bodies ?? [];
  return { body: bodies[Math.min(realm, bodies.length - 1)] ?? NO_BODY, realm };
}

// ringColorOf is the color of the ring of the major realm, or nothing for the realm 0.
export function ringColorOf(realm: number): number | undefined {
  if (realm <= 0) return undefined;
  return REALM_RING_COLORS[Math.min(realm, REALM_RING_COLORS.length) - 1];
}
