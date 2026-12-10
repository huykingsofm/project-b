import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import { motionAt } from '../world/motion.js';
import type { Motion } from '../world/model.js';
import type { Projection } from './projection.js';

// PresentedSelf is where the player's own character is drawn at a time, with what the player did over
// what the server told: nothing when it is not known.
export type PresentedSelf = (now: number) => (Point & { moving: boolean; heading?: Point; pace?: number }) | undefined;

// MOVING_TICKS is how long, in ticks from the start of its last step, an entity is still taken to be
// moving: its step and a little more.
const MOVING_TICKS = 1.6;

// Placer says where on the screen an entity is drawn at a time, and whether it is moving. The
// player's own character is where the prediction puts it; any other is on the move that the server
// told, over the tick that it came in.
export class Placer {
  constructor(
    private readonly projection: Projection,
    // tickMs is the length of a tick of the server: a move is shown over one tick
    private readonly tickMs: number,
    private readonly presentedSelf?: PresentedSelf,
    // drawnTickAt is the tick of the server, with a fraction, that the characters of others are drawn
    // at, or nothing when it is not known: they are drawn a little behind the server, by the steps
    // that it told, so that they move evenly whatever the time that each frame came at
    private readonly drawnTickAt?: (now: number) => number | undefined,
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
  screenOf(
    entity: Entity, isSelf: boolean, now: number,
  ): Point & { moving: boolean; heading?: Point; facing?: number; pace?: number } {
    const presented = isSelf ? this.presentedSelf?.(now) : undefined;
    if (presented !== undefined) {
      return {
        ...this.projection.toScreen(presented.x, presented.y),
        moving: presented.moving,
        ...(presented.heading === undefined ? {} : { heading: presented.heading }),
        ...(presented.pace === undefined ? {} : { pace: presented.pace }),
      };
    }
    const motion = entity.motion;
    if (motion === undefined) return { ...this.projection.toScreen(entity.x, entity.y), moving: false };
    const drawn = this.drawnTickAt?.(now);
    if (drawn !== undefined && entity.steps !== undefined && entity.steps.length > 0) {
      return this.screenOfSteps(entity, entity.steps, drawn);
    }
    const t = (now - motion.startedAt) / this.tickMs;
    const k = Math.min(Math.max(t, 0), 1);
    const at = motionAt(motion, k);
    return { ...this.projection.toScreen(at.x, at.y), moving: t < 1.6 };
  }

  // screenOfSteps is where an entity is at the tick `drawn` (with a fraction) of the steps that the
  // server told of it: a step of the tick n goes from the end of the tick n - 1 to the end of n, and
  // between steps it stands where the one before ended. Before its first kept step it is where that
  // began, and after its last (when the server has told no more) where that ended.
  private screenOfSteps(
    entity: Entity, steps: readonly Motion[], drawn: number,
  ): Point & { moving: boolean; facing: number } {
    const first = steps[0] as Motion;
    if (drawn <= first.tick - 1) {
      const at = motionAt(first, 0);
      return { ...this.projection.toScreen(at.x, at.y), moving: false, facing: first.facing };
    }
    let shown = first;
    for (const step of steps) {
      if (step.tick - 1 <= drawn) shown = step;
    }
    const at = motionAt(shown, Math.min(Math.max(drawn - (shown.tick - 1), 0), 1));
    // it is still moving for a little after a step ends, so that the clip does not stop between two
    // steps, and stops when the server tells no more
    const moving = drawn - (shown.tick - 1) < MOVING_TICKS;
    return { ...this.projection.toScreen(at.x, at.y), moving, facing: shown.facing };
  }
}
