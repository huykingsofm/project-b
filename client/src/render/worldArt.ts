import { Assets, Rectangle, Texture } from 'pixi.js';
import type { Atlas, ArtLayer, ArtType, Catalog } from './catalog.js';
import { tileFrame } from './tileFrame.js';

// The pictures that the world is drawn with, loaded from the catalog once the player is in: the
// ground, the characters, the people, the effects and the items that lie on the ground. The
// pictures of the HUD are not among them: they are shown from their URLs before the player is in.

// TEXTURE_BRANCHES are the branches of the catalog whose pictures are loaded as textures.
const TEXTURE_BRANCHES = ['ground/', 'character/', 'effect/', 'actor/'];

// CellPart is a rectangle of a cell of an atlas, in the pixels of that cell.
export interface CellPart {
  x: number;
  y: number;
  width: number;
  height: number;
}

// SpriteArt is a picture of a thing, with the point of it that stands on the ground in pixels.
export interface SpriteArt {
  texture: Texture;
  anchorX: number;
  anchorY: number;
}

export interface WorldArt {
  readonly catalog: Catalog;
  // texture is the whole picture with the ID
  texture(id: string): Texture;
  // atlas is how the picture with the ID is cut into cells
  atlas(id: string): Atlas;
  // cell is the cell of the atlas with the ID at the row and the column, or the part of that cell,
  // a rectangle in its pixels
  cell(id: string, row: number, column: number, part?: CellPart): Texture;
  // frame is the part of the picture with the ID that is width by height pixels with its top left
  // corner at (x, y)
  frame(id: string, x: number, y: number, width: number, height: number): Texture;
  // tile is the texture of the tile with the index of a tileset
  tile(tilesetId: string, index: number): Texture;
  // tileSize is how many units a tile of the tileset is wide and high
  tileSize(tilesetId: string): number;
  // sprite is the picture with the ID, or nothing when the catalog has none
  sprite(id: string): SpriteArt | undefined;
  // type is how the static entities of a type are drawn, or nothing when the world told none
  type(typeId: number): ArtType | undefined;
  // layersOf is the layers of the ground of the zone with the number, counted from 1
  layersOf(zoneNumber: number): readonly ArtLayer[];
}

// loadWorldArt loads the pictures of the catalog that the world is drawn with.
export async function loadWorldArt(catalog: Catalog): Promise<WorldArt> {
  const textures = new Map<string, Texture>();
  const itemsOnTheGround = Object.values(catalog.document.items).map((item) => item.ground);
  const ids = [
    ...new Set([...TEXTURE_BRANCHES.flatMap((branch) => catalog.idsUnder(branch)), ...itemsOnTheGround]),
  ];
  await Promise.all(
    ids.map(async (id) => {
      textures.set(id, await Assets.load<Texture>(catalog.url(id)));
    }),
  );
  const textureOf = (id: string): Texture => {
    const texture = textures.get(id);
    if (texture === undefined) throw new Error(`the art has no picture ${id}`);
    return texture;
  };
  const atlasOf = (id: string): Atlas => {
    const atlas = catalog.picture(id).atlas;
    if (atlas === undefined) throw new Error(`the picture ${id} is not an atlas`);
    return atlas;
  };
  const parts = new Map<string, Texture>();
  const part = (key: string, id: string, frame: () => Rectangle): Texture => {
    let texture = parts.get(key);
    if (texture === undefined) {
      texture = new Texture({ source: textureOf(id).source, frame: frame() });
      parts.set(key, texture);
    }
    return texture;
  };
  const document = catalog.document;
  return {
    catalog,
    texture: textureOf,
    atlas: atlasOf,
    cell: (id, row, column, cellPart) => {
      const { cell } = atlasOf(id);
      const { x, y, width, height } = cellPart ?? { x: 0, y: 0, width: cell, height: cell };
      return part(`${id}#${row},${column}:${x},${y},${width},${height}`, id,
        () => new Rectangle(column * cell + x, row * cell + y, width, height));
    },
    frame: (id, x, y, width, height) =>
      part(`${id}#${x},${y},${width},${height}`, id, () => new Rectangle(x, y, width, height)),
    tile: (tilesetId, index) =>
      part(`${tilesetId}#${index}`, tilesetId, () => new Rectangle(...tileFrame(catalog.picture(tilesetId), index))),
    tileSize: (tilesetId) => catalog.picture(tilesetId).tileSize ?? 0,
    sprite: (id) => {
      const entry = document.pictures[id];
      if (entry === undefined) return undefined;
      return { texture: textureOf(id), anchorX: entry.anchorX ?? 0, anchorY: entry.anchorY ?? 0 };
    },
    type: (typeId) => document.types[String(typeId)],
    layersOf: (zoneNumber) => document.zones[String(zoneNumber)]?.layers ?? [],
  };
}
