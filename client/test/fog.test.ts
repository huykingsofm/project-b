import { describe, expect, it } from 'vitest';
import { ZoneLayerModel, type Entity } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';
import { isLit, litCircles } from '../src/world/sight.js';

function person(
  id: bigint, x: number, y: number, groupId: bigint, sightUnits: number, sharesSight: boolean,
): Entity {
  return {
    id, x, y, radius: 16, facing: 0, dead: false,
    character: {
      id, name: 'a', health: 1, energy: 0, stamina: 0, running: false, progress: aProgress(), stats: aStats({ maxHealth: 1, walkSpeedPerSecond: 20, sightUnits }),
      species: 0, formId: 0, groupId, sharesSight, skills: [], weaponItemId: 0, lookId: 1, majorRealm: 0,
    },
  };
}

function layerWith(...entities: Entity[]): ZoneLayerModel {
  const layer = new ZoneLayerModel();
  layer.viewerEntityId = 1n;
  layer.viewerCharacterId = 1n;
  layer.sight = 500;
  for (const entity of entities) layer.entities.set(entity.id, entity);
  return layer;
}

describe('lit circles', () => {
  it('always light the own character, by the sight the server told', () => {
    const layer = layerWith(person(1n, 100, 200, 0n, 0, false));
    expect(litCircles(layer)).toEqual([{ x: 100, y: 200, radius: 500 }]);
    expect(litCircles(layer, { x: 110, y: 200 })[0]?.x).toBe(110);
  });

  it('light nothing when the sight is not known', () => {
    const layer = layerWith(person(1n, 0, 0, 0n, 0, false));
    layer.sight = 0;
    expect(litCircles(layer)).toEqual([]);
  });

  it('add the circle of a group-mate only when the group shares its sight', () => {
    const layer = layerWith(
      person(1n, 0, 0, 7n, 0, true),
      person(2n, 3000, 0, 7n, 800, true),
      person(3n, 0, 3000, 7n, 800, false),
      person(4n, 0, -3000, 8n, 800, true),
    );
    expect(litCircles(layer).map((circle) => circle.x + ',' + circle.y)).toEqual(['0,0', '3000,0']);
  });

  it('add no circle for others when the player is in no group', () => {
    const layer = layerWith(person(1n, 0, 0, 0n, 0, false), person(2n, 5, 5, 0n, 800, true));
    expect(litCircles(layer)).toHaveLength(1);
  });

  it('say where a position is lit', () => {
    const layer = layerWith(person(1n, 0, 0, 0n, 0, false), person(2n, 400, 0, 0n, 0, false),
      person(3n, 900, 0, 0n, 0, false));
    const circles = litCircles(layer);
    expect(isLit(circles, { x: 500, y: 0 })).toBe(true);
    expect(isLit(circles, { x: 501, y: 0 })).toBe(false);
  });
});
