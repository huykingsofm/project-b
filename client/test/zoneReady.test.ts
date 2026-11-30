import { describe, expect, it } from 'vitest';
import { ZoneReady } from '../src/app/zoneReady.js';
import { findPath } from '../src/game/pathfinding.js';
import { WorldModel, ZoneLayerModel } from '../src/world/model.js';
import { zoneOf } from './helpers.js';

const ZONE_ID = 7n;

// A world with a zone of 10 by 5 tiles and a zonelayer in it, which has the character of the player
// once `withSelf` says so.
function world(withSelf: boolean): WorldModel {
  const model = new WorldModel();
  model.zones.set(ZONE_ID, zoneOf(10, 5, [[5, 0], [5, 1]]));
  const layer = new ZoneLayerModel();
  layer.zoneId = ZONE_ID;
  if (withSelf) {
    layer.viewerCharacterId = 101n;
    layer.viewerEntityId = 1n;
    layer.entities.set(1n, { id: 1n, x: 100, y: 200, radius: 12, facing: 0, dead: false });
  }
  model.zoneLayers.set(1n, layer);
  return model;
}

describe('ZoneReady', () => {
  it('makes it once for the zone of the character, and says so only the first time', () => {
    const ready = new ZoneReady();
    const model = world(true);

    expect(ready.prepare(model)).toBe(true);
    expect(ready.prepare(model)).toBe(false);
  });

  it('makes it again for a zone that replaces the one before it', () => {
    const ready = new ZoneReady();
    const model = world(true);
    ready.prepare(model);

    model.zones.set(ZONE_ID, zoneOf(10, 5, []));

    expect(ready.prepare(model)).toBe(true);
  });

  it('waits until the character is in the zone', () => {
    const ready = new ZoneReady();

    expect(ready.prepare(world(false))).toBe(false);
    expect(ready.prepare(new WorldModel())).toBe(false);
  });

  it('leaves the way finder to give the same way as it gives with no preparation', () => {
    const prepared = world(true);
    new ZoneReady().prepare(prepared);
    const cold = world(true);
    const from = { x: 100, y: 200 };
    const to = { x: 500, y: 100 };

    const before = findPath(cold.zoneOfSelf()!, from, to, 12, 10, { maxPoints: 512 });
    const after = findPath(prepared.zoneOfSelf()!, from, to, 12, 10, { maxPoints: 512 });

    expect(after).toEqual(before);
    expect(after.length).toBeGreaterThan(0);
  });
});
