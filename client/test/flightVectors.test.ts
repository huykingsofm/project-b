import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { flightDistanceAt, flightSpent, pointAlong } from '../src/game/flight.js';

// The flights that the server makes, worked out again: the rule of the server for where a
// projectile is at each tick, for random lines, numbers and lengths of a tick that Go made and
// wrote to a file (server/game/sim/state/entity, `go test ./server/game/sim/state/entity -run
// FlightVectors -update` makes it again). The client predicts the projectile of the player with
// the same rule, so every position of every flight must be the same.

interface Vector {
  origin: [number, number];
  toward: [number, number];
  startUnits: number;
  rangeUnits: number;
  speedPerSecond: number;
  tickMs: number;
  positions: Array<[number, number]>;
}

const root = path.resolve(import.meta.dirname, '../..');
const vectors: Vector[] = JSON.parse(
  readFileSync(path.join(root, 'server/game/sim/state/entity/testdata/flight_vectors.json'), 'utf8'),
);

describe('the flights of the server', () => {
  it('are the flights of the client, tick by tick', () => {
    expect(vectors.length).toBeGreaterThan(100);
    const failures: string[] = [];
    for (const [index, v] of vectors.entries()) {
      const flight = {
        origin: { x: v.origin[0], y: v.origin[1] },
        toward: { x: v.toward[0], y: v.toward[1] },
        startUnits: v.startUnits,
        rangeUnits: v.rangeUnits,
        speedPerSecond: v.speedPerSecond,
        skillId: 3,
      };
      const positions: Array<[number, number]> = [];
      for (let tick = 0; ; tick++) {
        const at = pointAlong(flight.origin, flight.toward, flightDistanceAt(flight, tick, v.tickMs));
        positions.push([at.x, at.y]);
        if (flightSpent(flight, tick, v.tickMs)) break;
      }
      if (JSON.stringify(positions) !== JSON.stringify(v.positions)) failures.push(`flight ${index}`);
    }
    expect(failures).toEqual([]);
  });
});
