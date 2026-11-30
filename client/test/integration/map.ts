import { readFileSync } from 'node:fs';
import path from 'node:path';
import { ROOT } from './server.js';
import type { Point } from '../../src/world/geometry.js';

// MapFacts is what is known of the map of Thanh Khe outside the server, from the file that the
// client draws: where the props stand and where the water is deep, the places that a player goes to
// and the bridges. The tests use them to choose where to click.
export interface MapFacts {
  size: number;
  // props are the feet of the props that block (every prop but a bridge)
  props: Point[];
  // deepWater are the middles of the tiles of deep water
  deepWater: Point[];
  places: Record<string, Point>;
  // bridges are two places on the banks of a river, each side of a bridge
  bridges: Array<[Point, Point]>;
}

// The layers of the map that are deep water, as the tool that made the map orders them: the river
// bed (10) and the lake depth (13).
const DEEP_LAYERS = [10, 13];

export function readMapFacts(): MapFacts {
  const document = JSON.parse(
    readFileSync(path.join(ROOT, 'client/public/assets/map/thanh-khe.json'), 'utf8'),
  ) as {
    tileSize: number;
    widthTiles: number;
    layers: number[][][];
    objects: Array<[string, number, number]>;
  };
  const tile = document.tileSize;
  const deepWater: Point[] = [];
  for (const index of DEEP_LAYERS) {
    document.layers[index]?.forEach((row, ty) =>
      row.forEach((value, tx) => {
        if (value >= 0) deepWater.push({ x: tx * tile + tile / 2, y: ty * tile + tile / 2 });
      }),
    );
  }
  return {
    size: document.widthTiles * tile,
    props: document.objects.filter(([name]) => name !== 'bridge').map(([, x, y]) => ({ x, y })),
    deepWater,
    places: {
      questBoard: { x: 3244, y: 3347 }, well: { x: 3078, y: 3072 }, market: { x: 3456, y: 3008 },
      hall: { x: 3136, y: 2195 }, training: { x: 2278, y: 2272 }, orchard: { x: 2188, y: 4979 },
      riceFields: { x: 5625, y: 5100 }, roadNorth: { x: 3456, y: 182 }, roadEast: { x: 6224, y: 2777 },
      roadWest: { x: 169, y: 3200 },
    },
    bridges: [
      [{ x: 4180, y: 3116 }, { x: 4780, y: 3116 }],
      [{ x: 4186, y: 1260 }, { x: 4780, y: 1260 }],
    ],
  };
}
