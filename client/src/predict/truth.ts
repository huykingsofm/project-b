import type { WorldModel } from '../world/model.js';
import type { SelfState } from './rule.js';

// Truth is what the server told of the player's character: where it was at the end of each tick that
// the server told of, which tick that was last, and where it last put it. The prediction is checked
// against it and begins from it.
export interface Truth {
  // at is the character at the end of a tick, or nothing for a tick that the server has not told of
  at(tick: number): SelfState | undefined;
  // lastTick is the last tick that the server told of, or -Infinity when it told of none
  readonly lastTick: number;
  // last is where the server last put the character, or nothing when there is no character yet
  last(): SelfState | undefined;
}

// SelfTruth is the truth that the model of the world holds of the player's character.
export class SelfTruth implements Truth {
  constructor(private readonly world: WorldModel) {}

  at(tick: number): SelfState | undefined {
    const trail = this.world.zoneLayerOfSelf()?.trail ?? [];
    const last = trail[trail.length - 1];
    if (last === undefined || tick > last.tick) return undefined;
    for (let i = trail.length - 1; i >= 0; i--) {
      const step = trail[i] as { tick: number; x: number; y: number };
      if (step.tick <= tick) return { x: step.x, y: step.y };
    }
    const first = trail[0] as { fromX: number; fromY: number };
    return { x: first.fromX, y: first.fromY };
  }

  get lastTick(): number {
    const trail = this.world.zoneLayerOfSelf()?.trail ?? [];
    return trail[trail.length - 1]?.tick ?? -Infinity;
  }

  last(): SelfState | undefined {
    const self = this.world.selfEntity();
    return self === undefined ? undefined : { x: self.x, y: self.y };
  }
}
