import { takeExit, type CommandSender } from '../game/commands.js';
import type { Exit } from '../world/model.js';
import type { Point } from '../world/geometry.js';

// RETRY_MS is how long the taker waits before it asks for the same exit again: the server may not
// have the character inside the area yet, or the zone it leads to may be full.
const RETRY_MS = 1000;

// exitAt is the exit whose area has the point, or nothing.
export function exitAt(at: Point, exits: readonly Exit[]): Exit | undefined {
  return exits.find((exit) => at.x >= exit.minX && at.x <= exit.maxX && at.y >= exit.minY && at.y <= exit.maxY);
}

// ExitTaker asks the server to take the character through the exit that it stands in. Where it comes
// out is for the server to say (R8): the client only asks, as long as the character stays inside.
export class ExitTaker {
  private lastAskedAt = Number.NEGATIVE_INFINITY;

  constructor(private readonly sender: CommandSender) {}

  // update asks for the exit that the character, at the point, is inside, at most once in RETRY_MS.
  update(self: Point | undefined, exits: readonly Exit[], now: number): void {
    if (self === undefined || now - this.lastAskedAt < RETRY_MS) return;
    const exit = exitAt(self, exits);
    if (exit === undefined) return;
    this.lastAskedAt = now;
    this.sender.send(takeExit(exit.entityId));
  }
}
