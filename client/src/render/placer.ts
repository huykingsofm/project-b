import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import { motionAt } from '../world/motion.js';
import type { Projection } from './projection.js';

// PresentedSelf is where the player's own character is drawn at a time, with what the player did over
// what the server told: nothing when it is not known.
export type PresentedSelf = (now: number) => (Point & { moving: boolean; heading?: Point }) | undefined;

// Placer says where on the screen an entity is drawn at a time, and whether it is moving. The
// player's own character is where the prediction puts it; any other is on the move that the server
// told, over the tick that it came in.
export class Placer {
  constructor(
    private readonly projection: Projection,
    // tickMs is the length of a tick of the server: a move is shown over one tick
    private readonly tickMs: number,
    private readonly presentedSelf?: PresentedSelf,
  ) {}

  // predicted says whether the player's own character is drawn from what the player did.
  predicted(now: number): boolean {
    return this.presentedSelf?.(now) !== undefined;
  }

  // screenOfGround is where on the screen a point of the ground is.
  screenOfGround(at: Point): Point {
    return this.projection.toScreen(at.x, at.y);
  }

  // heading, for the player's own character, is the direction of its walk in units of the ground.
  screenOf(entity: Entity, isSelf: boolean, now: number): Point & { moving: boolean; heading?: Point } {
    const presented = isSelf ? this.presentedSelf?.(now) : undefined;
    if (presented !== undefined) {
      return {
        ...this.projection.toScreen(presented.x, presented.y),
        moving: presented.moving,
        ...(presented.heading === undefined ? {} : { heading: presented.heading }),
      };
    }
    const motion = entity.motion;
    if (motion === undefined) return { ...this.projection.toScreen(entity.x, entity.y), moving: false };
    const t = (now - motion.startedAt) / this.tickMs;
    const k = Math.min(Math.max(t, 0), 1);
    const at = motionAt(motion, k);
    return { ...this.projection.toScreen(at.x, at.y), moving: t < 1.6 };
  }
}
