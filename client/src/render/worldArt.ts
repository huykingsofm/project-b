import { Assets, Rectangle, Texture } from 'pixi.js';
import { tileFrame } from './tileFrame.js';

// The look of the world, from the catalog (`/world/art.json`, plan/en/art-storage.md) and the
// pictures of the ground that it names: the tilesets of the ground, the sprites of the things that
// stand on it, what each type of static entity is drawn with, and the layers of the ground of each
// zone. A picture is told by an ID whose first parts are its kind (`ground/tileset/…`,
// `ground/sprite/…`, `minimap/…`).

// GROUND_BRANCH is the branch of the pictures of the ground, which are loaded at the start.
const GROUND_BRANCH = 'ground/';

export interface CatalogPicture {
  url: string;
  tileSize?: number;
  columns?: number;
  padding?: number;
  anchorX?: number;
  anchorY?: number;
}

export interface ArtType {
  name: string;
  // sprite is the ID of the picture that draws the type, or nothing for a type that is not drawn
  sprite?: string;
  // ground says that characters walk over it (a bridge) rather than behind or in front of it
  ground: boolean;
  // footX and footY are where the picture stands, counted from the top left corner of the
  // rectangle of the entity, in units, at the size of the picture
  footX: number;
  footY: number;
}

export interface ArtLayer {
  name: string;
  // tileset is the ID of the picture of the tileset
  tileset: string;
  // cells are [x, y, index in the picture]
  cells: Array<[number, number, number]>;
}

export interface WorldArtDocument {
  pictures: Record<string, CatalogPicture>;
  // species is the ID of the atlas of each species, by its number
  species: Record<string, string>;
  types: Record<string, ArtType>;
  // minimap is the ID of the picture of the whole map
  zones: Record<string, { layers: ArtLayer[] | null; minimap?: string }>;
}

// SpriteArt is a picture of a thing, with the point of it that stands on the ground in pixels.
export interface SpriteArt {
  texture: Texture;
  anchorX: number;
  anchorY: number;
}

export interface WorldArt {
  readonly document: WorldArtDocument;
  // tile is the texture of the tile with the index of a tileset
  tile(tilesetId: string, index: number): Texture;
  // tileSize is how many units a tile of the tileset is wide and high
  tileSize(tilesetId: string): number;
  // sprite is the picture with the ID, or nothing when the art has none
  sprite(id: string): SpriteArt | undefined;
  // type is how the static entities of a type are drawn, or nothing when the world told none
  type(typeId: number): ArtType | undefined;
  // layersOf is the layers of the ground of the zone with the number, counted from 1
  layersOf(zoneNumber: number): readonly ArtLayer[];
  // minimapOf is the URL of the picture of the whole map of the zone with the number, counted from
  // 1, or nothing when the map has none
  minimapOf(zoneNumber: number): string | undefined;
}

// loadWorldArt reads the document at the URL and the pictures that it names.
export async function loadWorldArt(url: string): Promise<WorldArt> {
  const response = await fetch(url);
  if (!response.ok) throw new Error(`the art of the world was not loaded: ${response.status}`);
  const document = (await response.json()) as WorldArtDocument;
  const textures = new Map<string, Texture>();
  await Promise.all(
    Object.entries(document.pictures)
      .filter(([id]) => id.startsWith(GROUND_BRANCH))
      .map(async ([id, picture]) => {
        textures.set(id, await Assets.load<Texture>(picture.url));
      }),
  );
  const tiles = new Map<string, Texture>();
  const textureOf = (id: string): Texture => {
    const texture = textures.get(id);
    if (texture === undefined) throw new Error(`the art has no picture ${id}`);
    return texture;
  };
  const entryOf = (id: string): CatalogPicture => {
    const entry = document.pictures[id];
    if (entry === undefined) throw new Error(`the art has no ${id}`);
    return entry;
  };
  return {
    document,
    tile: (tilesetId, index) => {
      const key = `${tilesetId}/${index}`;
      let texture = tiles.get(key);
      if (texture === undefined) {
        texture = new Texture({
          source: textureOf(tilesetId).source,
          frame: new Rectangle(...tileFrame(entryOf(tilesetId), index)),
        });
        tiles.set(key, texture);
      }
      return texture;
    },
    tileSize: (tilesetId) => entryOf(tilesetId).tileSize ?? 0,
    sprite: (id) => {
      const entry = document.pictures[id];
      if (entry === undefined) return undefined;
      return { texture: textureOf(id), anchorX: entry.anchorX ?? 0, anchorY: entry.anchorY ?? 0 };
    },
    type: (typeId) => document.types[String(typeId)],
    layersOf: (zoneNumber) => document.zones[String(zoneNumber)]?.layers ?? [],
    minimapOf: (zoneNumber) => {
      const minimap = document.zones[String(zoneNumber)]?.minimap;
      return minimap === undefined ? undefined : document.pictures[minimap]?.url;
    },
  };
}
