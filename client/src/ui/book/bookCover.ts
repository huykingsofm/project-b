import { CANVAS_HEIGHT, CANVAS_WIDTH, SPINE } from './bookPages.js';

// The cover of the book: the front cover lies on the closed book, and swings about the spine to the
// left, when the book is opened, to lie under the pages; it swings back when the book is closed.

// SIDE is how wide a cover is, and SCALE how many pixels a unit of the canvas has.
const SIDE = 535;
const SCALE = 2;

// COVER_CENTER is how far the middle of the closed book is from its spine, in units of the canvas.
export const COVER_CENTER = SIDE / 2;

// CoverTexts are the words that stand on the front cover, and the families of the fonts they are
// written in.
export interface CoverTexts {
  kicker: string;
  title: string;
  titleFont: string;
}

// BookCover is the cover swinging on a canvas that is laid over the book.
export interface BookCover {
  // prepare takes the pages as they are now for the faces that the cover turns to and covers
  prepare(pages: HTMLCanvasElement): void;
  // paint draws the cover at the progress of its swing: 0 closed, 1 open
  paint(progress: number): void;
}

function buffer(width: number, height: number): HTMLCanvasElement {
  const canvas = document.createElement('canvas');
  canvas.width = width * SCALE;
  canvas.height = height * SCALE;
  return canvas;
}

function centered(
  c: CanvasRenderingContext2D, value: string, y: number, font: string, color: string,
): void {
  c.font = font;
  c.fillStyle = color;
  c.textAlign = 'center';
  c.fillText(value, SIDE / 2, y);
}

// frontCover is the outside of the cover: green silk with the brass edges of the open book, and the
// name of the book in a plate.
function frontCover(art: CanvasImageSource, texts: CoverTexts): HTMLCanvasElement {
  const panel = buffer(SIDE, CANVAS_HEIGHT);
  const c = panel.getContext('2d');
  if (c === null) return panel;
  c.scale(SCALE, SCALE);
  c.save();
  c.beginPath();
  c.roundRect(0, 13, SIDE - 5, 565, [4, 12, 12, 4]);
  c.clip();
  const base = c.createLinearGradient(0, 0, SIDE, CANVAS_HEIGHT);
  base.addColorStop(0, '#182e29');
  base.addColorStop(0.39, '#3b5745');
  base.addColorStop(0.82, '#284137');
  base.addColorStop(1, '#142d27');
  c.fillStyle = base;
  c.fillRect(0, 0, SIDE, CANVAS_HEIGHT);

  // the painted silk and brass edges of the open book are used on its outside too
  const crop = (x: number, y: number, w: number, h: number, ox: number, oy: number, ow: number, oh: number) =>
    c.drawImage(art, x * SCALE, y * SCALE, w * SCALE, h * SCALE, ox, oy, ow, oh);
  c.save();
  c.globalAlpha = 0.13;
  crop(1021, 174, 31, 215, 12, 43, 502, 505);
  c.restore();
  crop(540, 10, 526, 24, 5, 12, 525, 29);
  crop(540, 556, 526, 26, 5, 549, 525, 29);
  crop(1004, 11, 63, 571, 464, 11, 66, 568);
  c.save();
  c.translate(62, 0);
  c.scale(-1, 1);
  crop(1004, 11, 63, 571, 0, 11, 66, 568);
  c.restore();

  c.strokeStyle = '#bc995b';
  c.lineWidth = 1.6;
  c.strokeRect(65, 48, 401, 494);
  c.lineWidth = 0.65;
  c.strokeRect(74, 57, 383, 476);
  c.strokeStyle = '#bb9d694f';
  for (const radius of [116, 130]) {
    c.beginPath();
    c.arc(SIDE / 2, 291, radius, 0, Math.PI * 2);
    c.stroke();
  }

  c.beginPath();
  c.roundRect(88, 206, SIDE - 176, 168, 11);
  c.fillStyle = '#203b33f0';
  c.fill();
  c.strokeStyle = '#c7a26a';
  c.lineWidth = 1.5;
  c.stroke();
  c.beginPath();
  c.roundRect(95, 212, SIDE - 190, 155, 8);
  c.lineWidth = 0.65;
  c.stroke();
  centered(c, texts.kicker, 245, `700 16px ${texts.titleFont}`, '#d9bd83');
  centered(c, texts.title, 304, `700 42px ${texts.titleFont}`, '#fae5b5');
  centered(c, '✦', 346, `22px ${texts.titleFont}`, '#c5a568');
  c.restore();

  c.fillStyle = '#ad8657';
  c.fillRect(0, 34, 2, 526);
  return panel;
}

// makeBookCover makes the cover that swings on the canvas, over the art of the open book.
export function makeBookCover(
  canvas: HTMLCanvasElement, art: CanvasImageSource, texts: CoverTexts,
): BookCover {
  const c = canvas.getContext('2d');
  if (c === null) throw new Error('the browser gives no canvas to draw the cover of the book on');
  const front = frontCover(art, texts);
  const inside = buffer(SIDE, CANVAS_HEIGHT);
  const insideContext = inside.getContext('2d');
  const back = buffer(SIDE, CANVAS_HEIGHT);
  const backContext = back.getContext('2d');
  if (insideContext === null || backContext === null) {
    throw new Error('the browser gives no canvas to draw the cover of the book on');
  }

  const prepare = (pages: HTMLCanvasElement): void => {
    insideContext.clearRect(0, 0, inside.width, inside.height);
    backContext.clearRect(0, 0, back.width, back.height);
    for (const [layer, from] of [[insideContext, SPINE - SIDE], [backContext, SPINE]] as const) {
      layer.drawImage(art, from * SCALE, 0, SIDE * SCALE, CANVAS_HEIGHT * SCALE, 0, 0, SIDE * SCALE, CANVAS_HEIGHT * SCALE);
      layer.drawImage(pages, from * SCALE, 0, SIDE * SCALE, CANVAS_HEIGHT * SCALE, 0, 0, SIDE * SCALE, CANVAS_HEIGHT * SCALE);
    }
    // the knot is one object at the hinge: it is taken out of both flattened halves, so that the
    // swing of the cover cannot cut the tassel in two
    insideContext.clearRect((SIDE - 35) * SCALE, 580 * SCALE, 35 * SCALE, 28 * SCALE);
    backContext.clearRect(0, 580 * SCALE, 35 * SCALE, 28 * SCALE);
  };

  const paint = (progress: number): void => {
    c.setTransform(SCALE, 0, 0, SCALE, 0, 0);
    c.clearRect(0, 0, CANVAS_WIDTH, CANVAS_HEIGHT);
    const angle = progress * Math.PI;
    // the spine stays where it is: the shut book lies on the right of it, and the cover swings to the left
    const hinge = SPINE;
    c.drawImage(back, hinge, 0, SIDE, CANVAS_HEIGHT);
    const fringe = 38;
    c.drawImage(
      art, (SPINE - fringe) * SCALE, 580 * SCALE, fringe * 2 * SCALE, 28 * SCALE,
      hinge - fringe, 580, fringe * 2, 28,
    );
    const rise = Math.sin(angle);
    const shade = c.createLinearGradient(hinge, 0, hinge + SIDE * 0.65, 0);
    shade.addColorStop(0, `rgba(38,24,12,${rise * 0.5})`);
    shade.addColorStop(1, '#2f211000');
    c.fillStyle = shade;
    c.fillRect(hinge, 37, SIDE * 0.65, 516);
    if (progress === 0) {
      c.drawImage(front, hinge, 0, SIDE, CANVAS_HEIGHT);
      return;
    }
    const cosine = Math.cos(angle);
    const face = cosine >= 0 ? front : inside;
    const strips = 100;
    const stride = SIDE / strips;
    const point = (i: number): [number, number, number] => {
      const offset = i * stride;
      const z = rise * offset;
      return [hinge + cosine * offset * (1 + z * 0.00017), -z * 0.046, CANVAS_HEIGHT * (1 + z * 0.00017)];
    };
    let a = point(0);
    for (let i = 0; i < strips; i++) {
      const b = point(i + 1);
      const source = cosine >= 0 ? i : strips - 1 - i;
      c.drawImage(
        face, source * stride * SCALE, 0, stride * SCALE, CANVAS_HEIGHT * SCALE,
        Math.min(a[0], b[0]) - 0.16, (a[1] + b[1]) / 2, Math.abs(b[0] - a[0]) + 0.36, (a[2] + b[2]) / 2,
      );
      a = b;
    }
    c.strokeStyle = `rgba(201,158,94,${rise * 0.81})`;
    c.lineWidth = 1.6;
    c.beginPath();
    c.moveTo(a[0], a[1] + 17);
    c.lineTo(a[0], a[1] + a[2] - 30);
    c.stroke();
  };

  return { prepare, paint };
}
