import { readFileSync } from 'node:fs';
import path from 'node:path';
import { ROOT } from './server.js';
import type { Point } from '../../src/world/geometry.js';

// MapFacts is what is known of the big map of the tests outside the server, from the files that the
// server makes its world of: where the things that block stand, where the water is, the places
// that a player goes to and the bridges. The tests use them to choose where to click.
export interface MapFacts {
  size: number;
  // props are the feet of the entities that block
  props: Point[];
  // deepWater are the middles of the cells of water
  deepWater: Point[];
  places: Record<string, Point>;
  // bridges are two places on the banks of a river, each side of a bridge
  bridges: Array<[Point, Point]>;
}

interface MapFile {
  widthCells: number;
  wallRows: string[];
  placements: Array<{ type: string; origin: Point; scale?: number }>;
}

interface EntitiesFile {
  static: Array<{ name: string; collision: { shape?: string; width?: number; depth?: number } }>;
}

const CELL = 16;
const CONFIGS = path.join(ROOT, 'test', 'configs');

export function readMapFacts(): MapFacts {
  const map = JSON.parse(readFileSync(path.join(CONFIGS, 'maps', 'big.json'), 'utf8')) as MapFile;
  const entities = JSON.parse(readFileSync(path.join(CONFIGS, 'entities.json'), 'utf8')) as EntitiesFile;
  const collision = new Map(entities.static.map((t) => [t.name, t.collision]));
  const deepWater: Point[] = [];
  map.wallRows.forEach((row, y) => {
    for (let x = 0; x < row.length; x++) {
      if (row[x] === '#') deepWater.push({ x: x * CELL + CELL / 2, y: y * CELL + CELL / 2 });
    }
  });
  const props: Point[] = [];
  const bridgeAt: Point[] = [];
  for (const placement of map.placements) {
    const shape = collision.get(placement.type);
    const scale = placement.scale ?? 1;
    // the foot of the picture is the middle of the rectangle of the entity
    const foot = {
      x: placement.origin.x + ((shape?.width ?? 0) * scale) / 2,
      y: placement.origin.y + ((shape?.depth ?? 0) * scale) / 2,
    };
    if (placement.type.startsWith('bridge')) bridgeAt.push(foot);
    else if (shape?.shape !== 'none') props.push(foot);
  }
  const isWater = (at: Point): boolean =>
    map.wallRows[Math.floor(at.y / CELL)]?.[Math.floor(at.x / CELL)] === '#';
  return {
    size: map.widthCells * CELL,
    props,
    deepWater,
    places: {
      square: { x: 3225, y: 3142 }, market: { x: 3027, y: 2777 }, homesWest: { x: 2304, y: 2752 },
      homesEast: { x: 3840, y: 3603 }, boarWoods: { x: 1536, y: 1216 },
      hedgehogMeadow: { x: 4864, y: 1024 }, deerWoods: { x: 5376, y: 3712 }, farms: { x: 1600, y: 3840 },
      bandits: { x: 3584, y: 5760 }, roadNorth: { x: 3456, y: 344 }, roadEast: { x: 6056, y: 3136 },
      roadWest: { x: 344, y: 3136 },
    },
    bridges: bridgeAt.flatMap((at): Array<[Point, Point]> => {
      // the banks are the nearest dry places on a line through the bridge, each side of it
      for (const [dx, dy] of [[1, 0], [0, 1]] as const) {
        const side = (sign: number): Point | undefined => {
          for (let d = 60; d < 600; d += 20) {
            const p = { x: at.x + sign * d * dx, y: at.y + sign * d * dy };
            if (!isWater(p)) return p;
          }
          return undefined;
        };
        const before = side(-1);
        const after = side(1);
        if (before !== undefined && after !== undefined) return [[before, after]];
      }
      return [];
    }),
  };
}
