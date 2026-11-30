import { Assets, Rectangle, Texture } from 'pixi.js';

// The look of the map of a zone, from public/assets/map: the tiles of the ground in layers (an
// index of the atlas, or -1 for none) and the props that stand on it. The server knows none of it:
// it knows only the walls.

// MapDocument is thanh-khe.json as it is written by the tool that makes the map from the draft.
export interface MapDocument {
  tileSize: number;
  widthTiles: number;
  heightTiles: number;
  atlasColumns: number;
  // layers[layer][row][column] is an index of the atlas, or -1
  layers: number[][][];
  props: Record<string, { width: number; height: number }>;
  // objects: [prop, x, y, scale, anchorX, anchorY, behind]: x and y are the foot of the prop, in
  // units; the anchor is the foot in pixels of the image; behind is 1 for what characters walk over
  objects: Array<[string, number, number, number, number, number, number]>;
}

export interface MapArt {
  readonly document: MapDocument;
  // tile is the texture of an index of the atlas
  tile(index: number): Texture;
  // prop is the texture of a prop
  prop(name: string): Texture;
}

export async function loadMapArt(baseUrl: string): Promise<MapArt> {
  const response = await fetch(`${baseUrl}thanh-khe.json`);
  if (!response.ok) throw new Error(`the map was not loaded: ${response.status}`);
  const document = (await response.json()) as MapDocument;
  const atlas = await Assets.load<Texture>(`${baseUrl}terrain.webp`);
  const names = Object.keys(document.props);
  const props = new Map<string, Texture>();
  await Promise.all(
    names.map(async (name) => {
      props.set(name, await Assets.load<Texture>(`${baseUrl}props/${name}.webp`));
    }),
  );
  const tiles = new Map<number, Texture>();
  const size = document.tileSize;
  return {
    document,
    tile: (index) => {
      let texture = tiles.get(index);
      if (texture === undefined) {
        const column = index % document.atlasColumns;
        const row = Math.floor(index / document.atlasColumns);
        texture = new Texture({
          source: atlas.source,
          frame: new Rectangle(column * size, row * size, size, size),
        });
        tiles.set(index, texture);
      }
      return texture;
    },
    prop: (name) => {
      const texture = props.get(name);
      if (texture === undefined) throw new Error(`the map has no prop ${name}`);
      return texture;
    },
  };
}
