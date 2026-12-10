import { H, SPINE, TOP, W, CANVAS_HEIGHT, CANVAS_WIDTH } from './bookPages.js';

// The turn of a page: the page that turns is cut into strips that are laid over the book bent, the
// strips farthest from the spine behind the others, with a shade where it curls.

// PageTurn is a turn that is on: the spread it goes to, the way (+1 to the next spread, -1 to the
// one before) and how far it is, from 0 to 1.
export interface PageTurn {
  to: number;
  side: 1 | -1;
  progress: number;
}

const SECTIONS = 164;

function project(x: number, z: number, side: number, progress: number): [number, number, number] {
  return [
    SPINE + side * x * (1 + z * 0.00023),
    TOP - z * 0.045 - progress * (1 - progress) * 8,
    H * (1 + z * 0.00022),
  ];
}

// drawPage lays the page of the side of the spread flat on the book.
export function drawPage(ctx: CanvasRenderingContext2D, textures: HTMLCanvasElement[], side: 0 | 1): void {
  const texture = textures[side];
  if (texture !== undefined) ctx.drawImage(texture, SPINE + (side === 0 ? -W : 0), TOP, W, H);
}

function lineOf(ctx: CanvasRenderingContext2D, x1: number, y1: number, x2: number, y2: number, color: string, width: number): void {
  ctx.strokeStyle = color;
  ctx.lineWidth = width;
  ctx.beginPath();
  ctx.moveTo(x1, y1);
  ctx.lineTo(x2, y2);
  ctx.stroke();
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
// from the textures of the spread that it leaves (`from`) and of the one that it goes to.
export function drawTurning(
  ctx: CanvasRenderingContext2D, turn: PageTurn, from: HTMLCanvasElement[], to: HTMLCanvasElement[],
): void {
  const { side, progress: p } = turn;
  const source = side > 0 ? 1 : 0;
  drawPage(ctx, side > 0 ? from : to, 0);
  drawPage(ctx, side > 0 ? to : from, 1);
  const front = from[source];
  const back = to[1 - source];
  if (front === undefined || back === undefined) return;
  const strips: { i: number; a: number[]; b: number[]; z: number }[] = [];
  let x = 0;
  let z = 0;
  let previous = project(0, 0, side, p);
  const curl = Math.sin(Math.PI * p) * 0.92;
  for (let i = 0; i < SECTIONS; i++) {
    const t = (i + 0.5) / SECTIONS;
    const tilt = Math.PI * p + curl * (Math.pow(t, 1.75) - 0.26);
    x += (Math.cos(tilt) * W) / SECTIONS;
    z += (Math.max(0, Math.sin(tilt)) * W) / SECTIONS;
    const point = project(x, z, side, p);
    strips.push({ i, a: previous, b: point, z });
    previous = point;
  }
  paperShadow(ctx, p, side, z, previous[0]);
  strips.sort((a, b) => a.z - b.z);
  const stride = (W * 2) / SECTIONS;
  ctx.beginPath();
  for (const { i, a, b } of strips) {
    const face = side * ((b[0] as number) - (a[0] as number)) >= 0;
    const mirrored = face ? side < 0 : side > 0;
    const offset = mirrored ? (SECTIONS - 1 - i) * stride : i * stride;
    const width = Math.abs((b[0] as number) - (a[0] as number));
    const left = Math.min(a[0] as number, b[0] as number);
    const top = ((a[1] as number) + (b[1] as number)) * 0.5;
    const height = ((a[2] as number) + (b[2] as number)) * 0.5;
    ctx.drawImage(face ? front : back, offset, 0, stride, H * 2, left - 0.26, top, width + 0.59, height);
    ctx.rect(left - 0.26, top, width + 0.59, height);
  }
  const [edge, y, height] = previous as [number, number, number];
  const shine = Math.sin(Math.PI * p);
  const farthest = strips.reduce((far, { a, b }) => {
    const ax = a[0] as number;
    const bx = b[0] as number;
    if (Math.abs(ax - SPINE) > Math.abs(far - SPINE)) return ax;
    return Math.abs(bx - SPINE) > Math.abs(far - SPINE) ? bx : far;
  }, edge);
  const gradient = ctx.createLinearGradient(SPINE, 0, farthest, 0);
  gradient.addColorStop(0, `rgba(62,46,25,${0.1 * shine})`);
  gradient.addColorStop(0.48, `rgba(62,46,25,${0.035 * shine})`);
  gradient.addColorStop(0.83, `rgba(62,46,25,${0.12 * shine})`);
  gradient.addColorStop(1, `rgba(255,248,226,${0.12 * shine})`);
  ctx.save();
  ctx.clip();
  ctx.fillStyle = gradient;
  ctx.fillRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);
  ctx.restore();
  lineOf(ctx, edge, y + 4, edge, y + height - 4, `rgba(255,245,210,${0.75 * shine})`, 1.1);
  lineOf(ctx, edge + side, y + 7, edge + side, y + height - 6, `rgba(62,39,24,${0.45 * shine})`, 0.68);
}
