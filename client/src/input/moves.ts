import { Dir } from '../proto/game/v1/game_pb.js';

// directionOf is the direction of the eight that the held keys ask for (the arrows and WASD), or
// none when they cancel out or there are none.
export function directionOf(keys: ReadonlySet<string>): Dir | undefined {
  const up = keys.has('ArrowUp') || keys.has('w');
  const down = keys.has('ArrowDown') || keys.has('s');
  const left = keys.has('ArrowLeft') || keys.has('a');
  const right = keys.has('ArrowRight') || keys.has('d');
  const dy = (down ? 1 : 0) - (up ? 1 : 0);
  const dx = (right ? 1 : 0) - (left ? 1 : 0);
  const table: Record<string, Dir> = {
    '0,-1': Dir.NORTH, '1,-1': Dir.NORTH_EAST, '1,0': Dir.EAST, '1,1': Dir.SOUTH_EAST,
    '0,1': Dir.SOUTH, '-1,1': Dir.SOUTH_WEST, '-1,0': Dir.WEST, '-1,-1': Dir.NORTH_WEST,
  };
  return table[`${dx},${dy}`];
}

// MOVE_TICKS is how long each Move that is sent holds its direction. A move that is held is one
// after another, each sent when the one before it is over, so that the server has at most one
// waiting and a player that lets go stops within a few ticks.
export const MOVE_TICKS = 2;

export interface MoveSender {
  (dir: Dir, ticks: number): void;
}

// MoveController turns a direction that is held into Move commands at the pace of the server.
export class MoveController {
  private held: Dir | undefined;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor(
    private readonly send: MoveSender,
    private readonly tickMs: number,
  ) {}

  // hold says which direction is held now, none for no key. A new direction is sent at once.
  hold(dir: Dir | undefined): void {
    if (dir === this.held) return;
    this.held = dir;
    this.clear();
    if (dir !== undefined) this.step();
  }

  stop(): void {
    this.held = undefined;
    this.clear();
  }

  private step(): void {
    if (this.held === undefined) return;
    this.send(this.held, MOVE_TICKS);
    this.timer = setTimeout(() => this.step(), MOVE_TICKS * this.tickMs);
  }

  private clear(): void {
    if (this.timer !== undefined) clearTimeout(this.timer);
    this.timer = undefined;
  }
}
