import { newWalk, stepWalk, walkDone, type Walk } from '../world/walk.js';
import type { Prediction, Rule, RuleWorld, SelfState } from './rule.js';
import { MOVE_TO_KIND } from '../game/commands.js';
import type { Point } from '../world/geometry.js';

// TICKS_MAX is how many ticks a walk is worked out for at most: a way across the whole map is a few
// hundred.
const TICKS_MAX = 100_000;

// MoveCommand is a move of the player: the points that were sent.
export interface MoveCommand {
  points: readonly Point[];
}

// MoveRule predicts a move with the walk of the server: a tick goes along the points as far as the
// speed goes (world/walk.ts, tested against the walks that the server made).
export const MoveRule: Rule<MoveCommand> = {
  kind: MOVE_TO_KIND,
  predict: (command, startTick, before, world) => new MovePrediction(command, startTick, before, world),
};

class MovePrediction implements Prediction {
  // the places at the end of each tick, from startTick, worked out as far as they are asked for
  private readonly places: SelfState[] = [];
  private walk: Walk;
  private readonly points: readonly Point[];
  private ended = false;

  constructor(
    command: MoveCommand,
    readonly startTick: number,
    private readonly before: SelfState,
    private readonly world: RuleWorld,
  ) {
    this.points = command.points;
    this.walk = newWalk(command.points);
  }

  get endTick(): number {
    this.work(Infinity);
    return this.startTick + this.places.length - 1;
  }

  stateAt(tick: number): SelfState {
    if (tick < this.startTick) return this.before;
    this.work(tick - this.startTick);
    return this.places[Math.min(tick - this.startTick, this.places.length - 1)] ?? this.before;
  }

  // headingOf is the stretch that the character is on at the end of the tick that it went from `at`
  // in: the one it is going along, or the last of the walk when the walk ended in the tick.
  private headingOf(at: Point): Point | undefined {
    const points = this.points;
    const done = walkDone(this.walk);
    // the stretch is from the point before the one that the character is going to, or from where the
    // command began for the first
    const index = done ? points.length - 1 : this.walk.next;
    const target = points[index];
    const origin = index > 0 ? points[index - 1] : this.before;
    if (target === undefined || origin === undefined) return undefined;
    const x = target.x - origin.x;
    const y = target.y - origin.y;
    if (x !== 0 || y !== 0) return { x, y };
    const previous = this.places[this.places.length - 1]?.heading ?? { x: target.x - at.x, y: target.y - at.y };
    return previous.x !== 0 || previous.y !== 0 ? previous : undefined;
  }

  // work goes on with the walk until the place at the end of tick number `index` is known, or the
  // walk has ended
  private work(index: number): void {
    while (!this.ended && this.places.length <= index) {
      const at = this.places[this.places.length - 1] ?? this.before;
      const step = stepWalk(this.world.collision, this.walk, at, this.world.speedAt(this.startTick + this.places.length), this.world.radius);
      this.walk = step.walk;
      const end = step.path[step.path.length - 1];
      if (end === undefined) {
        this.ended = true;
        break;
      }
      const heading = this.headingOf(at);
      this.places.push({ x: end.x, y: end.y, ...(heading === undefined ? {} : { heading }) });
      if (walkDone(this.walk) || this.places.length >= TICKS_MAX) this.ended = true;
    }
  }
}
