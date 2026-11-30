import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { Collision } from '../src/world/collision.js';
import { newWalk, stepWalk, walkDone } from '../src/world/walk.js';
import { villageZone } from './helpers.js';

// The walks that the server makes, run again: the rule of the server for a body that goes through
// points, on the map of the village, for random walks that Go made and wrote to a file
// (server/game/worldfile, `go test ./server/game/worldfile -run WalkVectors -update` makes it
// again). The client works out where the server takes the character with the same rule, so every
// tick of every walk must be the same, the first ticks one by one and all of them by a hash.

interface Vector {
  radius: number;
  speed: number;
  start: [number, number];
  points: Array<[number, number]>;
  ticks: number;
  final: [number, number];
  first: Array<Array<[number, number]>>;
  hash: string;
}

const LIMIT = 400;
const root = path.resolve(import.meta.dirname, '../..');
const vectors: Vector[] = JSON.parse(
  readFileSync(path.join(root, 'server/game/worldfile/testdata/walk_vectors.json'), 'utf8'),
);

describe('the walks of the server', () => {
  it('are the walks of the client, tick by tick', () => {
    const collision = new Collision(villageZone());
    const failures: string[] = [];
    for (const [index, v] of vectors.entries()) {
      const points = v.points.map(([x, y]) => ({ x, y }));
      let walk = newWalk(points);
      let at = { x: v.start[0], y: v.start[1] };
      const hash = new Fnv();
      let ticks = 0;
      let wrong: string | undefined;
      while (ticks < LIMIT) {
        const step = stepWalk(collision, walk, at, v.speed, v.radius);
        if (step.path.length === 0) break;
        const got = step.path.map((p) => [p.x, p.y]);
        const want = v.first[ticks];
        if (want !== undefined && wrong === undefined && JSON.stringify(got) !== JSON.stringify(want)) {
          wrong = `tick ${ticks + 1}: the client goes through ${JSON.stringify(got)}, the server went through ${JSON.stringify(want)}`;
        }
        ticks++;
        for (const p of step.path) hash.position(p.x, p.y);
        hash.endOfTick();
        walk = step.walk;
        at = step.path[step.path.length - 1] ?? at;
        if (walkDone(walk)) break;
      }
      const result = `${ticks} ticks, ends at [${at.x},${at.y}], hash ${hash.hex()}`;
      const expected = `${v.ticks} ticks, ends at [${v.final[0]},${v.final[1]}], hash ${v.hash}`;
      if (wrong !== undefined || result !== expected) {
        failures.push(
          `walk ${index} (radius ${v.radius}, speed ${v.speed}, from [${v.start}], points ${JSON.stringify(v.points)}): ${wrong ?? `the client ends with ${result}, the server with ${expected}`}`,
        );
      }
    }
    expect(failures.slice(0, 5)).toEqual([]);
    expect(vectors.length).toBeGreaterThanOrEqual(2000);
  }, 120_000);
});

// Fnv is the 64 bit FNV-1a hash over the positions as the server writes them: two signed 32 bit
// numbers, most significant byte first, and a number of -1 at the end of a tick.
class Fnv {
  private value = 0xcbf29ce484222325n;

  position(x: number, y: number): void {
    this.number(x);
    this.number(y);
  }

  endOfTick(): void {
    this.number(-1);
  }

  hex(): string {
    return this.value.toString(16).padStart(16, '0');
  }

  private number(n: number): void {
    for (const byte of [(n >>> 24) & 255, (n >>> 16) & 255, (n >>> 8) & 255, n & 255]) {
      this.value ^= BigInt(byte);
      this.value = (this.value * 0x100000001b3n) & 0xffffffffffffffffn;
    }
  }
}
