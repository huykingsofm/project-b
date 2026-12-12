import { H, SPINE, TOP, W } from './bookPages.js';

// The turn of a page: the page that turns is cut into tiles of a grid that are laid over the book
// bent, the tiles farthest from the spine behind the others, with the carvings over its paper and a
// shade where it curls.

// PageTurn is a turn that is on: the spread it goes to, the way (+1 to the next spread, -1 to the
// one before) and how far it is, from 0 to 1. A turn with `leaves` is a flurry, for a spread that is
// more than one page away: that many pages turn one after another, each starting before the one
// before it is down, and the last lands as the progress comes to 1.
export interface PageTurn {
  to: number;
  side: 1 | -1;
  progress: number;
  leaves?: number;
}

// LEAF_SHARE is how much of a flurry one leaf takes to turn.
const LEAF_SHARE = 0.55;

// FLURRY_CURL is how much more a leaf of a flurry bends than a page that is turned alone.
const FLURRY_CURL = 1.45;

// smooth eases from 0 to 1 with no jerk at either end (the smootherstep curve), so that a leaf lifts
// and lands softly.
function smooth(t: number): number {
  const done = Math.max(0, Math.min(1, t));
  return done * done * done * (done * (done * 6 - 15) + 10);
}

// leafProgresses is how far each leaf of a flurry is when the flurry is at the progress: the leaves
// start evenly, the first at 0 and the last so that it is down at 1, and each turns eased.
export function leafProgresses(leaves: number, progress: number): number[] {
  const apart = leaves > 1 ? (1 - LEAF_SHARE) / (leaves - 1) : 0;
  return Array.from({ length: leaves }, (_, k) => smooth((progress - k * apart) / LEAF_SHARE));
}

// drawPage lays the page of the side of the spread flat on the book.
export function drawPage(ctx: CanvasRenderingContext2D, textures: HTMLCanvasElement[], side: 0 | 1): void {
  const texture = textures[side];
  if (texture !== undefined) ctx.drawImage(texture, SPINE + (side === 0 ? -W : 0), TOP, W, H);
}

function paperShadow(ctx: CanvasRenderingContext2D, progress: number, side: number, z: number, outer: number): void {
  ctx.save();
  ctx.beginPath();
  ctx.rect(SPINE - W, TOP, W * 2, H);
  ctx.clip();
  const from = Math.min(SPINE, outer);
  const to = Math.max(SPINE, outer);
  const spread = 50 + z * 0.13;
  const center = Math.max(SPINE - W, Math.min(SPINE + W, from + (to - from) * 0.8 + side * 20));
  const shadow = ctx.createLinearGradient(center - spread, 0, center + spread, 0);
  shadow.addColorStop(0, '#382a1900');
  shadow.addColorStop(0.54, `rgba(56,38,23,${0.42 * Math.sin(Math.PI * progress)})`);
  shadow.addColorStop(1, '#382a1900');
  ctx.fillStyle = shadow;
  ctx.fillRect(center - spread, TOP, spread * 2, H);
  ctx.restore();
}

// drawTurning draws the turn at its progress: the two pages that lie still and the one that turns,
// or the leaves of a flurry, from the textures of the spread that it leaves (`from`) and of the one
// that it goes to. `patterns` are the sheets, one for each side, that a page shows in the air in
// place of what it holds, and that the pages that go by in a flurry are.
export function drawTurning(
  ctx: CanvasRenderingContext2D, turn: PageTurn, from: HTMLCanvasElement[], to: HTMLCanvasElement[],
  patterns: HTMLCanvasElement[],
): void {
  const { side, progress: p } = turn;
  const source = side > 0 ? 1 : 0;
  const front = from[source];
  const back = to[1 - source];
  if (front === undefined || back === undefined) return;
  const faces = { patterns, source };
  if (turn.leaves === undefined) {
    drawPage(ctx, side > 0 ? from : to, 0);
    drawPage(ctx, side > 0 ? to : from, 1);
    drawLeaf(ctx, side, p, front, back, faces);
    return;
  }
  const leaves = leafProgresses(turn.leaves, p);
  // once the first leaf lifts, the side it leaves shows a patterned sheet too (the next leaf), and
  // the first that is down covers the side it lands on with one; the last, which has the new page
  // on its back, shows the new page of the side it leaves when it lifts
  const sheets = [patterns[0], patterns[1]].filter((sheet) => sheet !== undefined);
  const landed = (leaves[0] ?? 0) >= 1;
  const lifted = (leaves[leaves.length - 1] ?? 0) > 0;
  const landing = landed ? sheets : from;
  const leaving = lifted ? to : (leaves[0] ?? 0) > 0 ? sheets : from;
  drawPage(ctx, side > 0 ? landing : leaving, 0);
  drawPage(ctx, side > 0 ? leaving : landing, 1);
  const own = patterns[source];
  const other = patterns[1 - source];
  if (own === undefined || other === undefined) return;
  leaves.forEach((leaf, k) => {
    if (leaf <= 0 || leaf >= 1) return;
    drawLeaf(ctx, side, leaf, k === 0 ? front : own, k === leaves.length - 1 ? back : other, faces, FLURRY_CURL);
  });
}

const COLUMNS = 104;
const ROWS = 3;

type Node = [number, number, number];

// curlBands is the sheet in the air as a grid of points (x, y, height above the book), ROWS + 1
// rows of COLUMNS + 1: a gentle bend at the binding that rolls into the free edge, with the lower
// corner leading the upper edge, where the reader pulls the sheet.
function curlBands(progress: number, side: number, curl: number): Node[][] {
  const lift = Math.sin(Math.PI * progress) * curl;
  const step = W / COLUMNS;
  return Array.from({ length: ROWS + 1 }, (_, row) => {
    const v = row / ROWS;
    const nodes: Node[] = [[SPINE, TOP + v * H, 0]];
    let x = 0;
    let z = 0;
    for (let column = 0; column < COLUMNS; column++) {
      const u = (column + 0.5) / COLUMNS;
      const bend = (Math.pow(u, 2.1) - 0.42) * (0.93 + 0.72 * v);
      const twist = (v - 0.45) * 0.49 * Math.pow(u, 1.25);
      const angle = Math.PI * progress + lift * (bend + twist);
      x += Math.cos(angle) * step;
      z += Math.sin(angle) * step;
      const edge = (column + 1) / COLUMNS;
      const corner = 39 * Math.pow(v, 2.25) * Math.pow(edge, 3) * lift;
      const scale = 1 + Math.max(0, z) * 0.000095;
      nodes.push([
        SPINE + side * x * scale,
        TOP + v * H + (v - 0.5) * H * (scale - 1) - z * 0.046 - corner,
        z,
      ]);
    }
    return nodes;
  });
}

// Faces says which patterned sheets a page in the air takes the place of its paper with: one for each
// side, and the side that the page turns from.
interface Faces {
  patterns: HTMLCanvasElement[];
  source: number;
}

interface Tile {
  i: number;
  j: number;
  a: Node;
  b: Node;
  c: Node;
  d: Node;
  z: number;
}

// paperTile draws one tile of the sheet: the strip of the face that it covers, mapped by the
// corners that it has now, with the carvings over it and the shade of how it faces.
function paperTile(
  ctx: CanvasRenderingContext2D, tile: Tile, faces: Faces, front: HTMLCanvasElement,
  back: HTMLCanvasElement, side: number, shine: number, patternOpacity: number,
): void {
  const { i, j, a, b, c, d, z } = tile;
  const vx = [(b[0] - a[0] + d[0] - c[0]) * 0.5, (b[1] - a[1] + d[1] - c[1]) * 0.5] as const;
  if (Math.abs(vx[0]) < 0.13) return;
  const face = side * vx[0] > 0;
  const edgeOn = 1 - Math.min(1, Math.abs(vx[0]) / (W / COLUMNS));
  const reversed = vx[0] < 0;
  const upper = [(a[0] + b[0]) * 0.5, (a[1] + b[1]) * 0.5] as const;
  const lower = [(c[0] + d[0]) * 0.5, (c[1] + d[1]) * 0.5] as const;
  const vy = [lower[0] - upper[0], lower[1] - upper[1]] as const;
  const sign = reversed ? -1 : 1;
  const x = upper[0] - vx[0] * sign * 0.5;
  const y = upper[1] - vx[1] * sign * 0.5;
  const stripWidth = (W * 2) / COLUMNS;
  const stripHeight = (H * 2) / ROWS;
  const mirrored = face ? side < 0 : side > 0;
  const offset = (mirrored ? COLUMNS - 1 - i : i) * stripWidth;
  const padX = Math.min(0.38, 0.3 / Math.abs(vx[0]));
  const padY = 0.007;
  // sample the neighbouring paper without stretching the ink of the strip over the overlap, and stop
  // at the edges of the sheet
  const rowOffset = j * stripHeight;
  const left = Math.max(0, offset - padX * stripWidth);
  const top = Math.max(0, rowOffset - padY * stripHeight);
  const width = Math.min(W * 2, offset + (1 + padX) * stripWidth) - left;
  const height = Math.min(H * 2, rowOffset + (1 + padY) * stripHeight) - top;
  const plot = [(left - offset) / stripWidth, (top - rowOffset) / stripHeight, width / stripWidth, height / stripHeight] as const;
  const pattern = faces.patterns[face ? faces.source : 1 - faces.source];
  ctx.save();
  ctx.transform(vx[0] * sign, vx[1] * sign, vy[0], vy[1], x, y);
  if (patternOpacity < 1) ctx.drawImage(face ? front : back, left, top, width, height, ...plot);
  ctx.globalAlpha = patternOpacity;
  if (pattern !== undefined) ctx.drawImage(pattern, left, top, width, height, ...plot);
  ctx.globalAlpha = shine * ((face ? 0.025 : 0.044) + edgeOn * 0.15);
  ctx.fillStyle = '#422f20';
  ctx.fillRect(...plot);
  ctx.globalAlpha = shine * (i / COLUMNS) ** 5 * Math.max(0, z) / 480 * 0.19;
  ctx.fillStyle = '#fff3cd';
  ctx.fillRect(...plot);
  ctx.restore();
}

// drawLeaf draws one page in the air at its progress, with the front and the back of the paper.
function drawLeaf(
  ctx: CanvasRenderingContext2D, side: 1 | -1, p: number, front: HTMLCanvasElement, back: HTMLCanvasElement,
  faces: Faces, curl = 1,
): void {
  const bands = curlBands(p, side, curl);
  const middle = bands[1]?.[COLUMNS];
  if (middle === undefined) return;
  paperShadow(ctx, p, side, Math.max(0, middle[2]), middle[0]);
  const tiles: Tile[] = [];
  for (let j = 0; j < ROWS; j++) {
    for (let i = 0; i < COLUMNS; i++) {
      const upper = bands[j];
      const lower = bands[j + 1];
      const a = upper?.[i];
      const b = upper?.[i + 1];
      const c = lower?.[i];
      const d = lower?.[i + 1];
      if (a === undefined || b === undefined || c === undefined || d === undefined) continue;
      tiles.push({ i, j, a, b, c, d, z: (a[2] + b[2] + c[2] + d[2]) * 0.25 });
    }
  }
  tiles.sort((x, y) => x.z - y.z);
  const shine = Math.sin(Math.PI * p);
  // what the page holds gives way to the patterned sheet while it is in the air, and comes back as
  // it lands
  const change = Math.min(1, Math.min(p, 1 - p) / 0.15);
  const patternOpacity = change * change * (3 - 2 * change);
  for (const tile of tiles) paperTile(ctx, tile, faces, front, back, side, shine, patternOpacity);
  ctx.save();
  ctx.beginPath();
  bands.forEach((band, i) => {
    const edge = band[COLUMNS];
    if (edge === undefined) return;
    if (i > 0) ctx.lineTo(edge[0], edge[1]);
    else ctx.moveTo(edge[0], edge[1]);
  });
  ctx.strokeStyle = `rgba(255,244,212,${shine * 0.78})`;
  ctx.lineWidth = 1.1;
  ctx.stroke();
  ctx.restore();
}
