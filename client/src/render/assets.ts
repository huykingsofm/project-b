import { Assets, Rectangle, Texture } from 'pixi.js';
import type { View } from './directions.js';

// The art that the demo draws, from public/assets (copied from the draft that the owner made).
//
// A body atlas is a sheet of 5 columns by 4 rows of cells of 96 by 96 pixels: a cell is a body, the
// number of the row is its style and the column its base. There is one sheet for each of the nine
// views. The feet of a body are at the point (48, 82) of its cell once it is drawn at 76 pixels.
// The sheet `tiles` has 4 columns by 3 rows of cells of 176 by 176: trees, rocks and such, each
// standing on the middle of the bottom of its cell.

export const BODY_CELL = 96;
export const BODY_COLUMNS = 5;
export const BODY_SIZE = 76;
export const BODY_FEET = { x: 48, y: 82 };
export const BODY_ORIGIN = { x: 10, y: 10 };
export const PROP_CELL = 176;
export const PROP_COLUMNS = 4;
export const TREE_PROP = 4;

const BODY_FILES: Record<View, string> = {
  southeast: 'bodies',
  east: 'bodies-east',
  ese: 'bodies-ese',
  sse: 'bodies-sse',
  south: 'bodies-south',
  north: 'bodies-north',
  nne: 'bodies-nne',
  northeast: 'bodies-northeast',
  ene: 'bodies-ene',
};

export interface Art {
  // body is the texture of the body of the style and the base, in a view
  body(view: View, style: number, base: number): Texture;
  prop(index: number): Texture;
}

export async function loadArt(baseUrl: string): Promise<Art> {
  const sheets = new Map<View, Texture>();
  await Promise.all(
    (Object.entries(BODY_FILES) as Array<[View, string]>).map(async ([view, file]) => {
      sheets.set(view, await Assets.load<Texture>(`${baseUrl}${file}.webp`));
    }),
  );
  const props = await Assets.load<Texture>(`${baseUrl}tiles.webp`);
  const cache = new Map<string, Texture>();
  const cell = (key: string, sheet: Texture, index: number, columns: number, size: number) => {
    let texture = cache.get(key);
    if (texture === undefined) {
      const frame = new Rectangle((index % columns) * size, Math.floor(index / columns) * size, size, size);
      texture = new Texture({ source: sheet.source, frame });
      cache.set(key, texture);
    }
    return texture;
  };
  return {
    body: (view, style, base) => {
      const sheet = sheets.get(view);
      if (sheet === undefined) throw new Error(`no body sheet for the view ${view}`);
      return cell(`${view}/${style}/${base}`, sheet, style * BODY_COLUMNS + base, BODY_COLUMNS, BODY_CELL);
    },
    prop: (index) => cell(`prop/${index}`, props, index, PROP_COLUMNS, PROP_CELL),
  };
}
