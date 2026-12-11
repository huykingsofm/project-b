import type { BookItem, BookStat, BookView } from './bookView.js';

// The pages of the book, drawn on canvases: the paper, the headings and what each page holds. Each
// page is W by H, and the spread of two is laid over the spine. A place that the player can press is
// noted as a Spot, which the book lays a button over.

export const W = 460;
export const H = 520;
// SPINE is where the two pages meet, and TOP how far the pages stand from the top, in the units of the
// canvas, which has two pixels to a unit.
export const SPINE = 540;
export const TOP = 36;
export const CANVAS_WIDTH = 1080;
export const CANVAS_HEIGHT = 608;

// TITLE_WIDTH is how wide a title may be, before the seal of the heading.
const TITLE_WIDTH = 335;

const INK = '#343e31';
const MUTED = '#73654f';

// The equipment of the first page: the slots of each column, top to bottom, by their index on the
// server, and the names in them.
const LEFT_COLUMN: readonly number[] = [0, 3, 1, 2];
const RIGHT_COLUMN: readonly number[] = [4, 5, 6, 7];

// INVENTORY_COLUMNS and INVENTORY_ROWS are how many slots the inventory page shows across and down;
// an inventory of more rows is scrolled.
export const INVENTORY_COLUMNS = 5;
export const INVENTORY_ROWS = 5;

// The slots of the inventory page: how large each is, how far from the next one across and down, and
// where the first stands; and the buttons that scroll the rows, at the right of the slots.
const INVENTORY_SLOT = 55;
const INVENTORY_ACROSS = 74;
const INVENTORY_DOWN = 64;
const INVENTORY_LEFT = 47;
const INVENTORY_TOP = 142;
const SCROLL_LEFT = 414;
const SCROLL_SIZE = 32;

// Spot is a place of a page that the player presses: an area and index for a slot of items, or an id
// for a button.
export interface Spot {
  side: 0 | 1;
  x: number;
  y: number;
  w: number;
  h: number;
  label: string;
  area?: 'equipment' | 'inventory';
  index?: number;
  id?: string;
  disabled?: boolean;
}

// Pictures are what the pages draw: the picture of an URL once it is loaded.
export type Pictures = (url: string) => HTMLImageElement | undefined;

// Context is what a page is drawn with.
interface Sheet {
  c: CanvasRenderingContext2D;
  view: BookView;
  pictures: Pictures;
  spots: Spot[];
}

interface TextLook {
  size?: number;
  color?: string;
  weight?: number;
  serif?: boolean;
  align?: CanvasTextAlign;
}

function rounded(
  c: CanvasRenderingContext2D, x: number, y: number, w: number, h: number,
  radius: number | number[], fill?: string | CanvasGradient | null, stroke?: string | null,
): void {
  c.beginPath();
  c.roundRect(x, y, w, h, radius);
  if (fill) {
    c.fillStyle = fill;
    c.fill();
  }
  if (stroke) {
    c.strokeStyle = stroke;
    c.lineWidth = 1;
    c.stroke();
  }
}

function write(sheet: Sheet, value: string, x: number, y: number, look: TextLook = {}): void {
  const { c, view } = sheet;
  c.font = `${look.weight ?? 400} ${look.size ?? 15}px ${look.serif === true ? view.texts.titleFont : view.texts.textFont}`;
  c.fillStyle = look.color ?? INK;
  c.textAlign = look.align ?? 'left';
  c.textBaseline = 'alphabetic';
  c.fillText(value, x, y);
}

function line(c: CanvasRenderingContext2D, x1: number, y1: number, x2: number, y2: number, color: string, width = 1): void {
  c.strokeStyle = color;
  c.lineWidth = width;
  c.beginPath();
  c.moveTo(x1, y1);
  c.lineTo(x2, y2);
  c.stroke();
}

// picture draws the picture of the URL, whole, in the middle of the box.
function picture(sheet: Sheet, url: string, x: number, y: number, w: number, h: number): void {
  const image = sheet.pictures(url);
  if (image === undefined) return;
  const ratio = Math.min(w / image.width, h / image.height);
  sheet.c.drawImage(image, x + (w - image.width * ratio) / 2, y + (h - image.height * ratio) / 2,
    image.width * ratio, image.height * ratio);
}

// Each mark is a single invented carving. Forks and angular pictorial strokes share stems so the
// marks read as one script throughout the book.
const WARD_DRAWINGS = [
  'M0 -14V13 M-9 3L0 -4 9 3 M-8 -9L0 -14 8 -9 M-6 12L0 7 6 12',
  'M-7 -13L7 -8 0 -2V13 M-8 6L0 -2 8 6 M-7 10H7',
  'M0 -13L8 -6 0 1 -8 -6Z M0 1V13 M-9 5L0 10 9 5',
  'M-8 -12V-4L0 2 8 -4V-12 M0 -13V13 M-7 10L0 5 7 10',
  'M-7 -10L6 -10 0 -3 7 4 0 11 -7 4 0 -3 M0 -13V-10 M0 11V14',
  'M-8 -12L0 -7 8 -12 M0 -13V13 M-8 -2H8 M-8 10L0 4 8 10',
  'M0 -14L8 -5 0 2 -8 -5Z M-6 12V6L0 2 6 6V12 M-10 12H10',
  'M-8 -7L0 -13 8 -7V1L0 9 -8 1Z M0 -13V14 M-6 3L0 -2 6 3',
];
const WARD_MARKS = WARD_DRAWINGS.length;

// wardPaths are the marks as paths, made when the first is drawn.
let wardPaths: Path2D[] | undefined;

function wardMark(c: CanvasRenderingContext2D, index: number, x: number, y: number, scale: number, width = 1.55): void {
  wardPaths ??= WARD_DRAWINGS.map((drawing) => new Path2D(drawing));
  const mark = wardPaths[index];
  if (mark === undefined) return;
  c.save();
  c.translate(x, y);
  c.scale(scale, scale);
  c.lineWidth = width;
  c.stroke(mark);
  c.restore();
}

function wardRing(c: CanvasRenderingContext2D, radius: number): void {
  c.beginPath();
  for (let i = 0; i < 8; i++) {
    const angle = ((i + 0.5) * Math.PI) / 4;
    const x = radius * Math.cos(angle);
    const y = radius * Math.sin(angle);
    if (i === 0) c.moveTo(x, y);
    else c.lineTo(x, y);
  }
  c.closePath();
  c.stroke();
}

// pageWard draws the carvings of the page: a rail of marks along the outer edge and a ring of marks
// in the middle, faint on the paper.
function pageWard(c: CanvasRenderingContext2D, left: boolean): void {
  c.save();
  c.strokeStyle = '#924d37';
  c.fillStyle = '#924d37';
  c.lineCap = 'round';
  c.lineJoin = 'round';
  const rail = left ? 25 : W - 25;
  c.globalAlpha = 0.3;
  c.lineWidth = 0.8;
  for (const y of [140, 450]) {
    c.beginPath();
    c.moveTo(rail, y - 5);
    c.lineTo(rail + 4, y);
    c.lineTo(rail, y + 5);
    c.lineTo(rail - 4, y);
    c.closePath();
    c.stroke();
  }
  const sequence = left ? [3, 0, 7, 4, 1, 2, 5, 6] : [6, 2, 5, 1, 4, 7, 0, 3];
  sequence.forEach((mark, i) => {
    const y = 161 + i * 38;
    wardMark(c, mark, rail, y, 0.52, 1.9);
    if (i < sequence.length - 1) {
      c.beginPath();
      c.arc(rail, y + 19, 1, 0, Math.PI * 2);
      c.fill();
    }
  });

  c.translate(W / 2, 286);
  c.globalAlpha = 0.13;
  c.lineWidth = 1.1;
  wardRing(c, 118);
  wardRing(c, 108);
  wardRing(c, 64);
  for (let i = 0; i < 8; i++) {
    const angle = (i * Math.PI) / 4;
    c.save();
    c.rotate(angle);
    c.beginPath();
    c.moveTo(0, -111);
    c.lineTo(0, -104);
    c.moveTo(0, -75);
    c.lineTo(0, -61);
    c.stroke();
    c.restore();
    wardMark(c, (i + (left ? 2 : 5)) % WARD_MARKS, 88 * Math.sin(angle), -88 * Math.cos(angle), 0.63);
  }
  c.lineWidth = 1.65;
  c.beginPath();
  c.moveTo(0, -58);
  c.lineTo(43, 0);
  c.lineTo(0, 58);
  c.lineTo(-43, 0);
  c.closePath();
  c.stroke();
  wardMark(c, left ? 6 : 7, 0, 0, 2.95, 1.35);
  for (const x of [-46, 46]) {
    c.beginPath();
    c.arc(x, 0, 2.3, 0, Math.PI * 2);
    c.fill();
  }
  c.restore();
}

// paper draws the page: the paper and the shade of the spine, on the left or on the right.
function paper(c: CanvasRenderingContext2D, pictures: Pictures, left: boolean, paperUrl: string, standardWard = true): void {
  const edge = left ? [17, 2, 3, 15] : [2, 17, 15, 3];
  rounded(c, 0, 0, W, H, edge, '#e6c793', '#9a7145');
  c.save();
  rounded(c, 0, 0, W, H, edge);
  c.clip();
  const texture = pictures(paperUrl);
  if (texture !== undefined) {
    if (left) {
      c.translate(W, 0);
      c.scale(-1, 1);
    }
    c.drawImage(texture, 0, 0, W, H);
    if (left) {
      c.scale(-1, 1);
      c.translate(-W, 0);
    }
  }
  const shade = c.createLinearGradient(0, 0, W, 0);
  shade.addColorStop(0, left ? '#a978443c' : '#6246269e');
  shade.addColorStop(0.08, left ? '#fff4dc15' : '#63492812');
  shade.addColorStop(0.51, '#fff4dc3c');
  shade.addColorStop(0.91, left ? '#6d4e2121' : '#fff0d820');
  shade.addColorStop(1, left ? '#674b2b94' : '#95683f4d');
  c.fillStyle = shade;
  c.fillRect(0, 0, W, H);
  if (standardWard) pageWard(c, left);
  c.restore();
  rounded(c, 12, 10, W - 24, H - 20, 9, null, '#91633c78');
  rounded(c, 17, 15, W - 34, H - 30, 7, null, '#9d724c38');
}

// paintPatternedSheet draws the sheet that a page in the air shows while it turns, in place of what
// the page holds: the paper with columns of carved slips, a marked panel at the top and the foot,
// and a seal, on a canvas of two pixels to a unit.
export function paintPatternedSheet(
  target: HTMLCanvasElement, left: boolean, pictures: Pictures, paperUrl: string,
): void {
  target.width = W * 2;
  target.height = H * 2;
  const c = target.getContext('2d');
  if (c === null) return;
  c.scale(2, 2);
  paper(c, pictures, left, paperUrl, false);
  const cinnabar = '#8a4938';
  const bark = '#8a613c';
  const jade = '#44604b';
  rounded(c, 29, 28, W - 58, H - 56, 6, null, '#9d633e9e');
  rounded(c, 35, 34, W - 70, H - 68, 4, null, '#a775496a');
  c.lineCap = 'round';
  c.lineJoin = 'round';

  // tall ruled panels are read from top to bottom, beginning at the right
  const start = 387;
  const gap = 39.25;
  const panelWidth = 31;
  const first = 110;
  const pitch = 30.5;
  const lengths = left ? [10, 11, 10, 11, 11, 10, 11, 10, 9] : [11, 10, 11, 10, 11, 11, 10, 11, 9];
  lengths.forEach((length, col) => {
    const x = start - col * gap;
    const glaze = c.createLinearGradient(x - panelWidth / 2, 0, x + panelWidth / 2, 0);
    glaze.addColorStop(0, '#a66f3a39');
    glaze.addColorStop(0.27, '#eacd9338');
    glaze.addColorStop(0.76, '#f9e6b854');
    glaze.addColorStop(1, '#a5754938');
    rounded(c, x - panelWidth / 2, 70, panelWidth, 380, 5, glaze, '#9a73476c');
    line(c, x - 12.5, 84, x - 12.5, 438, '#89684530', 0.6);

    let mark = (col * 5 + (left ? 3 : 6)) % WARD_MARKS;
    for (let row = 0; row < length; row++) {
      const y = first + row * pitch;
      const variation = 1 + (((row * row * 3 + (row + 4) * (col + 5)) % 17) % (WARD_MARKS - 1));
      mark = (mark + variation) % WARD_MARKS;
      c.strokeStyle = row === 0 ? cinnabar : col === 0 || col === 8 ? jade : bark;
      c.globalAlpha = row === 0 ? 0.83 : 0.56 + ((col * 5 + row * 3) % 5) * 0.061;
      wardMark(c, mark, x + (((row + col) % 3) - 1) * 0.35, y, row === 0 ? 0.83 : 0.76, 1.86);
      if ((row + 2 * col) % 5 === 3) {
        c.fillStyle = cinnabar;
        c.beginPath();
        c.arc(x, y + 13.4, 1.12, 0, Math.PI * 2);
        c.fill();
      }
    }
    c.globalAlpha = 1;
  });

  for (const y of [82, 438]) {
    line(c, 53, y, 407, y, '#7f563a84', 1.2);
    line(c, 53, y + 4, 407, y + 4, '#b5835770', 0.8);
    for (let i = 0; i <= 9; i++) {
      const x = start + gap / 2 - i * gap;
      line(c, x - 2, y - 2, x + 2, y + 6, '#92573a9b', 1.2);
    }
  }

  for (const y of [53, 468]) {
    line(c, 84, y, 193, y, '#965c3993', 0.9);
    line(c, 267, y, 376, y, '#965c3993', 0.9);
    c.strokeStyle = cinnabar;
    [64, 230, 396].forEach((x, i) => {
      wardMark(c, (i * 2 + (left ? 1 : 4)) % WARD_MARKS, x, y, i === 1 ? 0.88 : 0.59, 1.65);
    });
    for (const x of [203, 257]) {
      c.fillStyle = '#a06c46a0';
      c.beginPath();
      c.arc(x, y, 1.6, 0, Math.PI * 2);
      c.fill();
    }
  }

  const x = left ? 57 : 403;
  rounded(c, x - 12, 456, 24, 24, 3, '#944936c4', '#82412d');
  rounded(c, x - 9, 459, 18, 18, 2, null, '#fde2af96');
  c.strokeStyle = '#f8dfb0';
  wardMark(c, left ? 6 : 7, x, 468, 0.49, 2.25);
}

function seal(sheet: Sheet, mark: string, x: number, y: number, size = 36, color = '#8a3f34'): void {
  rounded(sheet.c, x, y, size, size, 4, color, '#7e4034');
  rounded(sheet.c, x + 3, y + 3, size - 6, size - 6, 3, null, '#fae5bd9e');
  write(sheet, mark, x + size / 2, y + size * 0.72, {
    size: size * 0.55, serif: true, weight: 700, color: '#faeace', align: 'center',
  });
}

function heading(sheet: Sheet, kicker: string, title: string, subtitle: string, mark: string): void {
  write(sheet, kicker, 35, 42, { size: 11, weight: 750, color: '#814d38' });
  // a title that is too long for the line is written smaller
  let size = 34;
  sheet.c.font = `700 ${size}px ${sheet.view.texts.titleFont}`;
  const width = sheet.c.measureText(title).width;
  if (width > TITLE_WIDTH) size = Math.floor((size * TITLE_WIDTH) / width);
  write(sheet, title, 33, 80, { size, weight: 700, serif: true });
  write(sheet, subtitle, 35, 106, { size: 13, color: MUTED });
  seal(sheet, mark, 382, 45);
  line(sheet.c, 35, 125, 423, 125, '#ab8151');
  line(sheet.c, 35, 128, 423, 128, '#ab81514d');
}

function footer(sheet: Sheet, number: number, label: string): void {
  line(sheet.c, 36, 481, 424, 481, '#ad885977');
  write(sheet, label, 36, 501, { size: 10, color: MUTED, weight: 680 });
  write(sheet, String(number).padStart(2, '0'), 422, 501, { size: 14, serif: true, color: '#865637', align: 'right' });
}

function press(
  sheet: Sheet, label: string, x: number, y: number, w: number, h: number, look: { accented?: boolean; disabled?: boolean } = {},
): void {
  const { accented = false, disabled = false } = look;
  rounded(sheet.c, x, y, w, h, 6, disabled ? '#ead8b3' : accented ? '#385b4c' : '#efe0bb', '#a78250');
  write(sheet, label, x + w / 2, y + h / 2 + 4, {
    size: 12, color: disabled ? '#8c7a5c' : accented ? '#fff0d0' : '#684531', align: 'center', weight: 700,
  });
}

function slotFrame(sheet: Sheet, item: BookItem | undefined, x: number, y: number, size: number): void {
  const { c } = sheet;
  rounded(c, x, y, size, size, 7, item ? '#f6e5c0' : '#e8d2aa', '#ad8557');
  rounded(c, x + 3, y + 3, size - 6, size - 6, 5, null, item ? '#cbaa78' : '#b99b6b55');
  if (item === undefined) return;
  picture(sheet, item.image, x + 5, y + 5, size - 10, size - 10);
  if (item.count > 1) {
    rounded(c, x + size - 25, y + size - 19, 20, 14, 4, '#395e4c');
    write(sheet, String(item.count), x + size - 15, y + size - 8, {
      size: 9.4, weight: 750, color: '#fff0cb', align: 'center',
    });
  }
}

// profilePage is the first page: the equipment on each side of the place where the character stands.
function profilePage(sheet: Sheet): void {
  const { c, view } = sheet;
  const { texts } = view;
  heading(sheet, texts.inventoryKicker, texts.profileTitle, texts.profileSubtitle, texts.seals.profile);
  rounded(c, 112, 153, 236, 226, 10, '#e2dfb9', '#a59061');
  c.save();
  rounded(c, 113, 154, 234, 224, 9);
  c.clip();
  const halo = c.createRadialGradient(230, 251, 15, 230, 251, 130);
  halo.addColorStop(0, '#f6edcb');
  halo.addColorStop(1, '#bbc2a27d');
  c.fillStyle = halo;
  c.fillRect(112, 153, 236, 226);
  for (const radius of [74, 81, 87]) {
    c.beginPath();
    c.arc(230, 255, radius, 0, Math.PI * 2);
    c.strokeStyle = '#7b896e80';
    c.stroke();
  }
  c.restore();
  for (const [column, indexes] of [[36, LEFT_COLUMN], [369, RIGHT_COLUMN]] as const) {
    indexes.forEach((index, row) => {
      const y = 145 + row * 76;
      const slot = view.equipment[index];
      slotFrame(sheet, slot?.item, column, y, 53);
      write(sheet, slot?.label ?? '', column + 26.5, y + 67, { size: 10.7, weight: 700, align: 'center', color: MUTED });
      sheet.spots.push({ side: 0, x: column, y, w: 53, h: 53, label: slot?.label ?? '', area: 'equipment', index });
    });
  }
  press(sheet, '‹', 183, 393, 37, 32);
  press(sheet, '›', 240, 393, 37, 32);
  sheet.spots.push({ side: 0, x: 183, y: 393, w: 37, h: 32, label: texts.turnLeft, id: 'rotate-left' });
  sheet.spots.push({ side: 0, x: 240, y: 393, w: 37, h: 32, label: texts.turnRight, id: 'rotate-right' });
  footer(sheet, 1, texts.footers[0]);
}

// inventoryLastRow is the first row that the inventory page is scrolled to at most, for the number
// of slots.
export function inventoryLastRow(slots: number): number {
  return Math.max(0, Math.ceil(slots / INVENTORY_COLUMNS) - INVENTORY_ROWS);
}

// inventoryPage is the second page: the slots of the inventory in rows.
function inventoryPage(sheet: Sheet, slotLabel: (index: number) => string): void {
  const { view } = sheet;
  const { texts } = view;
  heading(sheet, texts.inventoryKicker, texts.inventoryTitle, texts.inventorySubtitle, texts.seals.inventory);
  const first = view.inventoryRow * INVENTORY_COLUMNS;
  for (let place = 0; place < INVENTORY_COLUMNS * INVENTORY_ROWS; place++) {
    const index = first + place;
    if (index >= view.inventory.length) break;
    const x = INVENTORY_LEFT + (place % INVENTORY_COLUMNS) * INVENTORY_ACROSS;
    const y = INVENTORY_TOP + Math.floor(place / INVENTORY_COLUMNS) * INVENTORY_DOWN;
    slotFrame(sheet, view.inventory[index], x, y, INVENTORY_SLOT);
    sheet.spots.push({
      side: 1, x, y, w: INVENTORY_SLOT, h: INVENTORY_SLOT, label: slotLabel(index),
      area: 'inventory', index,
    });
  }
  const lastRow = inventoryLastRow(view.inventory.length);
  if (lastRow > 0) {
    const lower = INVENTORY_TOP + (INVENTORY_ROWS - 1) * INVENTORY_DOWN + INVENTORY_SLOT - SCROLL_SIZE;
    for (const [label, glyph, y, id, disabled] of [
      [texts.scrollUp, '▲', INVENTORY_TOP, 'inventory-up', view.inventoryRow === 0],
      [texts.scrollDown, '▼', lower, 'inventory-down', view.inventoryRow >= lastRow],
    ] as const) {
      press(sheet, glyph, SCROLL_LEFT, y, SCROLL_SIZE, SCROLL_SIZE, { disabled });
      sheet.spots.push({ side: 1, x: SCROLL_LEFT, y, w: SCROLL_SIZE, h: SCROLL_SIZE, label, id, disabled });
    }
  }
  footer(sheet, 2, texts.footers[1]);
}

// potentialPage is the points to spend, with a button to put them in each group.
function potentialPage(sheet: Sheet): void {
  const { view } = sheet;
  const { texts } = view;
  const canSpend = view.unspent > 0;
  heading(sheet, texts.cultivationKicker, texts.potentialTitle, texts.potentialSubtitle, texts.seals.potential);
  view.groups.forEach((group, index) => {
    const y = 146 + index * 74;
    seal(sheet, group.seal, 44, y + 2, 33, group.color);
    write(sheet, group.title, 90, y + 23, { size: 17, weight: 700, serif: true });
    group.lines.forEach((text, row) => write(sheet, text, 90, y + 42 + row * 14, { size: 10.5, color: MUTED }));
    press(sheet, texts.spendOne, 300, y, 50, 34, { accented: true, disabled: !canSpend });
    press(sheet, texts.spendAll, 358, y, 52, 34, { disabled: !canSpend });
    sheet.spots.push({ side: 0, x: 300, y, w: 50, h: 34, label: `${texts.spendOne} ${group.title}`, id: `spend-one:${index}`, disabled: !canSpend });
    sheet.spots.push({ side: 0, x: 358, y, w: 52, h: 34, label: `${texts.spendAll} ${group.title}`, id: `spend-all:${index}`, disabled: !canSpend });
    line(sheet.c, 44, y + 64, 411, y + 64, '#a7895b66');
  });
  const canReset = view.spent > 0;
  press(sheet, texts.reset, 293, 440, 111, 32, { disabled: !canReset });
  sheet.spots.push({ side: 0, x: 293, y: 440, w: 111, h: 32, label: texts.reset, id: 'reset', disabled: !canReset });
  write(sheet, texts.spentOf, 44, 461, { size: 13, color: MUTED, weight: 650 });
  footer(sheet, 3, texts.footers[2]);
}

// statsPage is a page of rows: the name of a stat and its value, the icon at the left when it has one.
function statsPage(sheet: Sheet, title: string, subtitle: string, mark: string, rows: BookStat[], number: number, label: string): void {
  heading(sheet, sheet.view.texts.cultivatorKicker, title, subtitle, mark);
  rows.forEach((row, index) => {
    const y = 143 + index * 37;
    if (index % 2 === 0) rounded(sheet.c, 35, y, 388, 30, 4, '#a6794022');
    if (row.icon !== undefined) picture(sheet, row.icon, 43, y + 4, 22, 22);
    write(sheet, row.name, 76, y + 21, { size: 14, weight: 630 });
    write(sheet, row.value, 406, y + 21, { size: 16, weight: 740, align: 'right' });
  });
  footer(sheet, number, label);
}

// SPREADS is how many spreads the book has.
export const SPREADS = 4;

// paintSpread draws the page of the side of the spread on a canvas of two pixels to a unit, and notes
// the spots of the page in `spots`. paperUrl is the picture of the paper.
export function paintPage(
  target: HTMLCanvasElement, spread: number, side: 0 | 1, view: BookView, pictures: Pictures,
  paperUrl: string, slotLabel: (index: number) => string, spots: Spot[],
): void {
  target.width = W * 2;
  target.height = H * 2;
  const c = target.getContext('2d');
  if (c === null) return;
  c.scale(2, 2);
  const sheet: Sheet = { c, view, pictures, spots };
  paper(c, pictures, side === 0, paperUrl);
  const { texts } = view;
  if (spread === 0) {
    if (side === 0) profilePage(sheet);
    else inventoryPage(sheet, slotLabel);
  } else if (spread === 1) {
    if (side === 0) potentialPage(sheet);
    else effectPage(sheet);
  } else if (spread === 3) {
    if (side === 0) breakthroughCurrentPage(sheet);
    else breakthroughNextPage(sheet);
  } else if (side === 0) {
    statsPage(sheet, texts.statsTitle, texts.statsSubtitle, texts.seals.stats, view.statsLeft, 5, texts.footers[4]);
  } else {
    statsPage(sheet, texts.agilityTitle, texts.agilitySubtitle, texts.seals.agility, view.statsRight, 6, texts.footers[5]);
  }
}

// effectPage is what a point of each group adds, in words.
function effectPage(sheet: Sheet): void {
  const { texts } = sheet.view;
  heading(sheet, texts.cultivationKicker, texts.effectTitle, texts.effectSubtitle, texts.seals.potential);
  sheet.view.groups.forEach((group, index) => {
    const y = 147 + index * 75;
    seal(sheet, group.seal, 43, y + 3, 35, group.color);
    write(sheet, group.title, 89, y + 21, { size: 18, weight: 700, serif: true });
    group.lines.forEach((text, row) => write(sheet, text, 89, y + 41 + 16 * row, { size: 11.5, color: MUTED }));
    line(sheet.c, 43, y + 64, 412, y + 64, '#a7895b66');
  });
  footer(sheet, 4, texts.footers[3]);
}


// BREAKTHROUGH_SPREAD is the spread of the breakthrough, where the character sits on its first page.
export const BREAKTHROUGH_SPREAD = 3;

// PILL_PLACE_SIZE and HELD_PILL_SIZE are the sides of a place of the breakthrough and of a held stack,
// and HELD_PILL_COLUMNS how many held stacks fill a row.
const PILL_PLACE_SIZE = 56;
const HELD_PILL_SIZE = 46;
const HELD_PILL_COLUMNS = 5;
const HELD_PILL_ROWS = 2;

// breakthroughCurrentPage is the step that the character is at, and its qi.
function breakthroughCurrentPage(sheet: Sheet): void {
  const { c, view } = sheet;
  const { texts, breakthrough } = view;
  heading(sheet, texts.cultivationKicker, texts.breakthroughTitle, breakthrough.currentName, texts.seals.breakthrough);
  if (breakthrough.qiToGoUp > 0) {
    const share = Math.min(breakthrough.qi / breakthrough.qiToGoUp, 1);
    write(sheet, `${Math.floor(breakthrough.qi / 100)} / ${Math.floor(breakthrough.qiToGoUp / 100)}`, 423, 160, {
      size: 13, weight: 700, align: 'right', color: MUTED,
    });
    rounded(c, 35, 170, 388, 14, 7, '#e2d3ae', '#a59061');
    if (share > 0) rounded(c, 36, 171, Math.max(14, 386 * share), 12, 6, '#3f8f7a');
  }
  footer(sheet, 7, texts.footers[6]);
}

// breakthroughNextPage is the step that a breakthrough reaches, the places for the pills, the pills
// that the character holds, the chance and the button.
function breakthroughNextPage(sheet: Sheet): void {
  const { view } = sheet;
  const { texts, breakthrough } = view;
  heading(
    sheet, texts.cultivationKicker, texts.nextStepTitle, breakthrough.nextName ?? texts.nextStepNone, texts.seals.breakthrough,
  );
  breakthrough.nextLines.slice(0, 3).forEach((text, row) => write(sheet, text, 35, 152 + row * 15, { size: 11.5, color: MUTED }));
  write(sheet, texts.pillPlace, 35, 214, { size: 12, weight: 700, color: MUTED });
  breakthrough.places.forEach((item, place) => {
    const x = 230 - (breakthrough.places.length * (PILL_PLACE_SIZE + 14) - 14) / 2 + place * (PILL_PLACE_SIZE + 14);
    slotFrame(sheet, item, x, 222, PILL_PLACE_SIZE);
    sheet.spots.push({
      side: 1, x, y: 222, w: PILL_PLACE_SIZE, h: PILL_PLACE_SIZE, label: texts.pillPlace, id: `pill-remove:${place}`,
      disabled: item === undefined,
    });
  });
  write(sheet, texts.heldPills, 35, 304, { size: 12, weight: 700, color: MUTED });
  if (breakthrough.held.length === 0) write(sheet, texts.noPills, 35, 332, { size: 12, color: MUTED });
  breakthrough.held.slice(0, HELD_PILL_COLUMNS * HELD_PILL_ROWS).forEach((pill, place) => {
    const x = 35 + (place % HELD_PILL_COLUMNS) * (HELD_PILL_SIZE + 12);
    const y = 312 + Math.floor(place / HELD_PILL_COLUMNS) * (HELD_PILL_SIZE + 8);
    slotFrame(sheet, { image: pill.item.image, count: pill.left }, x, y, HELD_PILL_SIZE);
    sheet.spots.push({ side: 1, x, y, w: HELD_PILL_SIZE, h: HELD_PILL_SIZE, label: pill.name, id: `pill-add:${place}` });
  });
  write(sheet, `${texts.chance}  ${(breakthrough.chance / 100).toLocaleString(undefined, { maximumFractionDigits: 2 })}%`, 35, 440, {
    size: 17, weight: 700, serif: true,
  });
  press(sheet, texts.breakthroughButton, 293, 420, 111, 32, { accented: true, disabled: !breakthrough.canTry });
  sheet.spots.push({
    side: 1, x: 293, y: 420, w: 111, h: 32, label: texts.breakthroughButton, id: 'breakthrough', disabled: !breakthrough.canTry,
  });
  write(sheet, breakthrough.status, 35, 468, { size: 12, color: MUTED, weight: 650 });
  footer(sheet, 8, texts.footers[7]);
}
