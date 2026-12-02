import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { findPath } from '../src/game/pathfinding.js';
import { villageZone } from './helpers.js';

// The ways that the server works out, found again: the way of a body from a position to a point on
// the map of the village, which the server works out with the same steps (server/game/sim/tilemap,
// path.go) and wrote to a file (`go test ./server/game/worldfile -run PathVectors -update` makes it
// again). The client must find the same points, one by one, so the character that the server moves
// by itself goes where the character of the player would go.

interface Vector {
  radius: number;
  speed: number;
  from: [number, number];
  target: [number, number];
  points: Array<[number, number]>;
}

const root = path.resolve(import.meta.dirname, '../..');
const vectors: Vector[] = JSON.parse(
  readFileSync(path.join(root, 'server/game/worldfile/testdata/path_vectors.json'), 'utf8'),
);

describe('the ways of the server', () => {
  it('are the ways of the client, point by point', () => {
    const zone = villageZone();
    const failures: string[] = [];
    for (const [index, v] of vectors.entries()) {
      const got = findPath(zone, { x: v.from[0], y: v.from[1] }, { x: v.target[0], y: v.target[1] }, v.radius, v.speed, {
        maxPoints: 512,
      }).map((p) => [p.x, p.y]);
      if (JSON.stringify(got) !== JSON.stringify(v.points)) {
        failures.push(
          `way ${index} (radius ${v.radius}, speed ${v.speed}, from ${v.from}, to ${v.target}): ` +
            `${got.length} points, the server has ${v.points.length}`,
        );
      }
    }
    expect(failures.slice(0, 5), `${failures.length} of ${vectors.length} ways differ`).toEqual([]);
  });
});
