// The color of the ring at the feet of a person of a major realm from 1.

// REALM_RING_COLORS are the colors of the ring of each major realm from 1; a realm past the last
// takes the last, and the realm 0 has no ring.
export const REALM_RING_COLORS: readonly number[] = [0x6dcfff, 0x8de3a2, 0xffc364, 0xc799ef, 0xf48272];

// ringColorOf is the color of the ring of the major realm, or nothing for the realm 0.
export function ringColorOf(realm: number): number | undefined {
  if (realm <= 0) return undefined;
  return REALM_RING_COLORS[Math.min(realm, REALM_RING_COLORS.length) - 1];
}
