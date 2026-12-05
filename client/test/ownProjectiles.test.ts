import { describe, expect, it } from 'vitest';
import { OwnProjectiles } from '../src/predict/ownProjectiles.js';
import { ZoneLayerModel, type Flight } from '../src/world/model.js';

const TICK_MS = 50;
const ACK_WAIT_MS = 500;
// a flight east from (100, 100), from 40 to 440 units, 20 units a tick
const FLIGHT: Flight = {
  origin: { x: 100, y: 100 }, toward: { x: 600, y: 100 }, startUnits: 40, rangeUnits: 440, speedPerSecond: 400,
  skillId: 3,
};

function resolve(layer: ZoneLayerModel, seq: number, tick: number, entityIds: bigint[]): void {
  layer.resolved.push({ seq, tick, entityIds });
  layer.resolvedCount++;
}

function thrown() {
  const layer = new ZoneLayerModel();
  const projectiles = new OwnProjectiles(TICK_MS, () => ACK_WAIT_MS);
  projectiles.throw(7, FLIGHT, 10, 0);
  return { layer, projectiles };
}

describe('OwnProjectiles', () => {
  it('flies a projectile that the player threw at once, by the rule of the server', () => {
    const { layer, projectiles } = thrown();
    projectiles.update(layer, 0, 10);

    expect(projectiles.drawnAt(10).map((drawn) => drawn.at)).toEqual([{ x: 140, y: 100 }]);
    expect(projectiles.drawnAt(12.5).map((drawn) => drawn.at)).toEqual([{ x: 190, y: 100 }]);
  });

  it('is taken over by the projectile of the server, on its flight from the tick it was thrown in', () => {
    const { layer, projectiles } = thrown();
    const real = { ...FLIGHT, origin: { x: 102, y: 100 } };
    resolve(layer, 7, 11, [55n]);
    layer.entities.set(55n, { id: 55n, x: 142, y: 100, radius: 42, facing: 0, dead: false, projectile: real });
    projectiles.update(layer, 100, 12);

    expect([...projectiles.takenOver()]).toEqual([55n]);
    const [drawn] = projectiles.drawnAt(12);
    expect(drawn?.projectile.key).toBe('own-7');
    expect(drawn?.at).toEqual({ x: 162, y: 100 });

    layer.entities.delete(55n);
    projectiles.update(layer, 200, 14);
    expect(projectiles.drawnAt(14)).toEqual([]);
    expect(projectiles.takenOver().size).toBe(0);
  });

  it('vanishes when the server says the cast made nothing', () => {
    const { layer, projectiles } = thrown();
    resolve(layer, 7, 11, []);
    projectiles.update(layer, 100, 12);

    expect(projectiles.drawnAt(12)).toEqual([]);
  });

  it('vanishes when the server does not answer in time, or when it is spent before it does', () => {
    const late = thrown();
    late.projectiles.update(late.layer, ACK_WAIT_MS + 1, 12);
    expect(late.projectiles.drawnAt(12)).toEqual([]);

    const spent = thrown();
    spent.projectiles.update(spent.layer, 100, 10 + 20);
    expect(spent.projectiles.drawnAt(30)).toEqual([]);
  });
});
