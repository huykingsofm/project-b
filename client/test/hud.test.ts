import { describe, expect, it } from 'vitest';
import { EnemyMemory } from '../src/world/enemyMemory.js';
import { ZoneLayerModel, type Entity } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';
import { relationOf } from '../src/world/relation.js';
import { arrowAngle, MAP_RECT, minimapPoint } from '../src/ui/minimapProjection.js';

function person(id: bigint, x: number, y: number, groupId = 0n, species = 0): Entity {
  return {
    id, x, y, radius: 12, facing: 0, dead: false,
    character: {
      id: id + 100n, name: `c${id}`, health: 10, energy: 0, stamina: 0, running: false, progress: aProgress(),
      stats: aStats({ maxHealth: 10, walkSpeedPerSecond: 60, physicalAttack: 1, physicalDefense: 1 }),
      species, formId: 0, groupId, sharesSight: false, weaponItemId: 0, lookId: 1, majorRealm: 0, skills: [],
    },
  };
}

function layerOf(sight: number, ...entities: Entity[]): ZoneLayerModel {
  const layer = new ZoneLayerModel();
  layer.viewerEntityId = 1n;
  layer.viewerCharacterId = 101n;
  layer.sight = sight;
  for (const entity of entities) layer.entities.set(entity.id, entity);
  return layer;
}

describe('relationOf', () => {
  const self = person(1n, 0, 0, 5n);

  it('tells itself, an ally of the same group, a monster, and the enemies', () => {
    expect(relationOf(self, self)).toBe('self');
    expect(relationOf(self, person(2n, 0, 0, 5n))).toBe('ally');
    expect(relationOf(self, person(3n, 0, 0, 6n))).toBe('enemy');
    expect(relationOf(self, person(4n, 0, 0, 0n))).toBe('enemy');
    expect(relationOf(self, person(5n, 0, 0, 5n, 1))).toBe('monster');
  });

  it('makes nobody the ally of a character that is in no group, not even one in no group', () => {
    const alone = person(1n, 0, 0, 0n);
    expect(relationOf(alone, person(2n, 0, 0, 0n))).toBe('enemy');
  });

  it('tells nothing of an entity that is not a character', () => {
    const item: Entity = { id: 9n, x: 0, y: 0, radius: 0, facing: 0, dead: false };
    expect(relationOf(self, item)).toBeUndefined();
  });
});

describe('EnemyMemory', () => {
  const places = (memory: EnemyMemory) => [...memory.places()];

  it('keeps where an enemy was last seen once it is out of sight, and not an ally or a monster', () => {
    const memory = new EnemyMemory();
    const self = person(1n, 0, 0, 5n);
    const enemy = person(2n, 500, 600, 6n);
    const ally = person(3n, 100, 100, 5n);
    const rabbit = person(4n, 200, 200, 0n, 1);
    const layer = layerOf(300, self, enemy, ally, rabbit);
    memory.update(layer);
    expect(places(memory)).toEqual([]);

    enemy.x = 520; // it moved and was seen there for the last time
    memory.update(layer);
    layer.entities.delete(2n);
    layer.entities.delete(3n);
    layer.entities.delete(4n);
    memory.update(layer);
    expect(places(memory)).toEqual([{ x: 520, y: 600 }]);
  });

  it('forgets the place when the enemy is seen again, or when the character comes to look and finds nobody', () => {
    const memory = new EnemyMemory();
    const self = person(1n, 0, 0);
    const enemy = person(2n, 1000, 0);
    const layer = layerOf(300, self, enemy);
    memory.update(layer);
    layer.entities.delete(2n);
    memory.update(layer);
    expect(places(memory)).toHaveLength(1);

    layer.entities.set(2n, enemy);
    memory.update(layer);
    expect(places(memory)).toEqual([]);

    layer.entities.delete(2n);
    memory.update(layer);
    expect(places(memory)).toHaveLength(1);
    self.x = 800; // within 300 units of the place: nobody there
    memory.update(layer);
    expect(places(memory)).toEqual([]);
  });

  it('forgets everything when the player is in another zonelayer', () => {
    const memory = new EnemyMemory();
    const layer = layerOf(300, person(1n, 0, 0), person(2n, 1000, 0));
    memory.update(layer);
    layer.entities.delete(2n);
    memory.update(layer);
    expect(places(memory)).toHaveLength(1);
    memory.update(layerOf(300, person(1n, 0, 0)));
    expect(places(memory)).toEqual([]);
  });
});

describe('the minimap projection', () => {
  const world = { width: 6400, height: 6400 };

  it('puts the corners and the middle of the world in the rectangle of the map', () => {
    expect(minimapPoint(world, { x: 0, y: 0 })).toEqual({ x: MAP_RECT.x, y: MAP_RECT.y });
    const far = minimapPoint(world, { x: 6400, y: 6400 });
    expect(far.x).toBe(MAP_RECT.x + MAP_RECT.width);
    expect(far.y).toBe(MAP_RECT.y + MAP_RECT.height);
    expect(minimapPoint(world, { x: 3200, y: 3200 }).x).toBe(MAP_RECT.x + MAP_RECT.width / 2);
  });

  it('turns the arrow clockwise from the north by the facing, which has 0 east', () => {
    expect(arrowAngle(12)).toBeCloseTo(0); // facing north
    expect(arrowAngle(0)).toBeCloseTo(Math.PI / 2); // east
    expect(arrowAngle(4)).toBeCloseTo(Math.PI); // south
    expect(arrowAngle(8)).toBeCloseTo((3 * Math.PI) / 2); // west
  });
});
