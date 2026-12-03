import type { Point } from '../world/geometry.js';

// The picture of the frame of the minimap is square, FRAME_SIZE pixels, and the map is drawn in
// the rectangle MAP_RECT of it, in pixels of the frame. The world is told in units, from its top
// left corner, with the north up.
export const FRAME_SIZE = 512;
export const MAP_RECT = { x: 21, y: 24, width: 470, height: 467 };

// minimapPoint is where a position of the world is in the pixels of the frame.
export function minimapPoint(world: { width: number; height: number }, at: Point): Point {
  return {
    x: MAP_RECT.x + (at.x / world.width) * MAP_RECT.width,
    y: MAP_RECT.y + (at.y / world.height) * MAP_RECT.height,
  };
}

// arrowAngle is how far the arrow of the player's character is turned, in radians, clockwise from
// the north: the picture points north, and a facing is 0 to 15 with 0 east, clockwise.
export function arrowAngle(facing: number): number {
  return (((facing + 4) % 16) / 16) * 2 * Math.PI;
}

// worldPointOf is the position of the world that a point of the frame is, the inverse of
// minimapPoint, and nothing when the point is outside the map of the frame.
export function worldPointOf(world: { width: number; height: number }, frame: Point): Point | undefined {
  const x = (frame.x - MAP_RECT.x) / MAP_RECT.width;
  const y = (frame.y - MAP_RECT.y) / MAP_RECT.height;
  if (x < 0 || y < 0 || x > 1 || y > 1) return undefined;
  return { x: x * world.width, y: y * world.height };
}
