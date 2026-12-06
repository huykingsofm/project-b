import { describe, expect, it } from 'vitest';
import { Intent } from '../src/app/intent.js';
import { Mover } from '../src/app/mover.js';
import { KeyBindings } from '../src/game/keyBindings.js';
import type { ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { NORMAL_ATTACK_SKILL_ID, WorldModel, ZoneLayerModel, type Entity } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';

const TICK = 50;
// the cooldown of the normal attack that the character of the tests owns, in milliseconds
const ATTACK_COOLDOWN_MS = 800;

// what the server tells in Welcome
const SETTINGS = {
  cellUnit: 16, speedDeltas: new Map<number, number>(), pickupRadius: 128, maxMovePoints: 512,
  maxTextBytes: 200 as number | undefined,
};

function body(id: bigint, name: string, x: number, y: number): Entity {
  return {
    id, x, y, radius: 12, facing: 4, dead: false,
    character: {
      id: id + 100n, name, health: 100, energy: 0, progress: aProgress(), stats: aStats({ maxHealth: 100, speedPerSecond: 60 }),
      species: 0, groupId: 0n, sharesSight: false, weaponItemId: 0, lookId: 1, majorRealm: 0,
      skills: [{ skillId: 1, rangeUnits: 64, cooldownMilliseconds: 800, castable: true, projectileStartUnits: 0, projectileSpeedPerSecond: 0 }],
    },
  };
}

// A world with the player (entity 1) at (100, 100) and another character (entity 2) at (400, 100);
// a click on the right of the screen is on the other character, any other click is on the ground
// at the point of the screen itself.
function started(keys = new KeyBindings()) {
  const world = new WorldModel();
  const layer = new ZoneLayerModel();
  layer.viewerCharacterId = 101n;
  layer.viewerEntityId = 1n;
  const self = body(1n, 'An', 100, 100);
  const other = body(2n, 'Binh', 400, 100);
  layer.entities.set(1n, self);
  layer.entities.set(2n, other);
  world.zoneLayers.set(1n, layer);
  const sent: ClientMessage[] = [];
  const marked: Array<{ x: number; y: number }> = [];
  const sender = { send: (message: ClientMessage) => sent.push(message) };
  const intent = new Intent(
    world,
    sender,
    {
      characterAt: (x) => (x >= 1000 ? other : undefined),
      groundAt: (x, y) => ({ x, y }),
      itemAt: (x) => (x >= 500 && x < 1000 ? layer.entities.get(ITEM_ID) : undefined),
      drawnSelf: () => undefined,
    },
    new Mover(sender, { path: (_from, to) => [to] }, TICK),
    SETTINGS,
    keys,
    { markMove: (ground) => marked.push(ground) },
  );
  return { intent, sent, self, other, layer, marked };
}

const kinds = (sent: ClientMessage[]) => sent.map((m) => m.body.case);

// ITEM_ID is the entity of the item that the tests put on the ground; a click from 500 to 999 on the
// screen is on it.
const ITEM_ID = 3n;
const PILL = 7;

function putItem(layer: ZoneLayerModel, x: number, y: number): void {
  layer.entities.set(ITEM_ID, { id: ITEM_ID, x, y, radius: 8, facing: 0, dead: false, item: { itemId: PILL, count: 1 } });
}

describe('Intent', () => {
  it('goes to the point that the right mouse presses on the ground', () => {
    const { intent, sent } = started();

    intent.rightClick(300, 250, 0);

    expect(sent[0]?.body).toMatchObject({ case: 'moveTo', value: { points: [{ x: 300, y: 250 }] } });
  });

  it('marks the place that the right mouse sends the character to, and no place when it attacks', () => {
    const { intent, marked } = started();
    intent.rightClick(300.4, 200.6, 0);
    expect(marked).toEqual([{ x: 300, y: 201 }]);
    intent.rightClick(1000, 100, 10);
    expect(marked).toHaveLength(1);
  });

  it('attacks at once a character in range that the right mouse presses, and plays the swing', () => {
    const { intent, sent, self, other } = started();
    other.x = 140;

    intent.rightClick(1000, 0, 5000);

    expect(sent[0]?.body).toMatchObject({
      case: 'castSkill',
      value: { skillId: 1, target: { case: 'targetCharacterId', value: 102n } },
    });
    expect(self.swing?.at).toBe(5000);
    expect(self.facing).toBe(0);
  });

  it('goes to the nearest point in range of a character out of range, and attacks when it is there', () => {
    const { intent, sent, self } = started();

    intent.rightClick(1000, 0, 0);

    expect(kinds(sent)).toEqual(['moveTo']);
    const to = (sent[0]?.body.value as { points: Array<{ x: number; y: number }> }).points[0] ?? { x: 0, y: 0 };
    expect(to.x).toBeGreaterThan(self.x);
    expect(to.x).toBeLessThan(400);
    self.x = to.x; // the server brought the character there
    intent.update(300);

    expect(kinds(sent)).toEqual(['moveTo', 'castSkill']);
    intent.update(350);
    expect(kinds(sent)).toEqual(['moveTo', 'castSkill']);
  });

  it('sends the destination again when the chased character has gone far', () => {
    const { intent, sent, self, other } = started();
    intent.rightClick(1000, 0, 0);

    other.x = 420;
    intent.update(50);
    expect(kinds(sent)).toEqual(['moveTo']);

    other.x = 460;
    self.motion = { points: [{ x: 100, y: 100 }, { x: 102, y: 100 }], startedAt: 190 }; // it walks
    intent.update(200);
    expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
  });

  it('ends the chase when the character is told to go somewhere else', () => {
    const { intent, sent, self } = started();
    intent.rightClick(1000, 0, 0);
    intent.rightClick(300, 300, 10);
    self.x = 380;
    self.motion = { points: [{ x: 378, y: 100 }, { x: 380, y: 100 }], startedAt: 390 }; // it walks

    intent.update(400);

    expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
  });

  it('aims the normal attack with A, shows its range, and attacks the character that is clicked', () => {
    const { intent, sent, other } = started();
    other.x = 140;

    intent.key('a', 0);
    expect(intent.aiming?.detail.rangeUnits).toBe(64);
    intent.leftClick(1000, 0, 10);

    expect(kinds(sent)).toEqual(['castSkill']);
    expect(intent.aiming).toBeUndefined();
  });

  it('aims and reaches as far as the normal attack of the character, whatever it is', () => {
    const { intent, sent, self, other } = started();
    self.character!.skills = [{ skillId: 1, rangeUnits: 48, cooldownMilliseconds: 800, castable: true, projectileStartUnits: 0, projectileSpeedPerSecond: 0 }];
    other.x = 150; // 38 units from the body of the target: within 48, and an attack is sent at once

    intent.key('a', 0);
    expect(intent.aiming?.detail.rangeUnits).toBe(48);
    intent.leftClick(1000, 0, 10);

    expect(kinds(sent)).toEqual(['castSkill']);
  });

  it('cannot aim or send the normal attack when the character does not own it', () => {
    const { intent, sent, self, other } = started();
    self.character!.skills = [];
    other.x = 140;

    intent.key('a', 0);
    intent.rightClick(1000, 0, 10);

    expect(intent.aiming).toBeUndefined();
    expect(sent).toEqual([]);
  });

  it('does nothing when the click of an aimed attack is not on a character, or when nothing is aimed', () => {
    const { intent, sent } = started();

    intent.key('a', 0);
    intent.leftClick(10, 10, 5);
    intent.leftClick(1000, 0, 6);

    expect(sent).toEqual([]);
    expect(intent.aiming).toBeUndefined();
  });

  it('cancels the aim with the right mouse', () => {
    const { intent } = started();

    intent.key('a', 0);
    intent.rightClick(10, 10, 1);

    expect(intent.aiming).toBeUndefined();
  });

  it('goes on its cooldown when it attacks, and on the one the server tells when it tells one', () => {
    const { intent, sent, other, layer } = started();
    other.x = 140;

    intent.rightClick(1000, 0, 0);
    intent.rightClick(1000, 0, 20);
    expect(kinds(sent)).toEqual(['castSkill']);

    layer.own.skillCooldowns.set(NORMAL_ATTACK_SKILL_ID, { readyAt: 100 + ATTACK_COOLDOWN_MS, milliseconds: ATTACK_COOLDOWN_MS });
    intent.update(110);
    intent.rightClick(1000, 0, 100 + ATTACK_COOLDOWN_MS - 1);
    expect(kinds(sent)).toEqual(['castSkill']);
    intent.rightClick(1000, 0, 100 + ATTACK_COOLDOWN_MS);
    expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);
  });

  it('attacks again each time the attack is ready, until the target dies', () => {
    const { intent, sent, other } = started();
    other.x = 140;

    intent.rightClick(1000, 0, 0);
    intent.update(ATTACK_COOLDOWN_MS - 1);
    expect(kinds(sent)).toEqual(['castSkill']);
    intent.update(ATTACK_COOLDOWN_MS);
    expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);

    other.dead = true;
    intent.update(3 * ATTACK_COOLDOWN_MS);
    expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);
  });

  it('stops attacking again when another order comes', () => {
    const { intent, sent, other } = started();
    other.x = 140;
    intent.rightClick(1000, 0, 0);
    intent.rightClick(300, 300, 10);
    intent.update(3 * ATTACK_COOLDOWN_MS);

    expect(kinds(sent).filter((kind) => kind === 'castSkill')).toEqual(['castSkill']);
  });

  it('does not go on cooldown for a miss', () => {
    const { intent, sent, other, layer } = started();
    other.x = 140;
    intent.rightClick(1000, 0, 0);

    layer.ownAttack = { count: 1, at: 100, hit: false };
    intent.update(110);
    intent.rightClick(1000, 0, 120);

    expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);
  });

  describe('a character that stops before its destination', () => {
    // the server told a step at the time, and the character is where the step ended
    const stepsTo = (self: Entity, x: number, y: number, at: number): void => {
      self.motion = { points: [{ x: self.x, y: self.y }, { x, y }], startedAt: at };
      self.x = x;
      self.y = y;
    };

    it('is sent again to the same place from where the server last said it was', () => {
      const { intent, sent, self } = started();
      intent.rightClick(300, 250, 0);
      stepsTo(self, 160, 120, 60);

      intent.update(100); // 40 ms after the step, a tick is 50
      expect(kinds(sent)).toEqual(['moveTo']);
      intent.update(60 + 4 * TICK + 10 + 1); // quiet for four ticks and the 10 ms that the first step took

      expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
      expect(sent[1]?.body).toMatchObject({ case: 'moveTo', value: { points: [{ x: 300, y: 250 }] } });
    });

    it('is not sent again while it walks, nor when it has arrived', () => {
      const { intent, sent, self } = started();
      intent.rightClick(300, 250, 0);
      for (let at = 50; at <= 1000; at += 50) {
        stepsTo(self, self.x + 2, self.y + 1, at);
        intent.update(at + 10);
      }
      stepsTo(self, 300, 250, 1050);
      intent.update(5000);

      expect(kinds(sent)).toEqual(['moveTo']);
    });

    it('waits as long as the connection takes to answer, which it learns from its first step', () => {
      const { intent, sent, self } = started();
      intent.rightClick(300, 250, 0);
      stepsTo(self, 160, 120, 450); // the first step came 450 ms after the command: the connection is slow
      intent.update(460);

      intent.update(450 + 4 * TICK + 1);
      expect(kinds(sent)).toEqual(['moveTo']);
      intent.update(450 + 4 * TICK + 400 + 1);
      expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
    });

    it('is given up when it is still where it was the last time it was sent again', () => {
      const { intent, sent, self } = started();
      intent.rightClick(300, 250, 0);
      stepsTo(self, 160, 120, 60);
      intent.update(1000);
      intent.update(2000); // sent again at 1000, and it has not moved since

      expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
      intent.update(3000);
      expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
    });

    it('waits for the answer to a way that it sent again before it gives the course up', () => {
      const { intent, sent, self } = started();
      intent.rightClick(300, 250, 0);
      stepsTo(self, 160, 120, 60);
      intent.update(1000); // sent again at 1000: the quiet limit is 4 ticks and the 10 ms of the first step

      intent.update(1000 + 4 * TICK + 10 + 1); // as long as the limit: the answer may be on its way
      intent.update(1000 + 2 * (4 * TICK + 10) - 1);
      expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);

      intent.update(1000 + 2 * (4 * TICK + 10) + 1); // twice as long: it is still where it was, so it is given up
      intent.update(5000);
      expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
    });

    it('is sent again when it moved after the way was sent again and stopped somewhere else', () => {
      const { intent, sent, self } = started();
      intent.rightClick(300, 250, 0);
      stepsTo(self, 160, 120, 60);
      intent.update(1000);
      stepsTo(self, 200, 150, 1100);
      intent.update(1100 + 4 * TICK + 50 + 1); // the longest first step took 50 ms by now

      expect(kinds(sent)).toEqual(['moveTo', 'moveTo', 'moveTo']);
    });

    it('is not sent again after an attack, which is another order', () => {
      const { intent, sent, self, other } = started();
      intent.rightClick(300, 250, 0);
      other.x = 170;
      stepsTo(self, 160, 120, 60);
      intent.rightClick(1000, 0, 70); // the other character is in range
      intent.update(5000);

      expect(kinds(sent).filter((kind) => kind === 'moveTo')).toEqual(['moveTo']);
    });
  });
  it('picks up at once an item in reach that the right mouse presses, and walks to one out of reach first', () => {
    const { intent, sent, layer, self } = started();
    putItem(layer, 200, 100);
    intent.rightClick(600, 0, 0);
    expect(sent.at(-1)?.body).toMatchObject({ case: 'pickUp', value: { itemEntityId: ITEM_ID } });

    putItem(layer, 600, 100);
    intent.rightClick(600, 0, 10);
    expect(kinds(sent).at(-1)).toBe('moveTo');
    intent.update(20);
    expect(kinds(sent).at(-1)).toBe('moveTo');

    self.x = 500;
    intent.update(30);
    expect(sent.at(-1)?.body).toMatchObject({ case: 'pickUp', value: { itemEntityId: ITEM_ID } });
  });

  it('picks up with F the item nearest to the character, and nothing when none is near', () => {
    const { intent, sent, layer } = started();
    intent.key('f', 0);
    expect(sent).toHaveLength(0);

    putItem(layer, 150, 120);
    intent.key('f', 10);
    expect(sent.at(-1)?.body).toMatchObject({ case: 'pickUp', value: { itemEntityId: ITEM_ID } });
  });

  it('uses with a key of 1 to 6 the first stack of the kind that the slot names, once it is ready', () => {
    const { intent, sent, layer } = started();
    layer.own.inventory = [{ inventoryItemId: 0n, itemId: 0, count: 0 }, { inventoryItemId: 9n, itemId: PILL, count: 2 }];
    layer.own.usableItemSlots = [0, PILL];
    layer.own.itemCooldowns.set(PILL, { readyAt: 100, milliseconds: 100 });

    intent.key('1', 200);
    intent.key('2', 50);
    expect(sent).toHaveLength(0);
    intent.key('2', 100);
    expect(sent.at(-1)?.body).toMatchObject({ case: 'useItem', value: { inventoryItemId: 9n } });
  });
  describe('a skill cast at a point', () => {
    const DRAGON_FLIGHT = {
      skillId: 3, rangeUnits: 443, cooldownMilliseconds: 3000, castable: true,
      projectileStartUnits: 42, projectileSpeedPerSecond: 406,
    };

    function withDragonFlight(keys = new KeyBindings()) {
      const world = started(keys);
      world.layer.own.skillSlots = [{ inventoryItemId: 0n, skill: undefined }, { inventoryItemId: 8n, skill: DRAGON_FLIGHT }];
      return world;
    }

    it('is aimed by the key of its slot and cast at the point that the left mouse presses', () => {
      const { intent, sent } = withDragonFlight();
      intent.key('q', 0);
      expect(intent.aiming).toBeUndefined();

      intent.key('w', 0);
      expect(intent.aiming?.detail.rangeUnits).toBe(443);
      intent.leftClick(300.4, 99.6, 10);

      expect(sent.at(-1)?.body).toMatchObject({
        case: 'castSkill',
        value: { skillId: 3, target: { case: 'targetPoint', value: { x: 300, y: 100 } } },
      });
      expect(intent.aiming).toBeUndefined();
    });

    it('is aimed by the key that the player set for its slot, and not by the old one', () => {
      const keys = new KeyBindings();
      keys.bind({ row: 'skill', index: 1 }, 'z');
      const { intent } = withDragonFlight(keys);

      intent.key('w', 0);
      expect(intent.aiming).toBeUndefined();
      intent.key('z', 0);
      expect(intent.aiming?.detail.rangeUnits).toBe(443);
    });

    it('is not aimed by any key while its slot has none', () => {
      const keys = new KeyBindings();
      keys.clear({ row: 'skill', index: 1 });
      const { intent } = withDragonFlight(keys);

      intent.key('w', 0);
      intent.key('', 0);

      expect(intent.aiming).toBeUndefined();
    });

    it('waits for its cooldown, which a cast that the server says made nothing did not start', () => {
      const { intent, sent, layer } = withDragonFlight();
      intent.key('w', 0);
      intent.leftClick(300, 100, 10);
      intent.key('w', 20);
      intent.leftClick(300, 100, 30);
      expect(kinds(sent)).toEqual(['castSkill']);
      expect(intent.skillCooldownOf(3)?.readyAt).toBe(3010);

      layer.resolved.push({ seq: 1, tick: 5, entityIds: [] });
      layer.resolvedCount++;
      intent.update(40);
      expect(intent.skillCooldownOf(3)).toBeUndefined();
      intent.key('w', 50);
      intent.leftClick(300, 100, 60);
      expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);
    });
  });
});
