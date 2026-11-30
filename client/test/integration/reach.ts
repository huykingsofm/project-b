import type { Collision } from '../../src/world/collision.js';
import type { Point } from '../../src/world/geometry.js';

// Reach says which places of the map a body can walk between, by the rules of the server. The map
// is walls in cells of 16 units, so whether a body of a radius fits at a position depends only on
// the multiple of 16 that the position is nearest, and two places are joined when a body can go
// from one multiple of 16 to the next without a wall: the places are labelled by the piece of the
// map they are in, once, and a question is two lookups.
const GRAIN = 16;

export class Reach {
  private readonly label: Int32Array;
  private readonly side: number;

  constructor(collision: Collision, radius: number, size: number) {
    this.side = Math.floor(size / GRAIN) + 1;
    this.label = new Int32Array(this.side * this.side).fill(-1);
    const fits = (i: number, j: number): boolean => collision.freeForBody({ x: i * GRAIN, y: j * GRAIN }, radius);
    let next = 0;
    for (let j = 0; j < this.side; j++) {
      for (let i = 0; i < this.side; i++) {
        if (this.label[j * this.side + i] !== -1 || !fits(i, j)) continue;
        const stack = [[i, j] as const];
        this.label[j * this.side + i] = next;
        while (stack.length > 0) {
          const [x, y] = stack.pop() as readonly [number, number];
          for (const [a, b] of [[x + 1, y], [x - 1, y], [x, y + 1], [x, y - 1]] as const) {
            if (a < 0 || b < 0 || a >= this.side || b >= this.side) continue;
            if (this.label[b * this.side + a] !== -1 || !fits(a, b)) continue;
            this.label[b * this.side + a] = next;
            stack.push([a, b]);
          }
        }
        next++;
      }
    }
  }

  // piece is the number of the piece of the map that a place is in, or -1 when a body does not fit
  // by it.
  piece(p: Point): number {
    const i = Math.round(p.x / GRAIN);
    const j = Math.round(p.y / GRAIN);
    if (i < 0 || j < 0 || i >= this.side || j >= this.side) return -1;
    return this.label[j * this.side + i] ?? -1;
  }

  // connected says whether a body can walk from a place to another.
  connected(a: Point, b: Point): boolean {
    const pa = this.piece(a);
    return pa !== -1 && pa === this.piece(b);
  }
}
