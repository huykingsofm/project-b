// The part of the picture of a tileset that a tile is, with no dependence on the renderer.

// TilesetEntry is what the art tells of a tileset.
export interface TilesetEntry {
  tileSize?: number;
  columns?: number;
  // padding is how many pixels round each tile of the picture copy its own edge
  padding?: number;
}

// tileFrame is the part of the picture of a tileset that the tile with the index is: x, y, width and
// height in pixels. A tile has `padding` pixels round it that copy its own edge, which the frame
// leaves out, so a tile drawn at a scale that is not 1 takes in no pixel of its neighbour.
export function tileFrame(entry: TilesetEntry, index: number): [number, number, number, number] {
  const size = entry.tileSize ?? 0;
  const padding = entry.padding ?? 0;
  const columns = entry.columns ?? 1;
  const step = size + 2 * padding;
  return [(index % columns) * step + padding, Math.floor(index / columns) * step + padding, size, size];
}
