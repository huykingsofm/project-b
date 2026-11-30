import { readFileSync } from 'node:fs';
import path from 'node:path';
import { bench, describe } from 'vitest';
import { findPath } from '../src/game/pathfinding.js';
import { ZoneModel } from '../src/world/model.js';
import { readMapFacts } from '../test/integration/map.js';

// How long the client takes to work out a way on the big map of the tests, the village of Ben Lieu
// (400 by 400 cells), for the clicks that cost the most and the ones that cost the least. The walls
// are the water of the map: what the static entities block is cells of the same grid.

const root = path.resolve(import.meta.dirname, '../..');
const rows: string[] = JSON.parse(readFileSync(path.join(root, 'test', 'configs', 'maps', 'big.json'), 'utf8')).wallRows;
const zone = new ZoneModel();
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

const SPAWN = { x: 3224, y: 3144 };
const facts = readMapFacts();
const [bank, farBank] = facts.bridges[0] ?? [SPAWN, SPAWN];
const water = facts.deepWater[Math.floor(facts.deepWater.length / 2)] ?? SPAWN;

const CLICKS: Array<[string, { x: number; y: number }, { x: number; y: number }]> = [
  ['a straight line in the open', SPAWN, { x: 3224, y: 2800 }],
  ['near, round the water', SPAWN, { x: 2900, y: 2100 }],
  ['from the spawn to the north road, 2,800 units', SPAWN, { x: 3456, y: 344 }],
  ['across a river by a bridge', bank, farBank],
  ['from corner to corner, 8,000 units', { x: 344, y: 6200 }, { x: 6056, y: 3136 }],
  ['to the middle of the water, which cannot be reached', SPAWN, water],
];

describe('findPath on the map of Ben Lieu', () => {
  for (const [name, from, to] of CLICKS) {
    bench(name, () => {
      findPath(zone, from, to, RADIUS, SPEED, { maxPoints: 512 });
    });
  }
});
