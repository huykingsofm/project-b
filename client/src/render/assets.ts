import { Assets, Rectangle, Texture } from 'pixi.js';
import { BODY_CELL, BODY_COLUMNS } from './bodyLayout.js';
import type { View } from './directions.js';
import { RABBIT_CELL } from './rabbitAtlas.js';

// The art that the demo draws, from public/assets.
//
// A body atlas is a sheet of 5 columns by 4 rows of cells of 96 by 96 pixels: a cell is a body, the
// number of the row is its style and the column its base. There is one sheet for each of the nine
// views. The sheet of gear has 4 columns of cells of the same size: weapons 0 to 3, capes 4 and 5,
// crowns 6 and 7.

const GEAR_COLUMNS = 4;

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
  // bodyPart is the part of a body, in the view, of the cell of the sheet (style * 5 + base): a
  // rectangle of that cell, in its pixels
  bodyPart(view: View, cell: number, x: number, y: number, width: number, height: number): Texture;
  // gear is the texture of a piece of gear
  gear(index: number): Texture;
  // rabbitCell is the cell of the sheet of the rabbit at the row and the column
  rabbitCell(row: number, column: number): Texture;
}

export async function loadArt(baseUrl: string): Promise<Art> {
  const sheets = new Map<View, Texture>();
  await Promise.all(
    (Object.entries(BODY_FILES) as Array<[View, string]>).map(async ([view, file]) => {
      sheets.set(view, await Assets.load<Texture>(`${baseUrl}${file}.webp`));
    }),
  );
  const gear = await Assets.load<Texture>(`${baseUrl}gear.webp`);
  const rabbit = await Assets.load<Texture>(`${baseUrl}rabbit.webp`);
  const cache = new Map<string, Texture>();
  const part = (key: string, sheet: Texture, frame: Rectangle) => {
    let texture = cache.get(key);
    if (texture === undefined) {
      texture = new Texture({ source: sheet.source, frame });
      cache.set(key, texture);
    }
    return texture;
  };
  return {
    rabbitCell: (row, column) =>
      part(
        `rabbit/${row}/${column}`,
        rabbit,
        new Rectangle(column * RABBIT_CELL, row * RABBIT_CELL, RABBIT_CELL, RABBIT_CELL),
      ),
    bodyPart: (view, cell, x, y, width, height) => {
      const sheet = sheets.get(view);
      if (sheet === undefined) throw new Error(`no body sheet for the view ${view}`);
      const frame = new Rectangle(
        (cell % BODY_COLUMNS) * BODY_CELL + x,
        Math.floor(cell / BODY_COLUMNS) * BODY_CELL + y,
        width,
        height,
      );
      return part(`${view}/${cell}/${x},${y},${width},${height}`, sheet, frame);
    },
    gear: (index) =>
      part(
        `gear/${index}`,
        gear,
        new Rectangle((index % GEAR_COLUMNS) * BODY_CELL, Math.floor(index / GEAR_COLUMNS) * BODY_CELL, BODY_CELL, BODY_CELL),
      ),
  };
}
