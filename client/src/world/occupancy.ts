import type { Entity } from './model.js';

// What the static entities of the zonelayer of the player block, besides the walls: one count for
// each cell of the map. It is made again from the entities each time one of them comes, goes,
// moves or changes what it blocks, and `version` says which of them it was made from, so whoever
// made something from it knows when to make it again.

let versions = 0;

export class Occupancy {
  readonly version = ++versions;
  private readonly counts: Uint8Array;

  // of makes the occupancy of a map of cols by rows cells, of a size of cell units, from the entities
  // that stand on it: the static ones block the cells of their collision, counted from the cell
  // that their origin is in.
  static of(cols: number, rows: number, cell: number, entities: Iterable<Entity>): Occupancy {
    const occupancy = new Occupancy(cols, rows);
    for (const entity of entities) {
      const detail = entity.static;
      if (detail === undefined) continue;
      const firstX = Math.floor(entity.x / cell);
      const firstY = Math.floor(entity.y / cell);
      for (let i = 0; i + 1 < detail.collision.length; i += 2) {
        occupancy.add(firstX + (detail.collision[i] ?? 0), firstY + (detail.collision[i + 1] ?? 0));
      }
    }
    return occupancy;
  }

  private constructor(
    private readonly cols: number,
    private readonly rows: number,
  ) {
    this.counts = new Uint8Array(cols * rows);
  }

  // blocked says whether a static entity blocks the cell; a cell that is not on the map is not.
  blocked(x: number, y: number): boolean {
    if (x < 0 || y < 0 || x >= this.cols || y >= this.rows) return false;
    return (this.counts[y * this.cols + x] ?? 0) > 0;
  }

  private add(x: number, y: number): void {
    if (x < 0 || y < 0 || x >= this.cols || y >= this.rows) return;
    const at = y * this.cols + x;
    this.counts[at] = Math.min(255, (this.counts[at] ?? 0) + 1);
  }
}
