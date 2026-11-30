import type { ZoneModel } from './model.js';
import type { Point } from './geometry.js';

// The grid of a zone, made once from its walls: the places that are a cell apart (the multiples of
// 16 units), and for each the largest body that fits there. A body fits at a position by the
// multiple of a cell that it is nearest, so the grid says where a body of any radius can stand, and
// which places it can go between: the places are labelled by the piece of the map they are in, for
// each radius asked, once. A way is searched for only between places of one piece.

// MAX_RADIUS is the largest radius that the grid tells; a place where more fits is told as this.
const MAX_RADIUS = 1023;

const grids = new WeakMap<ZoneModel, ZoneGrid>();

export class ZoneGrid {
  // columns and rows are how many places there are along x and y, the last at the edge of the map
  // cell is how many units a cell is wide and high; place (i, j) is at (i * cell, j * cell)
  readonly cell: number;
  readonly columns: number;
  readonly rows: number;
  // clearance is, for each place, the largest radius of a body that fits there, or -1 when not even
  // a point does; place (i, j) is at the position (i * cell, j * cell)
  private readonly clearance: Int16Array;
  private readonly labels = new Map<number, Int32Array>();

  // version is the version of what the static entities block that the grid was made from
  readonly version: number;

  // of is the grid of the zone, made the first time it is asked for and again when what the static
  // entities of the zone block changes. A zone that changes its walls is a new ZoneModel, and has
  // a grid of its own.
  static of(zone: ZoneModel): ZoneGrid {
    let grid = grids.get(zone);
    if (grid === undefined || grid.version !== (zone.occupancy?.version ?? 0)) {
      grid = new ZoneGrid(zone);
      grids.set(zone, grid);
    }
    return grid;
  }

  private constructor(private readonly zone: ZoneModel) {
    this.version = zone.occupancy?.version ?? 0;
    this.cell = zone.cellUnit;
    this.columns = zone.widthCells + 1;
    this.rows = zone.heightCells + 1;
    this.clearance = new Int16Array(this.columns * this.rows);
    const walls = this.countWalls();
    const at = (i: number, j: number): number => j * this.columns + i;
    for (let j = 0; j < this.rows; j++) {
      for (let i = 0; i < this.columns; i++) {
        this.clearance[at(i, j)] = largestRadius(walls, zone, this.cell, i, j);
      }
    }
  }

  // fits says whether a body of the radius fits at the place (i, j).
  fits(i: number, j: number, radius: number): boolean {
    if (i < 0 || j < 0 || i >= this.columns || j >= this.rows) return false;
    return (this.clearance[j * this.columns + i] ?? -1) >= radius;
  }

  // prepare makes the pieces of the map for a body of the radius, so that the first way that is
  // planned for it does not wait for them. It does nothing when they are made.
  prepare(radius: number): void {
    this.piecesFor(radius);
  }

  // piece is the number of the piece of the map that the place (i, j) is in for a body of the
  // radius, or -1 when the body does not fit there.
  piece(i: number, j: number, radius: number): number {
    if (!this.fits(i, j, radius)) return -1;
    return this.piecesFor(radius)[j * this.columns + i] ?? -1;
  }

  // nearest is every place, among those of the pieces, that is as near to a position as any is.
  nearest(pieces: ReadonlySet<number>, radius: number, to: Point): number[] {
    const labels = this.piecesFor(radius);
    let best: number[] = [];
    let bestDistance = Infinity;
    for (let at = 0; at < labels.length; at++) {
      if (!pieces.has(labels[at] ?? -1)) continue;
      const distance = Math.hypot((at % this.columns) * this.cell - to.x, Math.floor(at / this.columns) * this.cell - to.y);
      if (distance < bestDistance) {
        best = [at];
        bestDistance = distance;
      } else if (distance === bestDistance) {
        best.push(at);
      }
    }
    return best;
  }

  private piecesFor(radius: number): Int32Array {
    let labels = this.labels.get(radius);
    if (labels === undefined) {
      labels = this.label(radius);
      this.labels.set(radius, labels);
    }
    return labels;
  }

  private label(radius: number): Int32Array {
    const labels = new Int32Array(this.columns * this.rows).fill(-1);
    let next = 0;
    const stack: number[] = [];
    for (let start = 0; start < labels.length; start++) {
      if (labels[start] !== -1 || !this.fits(start % this.columns, Math.floor(start / this.columns), radius)) continue;
      labels[start] = next;
      stack.push(start);
      while (stack.length > 0) {
        const at = stack.pop() as number;
        const i = at % this.columns;
        const j = Math.floor(at / this.columns);
        for (const [a, b] of [[i + 1, j], [i - 1, j], [i, j + 1], [i, j - 1]] as const) {
          if (!this.fits(a, b, radius)) continue;
          const neighbour = b * this.columns + a;
          if (labels[neighbour] !== -1) continue;
          labels[neighbour] = next;
          stack.push(neighbour);
        }
      }
      next++;
    }
    return labels;
  }

  // countWalls is the table of how many walls there are in the cells from the first to each: what
  // a rectangle of cells holds is four lookups.
  private countWalls(): Int32Array {
    const columns = this.zone.widthCells + 1;
    const table = new Int32Array(columns * (this.zone.heightCells + 1));
    for (let y = 0; y < this.zone.heightCells; y++) {
      for (let x = 0; x < this.zone.widthCells; x++) {
        const wall = this.zone.isWall(x, y) ? 1 : 0;
        table[(y + 1) * columns + x + 1] =
          wall + (table[y * columns + x + 1] ?? 0) + (table[(y + 1) * columns + x] ?? 0) - (table[y * columns + x] ?? 0);
      }
    }
    return table;
  }
}

// largestRadius is the largest radius of a body that fits at the place (i, j), by looking for it
// between 0 and MAX_RADIUS: the walls of the cells that a body touches (and the cells outside the
// map, which are walls) are counted by the table.
function largestRadius(walls: Int32Array, zone: ZoneModel, cell: number, i: number, j: number): number {
  const fits = (radius: number): boolean => {
    const x0 = Math.floor((i * cell - radius) / cell);
    const y0 = Math.floor((j * cell - radius) / cell);
    const x1 = Math.floor((i * cell + radius) / cell);
    const y1 = Math.floor((j * cell + radius) / cell);
    if (x0 < 0 || y0 < 0 || x1 >= zone.widthCells || y1 >= zone.heightCells) return false;
    const columns = zone.widthCells + 1;
    const count =
      (walls[(y1 + 1) * columns + x1 + 1] ?? 0) - (walls[y0 * columns + x1 + 1] ?? 0) -
      (walls[(y1 + 1) * columns + x0] ?? 0) + (walls[y0 * columns + x0] ?? 0);
    return count === 0;
  };
  if (!fits(0)) return -1;
  let low = 0;
  let high = MAX_RADIUS;
  while (low < high) {
    const middle = (low + high + 1) >> 1;
    if (fits(middle)) low = middle;
    else high = middle - 1;
  }
  return low;
}
