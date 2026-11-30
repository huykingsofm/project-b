// The zoom is how many pixels of the screen a unit of the ground is. It is the player's to change,
// by the wheel of the mouse and by the buttons, between two limits.

export const ZOOM_DEFAULT = 1;
export const ZOOM_MIN = 0.45;
export const ZOOM_MAX = 1.65;
// BUTTON_FACTOR is how much a button changes the zoom.
export const BUTTON_FACTOR = 1.28;
const WHEEL_RATE = 0.0015;

// zoomedBy is the zoom after it is multiplied by the factor, kept between the limits, the lower of
// which may be raised by `least`.
export function zoomedBy(zoom: number, factor: number, least = ZOOM_MIN): number {
  return Math.min(ZOOM_MAX, Math.max(ZOOM_MIN, least, zoom * factor));
}

// leastZoomFor is the lowest zoom at which a screen of the size, in pixels, shows no more than the
// character sees: the server tells the client of what is within `sight` units of its character, so
// a screen that shows more would show empty ground. A character that sees nothing (or a sight that
// is not known) limits nothing.
export function leastZoomFor(sight: number, screenWidth: number, screenHeight: number): number {
  if (sight <= 0) return ZOOM_MIN;
  return Math.min(ZOOM_MAX, Math.max(ZOOM_MIN, Math.max(screenWidth, screenHeight) / 2 / sight));
}

// wheelFactor is the factor that a turn of the wheel makes: forward (a negative delta) zooms in.
export function wheelFactor(deltaY: number): number {
  return Math.exp(-deltaY * WHEEL_RATE);
}
