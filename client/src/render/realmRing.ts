import { Graphics } from 'pixi.js';
import { ringColorOf } from './ringColor.js';

// The ring at the feet of a person of a major realm from 1, and how wide it is.

// RING_WIDTH_PIXELS and RING_GROWTH_PIXELS are the half width of the ring of the realm 0, and how
// much wider it is for each realm; RING_HEIGHT_PIXELS is its half height.
const RING_WIDTH_PIXELS = 21;
const RING_GROWTH_PIXELS = 1.4;
const RING_HEIGHT_PIXELS = 5;

// ringOf is the ring of the major realm drawn round the origin, or nothing for the realm 0.
export function ringOf(realm: number): Graphics | undefined {
  const color = ringColorOf(realm);
  if (color === undefined) return undefined;
  return new Graphics()
    .ellipse(0, 0, RING_WIDTH_PIXELS + realm * RING_GROWTH_PIXELS, RING_HEIGHT_PIXELS)
    .stroke({ color, alpha: 0.7, width: realm === 1 ? 1 : 2 });
}
