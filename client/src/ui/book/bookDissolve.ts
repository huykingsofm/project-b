import { CANVAS_HEIGHT, CANVAS_WIDTH } from './bookPages.js';

// The closed book wears away from several places at once: each place is a stain that spreads in no
// even circle, its rim glows a clear red while it spreads, and what it has passed is gone. The stains
// are fixed (the same code gives the same book each time); only their shape is uneven.

// COLUMNS and ROWS are the size of the grid that the stains are worked on: smooth enough when the
// browser stretches it over the book.
// FINE is how many times finer the grid of the red line is than the grid of the holes.
const FINE = 2;
const COLUMNS = 420;
const ROWS = 236;
// MARGIN is how far past the book, on each side, the stains reach, as a share of its size: the
// tabs and the corners that stand out of it.
export const DISSOLVE_MARGIN = 0.12;
// RIM is how far past the end the edges reach, and EDGE how soft the edge of a hole is, both as a
// share of the time that the whole book takes to wear away.
const RIM = 0.02;
const EDGE = 0.006;
// LINE_PIXELS is how wide the red line along the edge of a hole is, and LINE_ALPHA how clear it is.
const LINE_PIXELS = 7;
const LINE_ALPHA = 165;

// SPREAD_SHARE is the share of the time that the stains spread in, and REACH_END how far they have got
// by then: all of the cover. What is not the cover (the red tassel below it) is never worn away, and
// fades away whole after that.
const SPREAD_SHARE = 0.8;
const REACH_END = 1;

interface Stain {
  // x and y are where it begins, from 0 to 1 over the area (the closed cover is its right half)
  x: number;
  y: number;
  // delay is when it begins and speed how fast it spreads
  delay: number;
  speed: number;
  // angle and stretch say which way it is longer
  angle: number;
  stretch: number;
}

const STAINS: Stain[] = [
  { x: 0.66, y: 0.42, delay: 0, speed: 1, angle: 0.4, stretch: 1.35 },
  { x: 0.86, y: 0.66, delay: 0.08, speed: 0.9, angle: -0.6, stretch: 1.2 },
  { x: 0.74, y: 0.8, delay: 0.12, speed: 0.6, angle: 1.1, stretch: 1.6 },
  { x: 0.9, y: 0.28, delay: 0.05, speed: 0.55, angle: 0.2, stretch: 1.3 },
  { x: 0.58, y: 0.66, delay: 0.02, speed: 0.35, angle: 2, stretch: 1.5 },
  { x: 0.8, y: 0.15, delay: 0.18, speed: 0.28, angle: 0.9, stretch: 1.2 },
  { x: 0.7, y: 0.62, delay: 0, speed: 0.2, angle: 0.3, stretch: 1.1 },
  { x: 0.93, y: 0.5, delay: 0.1, speed: 0.22, angle: 1.6, stretch: 1.4 },
  { x: 0.62, y: 0.22, delay: 0.22, speed: 0.3, angle: 2.6, stretch: 1.3 },
  // along the edges of the cover, so that its frame wears away with the rest and is not left last
  { x: 0.56, y: 0.1, delay: 0.1, speed: 0.4, angle: 0.5, stretch: 1.2 },
  { x: 0.96, y: 0.12, delay: 0.15, speed: 0.4, angle: 1.2, stretch: 1.2 },
  { x: 0.56, y: 0.9, delay: 0.12, speed: 0.4, angle: 2.2, stretch: 1.2 },
  { x: 0.97, y: 0.88, delay: 0.1, speed: 0.4, angle: 0.8, stretch: 1.2 },
  { x: 0.55, y: 0.45, delay: 0.2, speed: 0.35, angle: 1.9, stretch: 1.2 },
  { x: 0.97, y: 0.42, delay: 0.18, speed: 0.35, angle: 0.3, stretch: 1.2 },
];

function smooth(t: number): number {
  const x = Math.max(0, Math.min(1, t));
  return x * x * (3 - 2 * x);
}

function hash(x: number, y: number): number {
  let h = Math.imul(x, 374761393) ^ Math.imul(y, 668265263);
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  return ((h ^ (h >>> 16)) >>> 0) / 4294967296;
}

function valueNoise(x: number, y: number): number {
  const ix = Math.floor(x);
  const iy = Math.floor(y);
  const fx = x - ix;
  const fy = y - iy;
  const sx = fx * fx * (3 - 2 * fx);
  const sy = fy * fy * (3 - 2 * fy);
  const top = hash(ix, iy) * (1 - sx) + hash(ix + 1, iy) * sx;
  const bottom = hash(ix, iy + 1) * (1 - sx) + hash(ix + 1, iy + 1) * sx;
  return top * (1 - sy) + bottom * sy;
}

function fractal(x: number, y: number): number {
  return 0.5 * valueNoise(x, y) + 0.3 * valueNoise(2.1 * x + 7.3, 2.1 * y + 1.9) +
    0.2 * valueNoise(4.3 * x + 3.1, 4.3 * y + 9.7);
}

// covered says whether the point (u, v) of the area, each from 0 to 1, is on the closed cover: the
// right half of the book, a little in from its edges.
function onCover(u: number, v: number): boolean {
  const area = 1 + 2 * DISSOLVE_MARGIN;
  const x = u * area - DISSOLVE_MARGIN;
  const y = v * area - DISSOLVE_MARGIN;
  return x >= 0.485 && x <= 1.01 && y >= -0.01 && y <= 0.965;
}

// covered says whether the point (u, v) of the area is well within the cover, where the red line is
// drawn: a little in from its edges.
function covered(u: number, v: number): boolean {
  const area = 1 + 2 * DISSOLVE_MARGIN;
  const x = u * area - DISSOLVE_MARGIN;
  const y = v * area - DISSOLVE_MARGIN;
  return x >= 0.5 && x <= 0.995 && y >= 0.02 && y <= 0.95;
}

// dissolveField is, for each point of the grid, when the book wears away there, from 0 to 1 (the
// right half, where the closed book is, is all within it): the nearest stain to reach it, by a
// distance that the noise makes uneven.
export function dissolveField(): Float32Array {
  const field = new Float32Array(COLUMNS * ROWS);
  const aspect = CANVAS_WIDTH / CANVAS_HEIGHT;
  let latest = 0;
  for (let row = 0; row < ROWS; row++) {
    for (let column = 0; column < COLUMNS; column++) {
      const u = (column + 0.5) / COLUMNS;
      const v = (row + 0.5) / ROWS;
      let soonest = Infinity;
      STAINS.forEach((stain, index) => {
        const dx = (u - stain.x) * aspect;
        const dy = v - stain.y;
        const along = dx * Math.cos(stain.angle) + dy * Math.sin(stain.angle);
        const across = -dx * Math.sin(stain.angle) + dy * Math.cos(stain.angle);
        // a stain is only a little longer one way than the other
        const stretch = 1 + (stain.stretch - 1) * 0.12;
        const distance = Math.hypot(along / stretch, across * stretch);
        const wobble = 0.9 + 0.25 * fractal(u * aspect * 5 + index * 3.7, v * 5 + index * 6.1);
        soonest = Math.min(soonest, stain.delay + (distance * wobble) / stain.speed);
      });
      field[row * COLUMNS + column] = soonest;
      if (onCover(u, v)) latest = Math.max(latest, soonest);
    }
  }
  // every point of the cover is gone by the end
  for (let index = 0; index < field.length; index++) field[index] = Math.min(1, (field[index] ?? 0) / latest);
  return field;
}

// coverCells marks the points of the grid that the closed book covers: its right half, a little in
// from its edges (the area is the book and DISSOLVE_MARGIN around it).
function coverCells(columns: number, rows: number): Uint8Array {
  const cells = new Uint8Array(columns * rows);
  for (let row = 0; row < rows; row++) {
    for (let column = 0; column < columns; column++) {
      if (covered((column + 0.5) / columns, (row + 0.5) / rows)) cells[row * columns + column] = 1;
    }
  }
  return cells;
}

// outOfReach is the field with every point that is not on the cover put out of reach of the stains
// (above 1, where they never get): the red tassel below the cover is not worn away with it.
function outOfReach(field: Float32Array, columns: number, rows: number): Float32Array {
  const out = new Float32Array(field.length);
  for (let row = 0; row < rows; row++) {
    for (let column = 0; column < columns; column++) {
      const at = row * columns + column;
      out[at] = onCover((column + 0.5) / columns, (row + 0.5) / rows) ? (field[at] ?? 0) : 2;
    }
  }
  return out;
}

// finer is the field on a grid FINE times finer each way, each point worked out from the four around
// it: the line along the edge of a hole is drawn on it, so that it is smooth.
function finer(field: Float32Array): Float32Array {
  const columns = COLUMNS * FINE;
  const rows = ROWS * FINE;
  const fine = new Float32Array(columns * rows);
  for (let row = 0; row < rows; row++) {
    const y = Math.max(0, Math.min(ROWS - 1, (row + 0.5) / FINE - 0.5));
    const top = Math.floor(y);
    const bottom = Math.min(ROWS - 1, top + 1);
    const wy = y - top;
    for (let column = 0; column < columns; column++) {
      const x = Math.max(0, Math.min(COLUMNS - 1, (column + 0.5) / FINE - 0.5));
      const left = Math.floor(x);
      const right = Math.min(COLUMNS - 1, left + 1);
      const wx = x - left;
      const above = (field[top * COLUMNS + left] ?? 0) * (1 - wx) + (field[top * COLUMNS + right] ?? 0) * wx;
      const below = (field[bottom * COLUMNS + left] ?? 0) * (1 - wx) + (field[bottom * COLUMNS + right] ?? 0) * wx;
      fine[row * columns + column] = above * (1 - wy) + below * wy;
    }
  }
  return fine;
}

// fieldClimb is, for each point of the grid, how much the field changes per cell there.
function fieldClimb(field: Float32Array, columns: number, rows: number): Float32Array {
  const climb = new Float32Array(field.length);
  for (let row = 0; row < rows; row++) {
    for (let column = 0; column < columns; column++) {
      const at = row * columns + column;
      const left = field[at - (column > 0 ? 1 : 0)] ?? 0;
      const right = field[at + (column < columns - 1 ? 1 : 0)] ?? 0;
      const up = field[at - (row > 0 ? columns : 0)] ?? 0;
      const down = field[at + (row < rows - 1 ? columns : 0)] ?? 0;
      climb[at] = Math.max(Math.hypot(right - left, down - up) / 2, 1e-5);
    }
  }
  return climb;
}

// Dissolve wears a book away: its mask takes the transparent holes out of the element, and a canvas
// over it draws the red glow at the rim of each.
export class Dissolve {
  private readonly natural = dissolveField();
  // field is the natural field with what is out of the cover put out of reach of the stains
  private readonly field = outOfReach(this.natural, COLUMNS, ROWS);
  // onBook says which points of the grid are on the closed cover: nothing glows anywhere else
  private readonly onBook = coverCells(COLUMNS * FINE, ROWS * FINE);
  // climb is how fast the field climbs at each point, per cell: what turns a distance in the field
  // into one in pixels
  private readonly fineNatural = finer(this.natural);
  private readonly fineField = outOfReach(this.fineNatural, COLUMNS * FINE, ROWS * FINE);
  private readonly climb = fieldClimb(this.fineNatural, COLUMNS * FINE, ROWS * FINE);
  private readonly maskCanvas = document.createElement('canvas');
  private readonly maskContext: CanvasRenderingContext2D;
  private readonly glowContext: CanvasRenderingContext2D;
  private readonly mask: ImageData;
  private readonly glow: ImageData;

  constructor(private readonly element: HTMLElement, private readonly glowCanvas: HTMLCanvasElement) {
    this.maskCanvas.width = COLUMNS;
    this.maskCanvas.height = ROWS;
    glowCanvas.width = COLUMNS * FINE;
    glowCanvas.height = ROWS * FINE;
    const mask = this.maskCanvas.getContext('2d');
    const glow = glowCanvas.getContext('2d');
    if (mask === null || glow === null) throw new Error('the browser gives no canvas to wear the book away on');
    this.maskContext = mask;
    this.glowContext = glow;
    this.mask = mask.createImageData(COLUMNS, ROWS);
    this.glow = glow.createImageData(COLUMNS * FINE, ROWS * FINE);
    glowCanvas.hidden = true;
  }

  // show draws the book worn away to the progress, from 0 (whole) to 1 (gone).
  show(progress: number): void {
    const pixelsPerCell = (this.element.offsetWidth * (1 + 2 * DISSOLVE_MARGIN)) / (COLUMNS * FINE);
    const spread = Math.min(progress / SPREAD_SHARE, 1);
    const opacity = progress < SPREAD_SHARE ? 1 : 1 - (progress - SPREAD_SHARE) / (1 - SPREAD_SHARE);
    const reach = spread * REACH_END * (1 + RIM + EDGE);
    for (let index = 0; index < this.field.length; index++) {
      const alpha = Math.max(0, Math.min(1, ((this.field[index] ?? 0) - reach) / EDGE));
      this.mask.data[index * 4 + 3] = Math.round(alpha * 255);
    }
    // one thin line runs along the edge of each hole, the same number of pixels wide everywhere (the
    // distance to the edge is how far ahead it is over how fast the field climbs there): deep red on
    // the side of the book that is left, lighter red on the side of the hole, and smooth at its edges
    for (let index = 0; index < this.fineField.length; index++) {
      const at = index * 4;
      // (a point of the field above 1 is out of the cover or at its edge, where the field jumps)
      if (this.onBook[index] !== 1 || (this.fineField[index] ?? 0) > 1) {
        this.glow.data[at + 3] = 0;
        continue;
      }
      const signed = (((this.fineField[index] ?? 0) - reach - EDGE / 2) / (this.climb[index] ?? 1)) * pixelsPerCell;
      const line = Math.max(0, Math.min(1, (LINE_PIXELS / 2 + 0.75 - Math.abs(signed)) / 1.5));
      if (line === 0) {
        this.glow.data[at + 3] = 0;
        continue;
      }
      const lighter = Math.max(0, Math.min(1, 0.5 - signed / LINE_PIXELS));
      this.glow.data[at] = Math.round(175 + 80 * lighter);
      this.glow.data[at + 1] = Math.round(25 + 105 * lighter);
      this.glow.data[at + 2] = Math.round(30 + 85 * lighter);
      this.glow.data[at + 3] = Math.round(LINE_ALPHA * line);
    }
    this.maskContext.putImageData(this.mask, 0, 0);
    this.glowContext.putImageData(this.glow, 0, 0);
    const url = `url(${this.maskCanvas.toDataURL()})`;
    const { style } = this.element;
    style.setProperty('mask-image', url);
    style.setProperty('-webkit-mask-image', url);
    style.setProperty('mask-repeat', 'no-repeat');
    style.setProperty('-webkit-mask-repeat', 'no-repeat');
    const size = `${100 * (1 + 2 * DISSOLVE_MARGIN)}% ${100 * (1 + 2 * DISSOLVE_MARGIN)}%`;
    style.setProperty('mask-size', size);
    style.setProperty('-webkit-mask-size', size);
    style.setProperty('mask-clip', 'no-clip');
    style.setProperty('mask-position', 'center');
    style.setProperty('-webkit-mask-position', 'center');
    style.setProperty('opacity', String(opacity));
    // the red line is gone as soon as the stains have worn all of the cover away
    this.glowCanvas.style.opacity = String(progress < SPREAD_SHARE ? 1 : 0);
    this.glowCanvas.hidden = false;
  }

  // clear takes the mask and the glow away: the book is whole again.
  clear(): void {
    const { style } = this.element;
    for (const name of ['mask-image', 'mask-repeat', 'mask-size', 'mask-position', 'mask-clip']) {
      style.removeProperty(name);
      style.removeProperty(`-webkit-${name}`);
    }
    style.removeProperty('opacity');
    this.glowCanvas.style.removeProperty('opacity');
    this.glowCanvas.hidden = true;
  }
}
