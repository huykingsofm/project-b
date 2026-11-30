import { readFileSync } from 'node:fs';
import path from 'node:path';
import { bench, describe } from 'vitest';
import { findPath } from '../src/game/pathfinding.js';
import { ZoneModel } from '../src/world/model.js';

// How long the client takes to work out a way on the real map of Thanh Khe (100 by 100 tiles, 400
// by 400 cells), for the clicks that cost the most and the ones that cost the least.

const root = path.resolve(import.meta.dirname, '../..');
const rows: string[] = JSON.parse(readFileSync(path.join(root, 'test', 'world-test-big.json'), 'utf8')).zones[0].map.wallRows;
const zone = new ZoneModel();
zone.widthTiles = 100;
zone.heightTiles = 100;
zone.widthCells = 400;
zone.heightCells = 400;
zone.cellUnit = 16;
zone.walls = new Uint8Array((400 * 400 + 7) >> 3);
rows.forEach((row, y) => {
  for (let x = 0; x < row.length; x++) {
    if (row[x] === '#') {
      const i = y * 400 + x;
      zone.walls[i >> 3] = (zone.walls[i >> 3] ?? 0) | (1 << (i & 7));
    }
  }
});
const RADIUS = 24;
const SPEED = 10;

const CLICKS: Array<[string, { x: number; y: number }, { x: number; y: number }]> = [
  ['a straight line in the open', { x: 3232, y: 5408 }, { x: 3232, y: 5000 }],
  ['near, round a few trees', { x: 3232, y: 5408 }, { x: 3000, y: 4600 }],
  ['from the spawn to the north gate, 5,000 units', { x: 3232, y: 5408 }, { x: 3456, y: 182 }],
  ['across the river by a bridge', { x: 4180, y: 3116 }, { x: 4780, y: 3116 }],
  ['from corner to corner, 8,000 units', { x: 169, y: 6200 }, { x: 6224, y: 2777 }],
  ['to the middle of a lake, which cannot be reached', { x: 3232, y: 5408 }, { x: 600, y: 1100 }],
];

describe('findPath on the map of Thanh Khe', () => {
  for (const [name, from, to] of CLICKS) {
    bench(name, () => {
      findPath(zone, from, to, RADIUS, SPEED, { maxPoints: 512 });
    });
  }
});
