import { describe, expect, it } from 'vitest';
import { appearanceOf, REALM_RING_COLORS, ringColorOf } from '../src/render/appearance.js';

const look = { name: 'look_1', portrait: 'ui/portrait/style-0-base-1', bodies: [
  { row: 0, column: 1 }, { row: 2, column: 1 },
] };

describe('appearanceOf', () => {
  it('draws the body of the look for the realm, and its last body past the last', () => {
    expect(appearanceOf(look, 0)).toEqual({ body: { row: 0, column: 1 }, realm: 0 });
    expect(appearanceOf(look, 1)).toEqual({ body: { row: 2, column: 1 }, realm: 1 });
    expect(appearanceOf(look, 5)).toEqual({ body: { row: 2, column: 1 }, realm: 5 });
  });

  it('draws the first body for a look that the catalog does not know', () => {
    expect(appearanceOf(undefined, 3)).toEqual({ body: { row: 0, column: 0 }, realm: 3 });
  });
});

describe('ringColorOf', () => {
  it('puts no ring at the feet of the first realm, and the color of the last past the last', () => {
    expect(ringColorOf(0)).toBeUndefined();
    expect(ringColorOf(1)).toBe(REALM_RING_COLORS[0]);
    expect(ringColorOf(99)).toBe(REALM_RING_COLORS[REALM_RING_COLORS.length - 1]);
  });
});
