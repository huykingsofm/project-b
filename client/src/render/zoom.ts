// The zoom is how many pixels of the screen a unit of the ground is. It is the player's to change,
// by the wheel of the mouse and by the keys + and -, between two limits.

export const ZOOM_DEFAULT = 1;
export const ZOOM_MIN = 0.45;
export const ZOOM_MAX = 1.65;
// KEY_FACTOR is how much a press of + or - changes the zoom.
export const KEY_FACTOR = 1.28;
const WHEEL_RATE = 0.0015;

// zoomedBy is the zoom after it is multiplied by the factor, kept between the limits.
export function zoomedBy(zoom: number, factor: number): number {
  return Math.min(ZOOM_MAX, Math.max(ZOOM_MIN, zoom * factor));
}

// wheelFactor is the factor that a turn of the wheel makes: forward (a negative delta) zooms in.
export function wheelFactor(deltaY: number): number {
  return Math.exp(-deltaY * WHEEL_RATE);
}
