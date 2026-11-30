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
  private ended = false;

  constructor(
    command: MoveCommand,
    readonly startTick: number,
    private readonly before: SelfState,
    private readonly world: RuleWorld,
  ) {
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

  // work goes on with the walk until the place at the end of tick number `index` is known, or the
  // walk has ended
  private work(index: number): void {
    while (!this.ended && this.places.length <= index) {
      const at = this.places[this.places.length - 1] ?? this.before;
      const step = stepWalk(this.world.collision, this.walk, at, this.world.speed, this.world.radius);
      this.walk = step.walk;
      const end = step.path[step.path.length - 1];
      if (end === undefined) {
        this.ended = true;
        break;
      }
      this.places.push({ x: end.x, y: end.y });
      if (walkDone(this.walk) || this.places.length >= TICKS_MAX) this.ended = true;
    }
  }
}
