// How the ring of an exit is played: kept apart from the view so that it needs no graphics.

// EXIT_PICTURE is the picture of the ring: the frames of one turn of its light.
export const EXIT_PICTURE = 'effect/portal';

// EXIT_FRAME_MS is how long each frame of the ring is shown.
export const EXIT_FRAME_MS = 85;

// exitFrameAt is the frame of the ring, out of `frames`, that is shown at the time.
export function exitFrameAt(frames: number, now: number): number {
  return Math.floor(now / EXIT_FRAME_MS) % frames;
}
