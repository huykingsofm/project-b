import { describe, expect, it } from 'vitest';
import { Intent } from '../src/app/intent.js';
import { Mover } from '../src/app/mover.js';
import { KeyBindings } from '../src/game/keyBindings.js';
import { DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND } from '../src/skills/activities.js';
import type { ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { NORMAL_ATTACK_SKILL_ID, WorldModel, ZoneLayerModel, type Entity } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';
import { EMPTY_CULTIVATION } from './cultivationFixture.js';

const TICK = 50;
// the cooldown of the normal attack that the character of the tests owns, in milliseconds
const ATTACK_COOLDOWN_MS = 800;

// what the server tells in Welcome, with the numbers of the skills
const SETTINGS = {
  cellUnit: 16, speedDeltas: new Map<number, number>(), pickupRadius: 128, maxMovePoints: 512,
  maxTextBytes: 200 as number | undefined,
  cultivation: EMPTY_CULTIVATION,
  configNumbers: new Map<string, number>([
    ['skills.normal_attack.min_range_units', 64], ['skills.normal_attack.cooldown_milliseconds', ATTACK_COOLDOWN_MS],
    ['skills.dragon_flight.range_units', 400], ['skills.dragon_flight.max_range_units', 665],
    ['skills.dragon_flight.charge_milliseconds', 2000], ['skills.dragon_flight.hold_milliseconds', 3000],
    ['skills.dragon_flight.start_units', 42], ['skills.dragon_flight.speed_per_second', 406],
    ['skills.dragon_flight.radius_units', 42], ['skills.dragon_flight.cooldown_milliseconds', 3000],
    ['skills.dragon_flight.charge_move_speed_percent', 50],
  ]),
};

// SWORD is a weapon of the tests whose property adds 16 units to the reach of the normal attack.
const SWORD = 11;

// rangeOfAim is how far the skill that is aimed reaches at the time, none when none is aimed.
function rangeOfAim(intent: Intent, now = 0): number | undefined {
  const aimed = intent.aiming;
  return aimed?.client.rangeUnits(aimed.caster, undefined, now);
}

function body(id: bigint, name: string, x: number, y: number): Entity {
  return {
    id, x, y, radius: 12, facing: 4, dead: false,
    character: {
      id: id + 100n, name, health: 100, energy: 0, stamina: 0, running: false, progress: aProgress(), stats: aStats({ maxHealth: 100, walkSpeedPerSecond: 60 }),
      species: 0, formId: 0, groupId: 0n, sharesSight: false, weaponItemId: 0, lookId: 1, majorRealm: 0,
      skills: [{ skillId: 1 }],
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
  // refused is the kinds of the activities that refused what the player did, as the player is told
  const refused: number[] = [];
  const refusals = { refused: (kind: number) => refused.push(kind) };
  // mouse is the place of the ground that the mouse is on
  const mouse = { x: 300, y: 100 };
  const intent = new Intent(
    world,
    sender,
    {
      characterAt: (x) => (x >= 1000 ? other : undefined),
      groundAt: (x, y) => ({ x, y }),
      pointedGround: () => ({ ...mouse }),
      itemAt: (x) => (x >= 500 && x < 1000 ? layer.entities.get(ITEM_ID) : undefined),
      drawnSelf: () => undefined,
    },
    new Mover(sender, { path: (_from, to) => [to] }, TICK, undefined, refusals),
    SETTINGS,
    keys,
    { markMove: (ground) => marked.push(ground) },
    undefined,
    refusals,
  );
  return { intent, sent, self, other, layer, marked, refused, world, mouse };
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
    self.motion = { points: [{ x: 100, y: 100 }, { x: 102, y: 100 }], startedAt: 190, tick: 0, facing: 0 }; // it walks
    intent.update(200);
    expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
  });

  it('ends the chase when the character is told to go somewhere else', () => {
    const { intent, sent, self } = started();
    intent.rightClick(1000, 0, 0);
    intent.rightClick(300, 300, 10);
    self.x = 380;
    self.motion = { points: [{ x: 378, y: 100 }, { x: 380, y: 100 }], startedAt: 390, tick: 0, facing: 0 }; // it walks

    intent.update(400);

    expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
  });

  it('aims the normal attack with A, shows its range, and attacks the character that is clicked', () => {
    const { intent, sent, other } = started();
    other.x = 140;

    intent.key('a', 0);
    expect(rangeOfAim(intent)).toBe(64);
    intent.leftClick(1000, 0, 10);

    expect(kinds(sent)).toEqual(['castSkill']);
    expect(intent.aiming).toBeUndefined();
  });

  it('reaches as far as the least range of the normal attack and the range of the weapon worn', () => {
    const { intent, sent, self, other, world } = started();
    world.content.set([{
      kind: 'item', number: SWORD, name: 'sword',
      properties: [{ name: 'attack_range', value: { kind: 'quantity', amount: 16, unit: 'units' }, shown: true }],
    }]);
    self.character!.weaponItemId = SWORD;
    other.x = 170; // 58 units from the body of the target: within 64 + 16 less the margin of 16, and an attack is sent at once

    intent.key('a', 0);
    expect(rangeOfAim(intent)).toBe(80);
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
      self.motion = { points: [{ x: self.x, y: self.y }, { x, y }], startedAt: at, tick: 0, facing: 0 };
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
  describe('a skill that cannot be used now', () => {
    it('is inactive while it cools down, and its key does not aim it', () => {
      const { intent, layer } = started();
      layer.own.skillCooldowns.set(NORMAL_ATTACK_SKILL_ID, { readyAt: 5000, milliseconds: ATTACK_COOLDOWN_MS });
      intent.update(0);

      expect(intent.skillInactive(NORMAL_ATTACK_SKILL_ID, 0)).toBe(true);
      intent.key('a', 0);

      expect(intent.aiming).toBeUndefined();
      expect(intent.skillInactive(NORMAL_ATTACK_SKILL_ID, 6000)).toBe(false);
      intent.key('a', 6000);
      expect(intent.aiming?.detail.skillId).toBe(NORMAL_ATTACK_SKILL_ID);
    });

    it('is inactive while an activity of the character refuses it', () => {
      const { intent, self } = started();
      // a charge that runs is busy: it refuses the other skills
      self.activities = [{ number: 1n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, startedAt: 0, predictedSeq: 0 }];

      expect(intent.skillInactive(NORMAL_ATTACK_SKILL_ID, 0)).toBe(true);
      intent.key('a', 0);

      expect(intent.aiming).toBeUndefined();
    });

    it('is inactive for a skill that is not owned: nothing is dimmed', () => {
      const { intent } = started();

      expect(intent.skillInactive(6, 0)).toBe(false);
    });
  });

  describe('a skill that is held', () => {
    function withDragonFlight(keys = new KeyBindings()) {
      const world = started(keys);
      world.layer.own.skillSlots = [{ inventoryItemId: 0n, skill: undefined }, { inventoryItemId: 8n, skill: { skillId: 3 } }];
      return world;
    }

    it('starts to charge toward the mouse when the key of its slot goes down, and grows its range', () => {
      const { intent, sent, self } = withDragonFlight();
      intent.key('q', 0);
      expect(sent).toHaveLength(0);

      intent.key('w', 100);

      expect(sent.at(-1)?.body).toMatchObject({
        case: 'castSkill', value: { skillId: 3, target: { case: 'targetPoint', value: { x: 300, y: 100 } } },
      });
      expect(self.activities).toEqual([{
        number: 0n, kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, startedAt: 100, endsAt: 3100, predictedSeq: 1,
      }]);
      expect(intent.skillCooldownOf(3)).toBeUndefined();
      const held = intent.aiming;
      expect(held?.client.rangeUnits(held.caster, self.activities, 1100)).toBe(532);
    });

    it('shows no range again when its charge ran out while the key is still down, and sends nothing at the key up', () => {
      const { intent, sent, self } = withDragonFlight();
      intent.key('w', 100);
      expect(intent.aiming?.detail.skillId).toBe(3);
      // the server broke the charge: the hold ran out
      self.activities = [];

      intent.update(3200);

      expect(intent.aiming).toBeUndefined();
      intent.keyUp('w', 3300);
      expect(kinds(sent)).toEqual(['castSkill']);
    });

    it('lets the dragons go toward the mouse when the key comes up, and starts the cooldown then', () => {
      const { intent, sent, mouse } = withDragonFlight();
      intent.key('w', 100);
      mouse.x = 100;
      mouse.y = 500;

      intent.keyUp('w', 1100);

      expect(sent).toHaveLength(2);
      expect(sent.at(-1)?.body).toMatchObject({
        case: 'castSkill', value: { skillId: 3, target: { case: 'targetPoint', value: { x: 100, y: 500 } } },
      });
      expect(intent.skillCooldownOf(3)?.readyAt).toBe(4100);
      expect(intent.aiming).toBeUndefined();
    });

    it('lets the dragons go at a left click, and not again when the key comes up', () => {
      const { intent, sent } = withDragonFlight();
      intent.key('w', 100);

      intent.leftClick(0, 0, 600);
      intent.keyUp('w', 700);

      expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);
    });

    it('sends nothing when the key comes up after a walk or its time broke the charge', () => {
      const { intent, sent, self } = withDragonFlight();
      intent.key('w', 100);
      self.activities = [];

      intent.keyUp('w', 3200);

      expect(kinds(sent)).toEqual(['castSkill']);
    });

    it('keeps the walk going when it is pressed, and keeps itself held when a walk is ordered', () => {
      const { intent, sent } = withDragonFlight();
      intent.rightClick(300, 250, 0);
      expect(kinds(sent)).toEqual(['moveTo']);

      intent.key('w', 100);
      expect(intent.aiming?.detail.skillId).toBe(3);
      intent.rightClick(400, 250, 200);
      intent.keyUp('w', 300);

      // the cast did not forget the walk (the mover would send it again), the new walk did not let
      // the charge go, and the key up let the dragons go
      expect(kinds(sent)).toEqual(['moveTo', 'castSkill', 'moveTo', 'castSkill']);
    });

    it('goes to a character that is clicked while it charges, keeps the charge, and attacks when the charge ends', () => {
      const { intent, sent, self } = withDragonFlight();
      intent.key('w', 100);
      expect(kinds(sent)).toEqual(['castSkill']);

      intent.rightClick(1000, 0, 200);
      expect(kinds(sent)).toEqual(['castSkill', 'moveTo']);
      expect(intent.aiming?.detail.skillId).toBe(3);
      const to = (sent[1]?.body.value as { points: Array<{ x: number; y: number }> }).points[0] ?? { x: 0, y: 0 };
      self.x = to.x; // the character is in reach, and still charges: nothing is sent
      intent.update(300);
      expect(kinds(sent)).toEqual(['castSkill', 'moveTo']);

      self.activities = []; // the charge ended
      intent.update(400);
      expect(kinds(sent)).toEqual(['castSkill', 'moveTo', 'castSkill']);
      expect(sent.at(-1)?.body).toMatchObject({ case: 'castSkill', value: { skillId: 1 } });
    });

    it('is cast by the key that the player set for its slot, and not by the old one', () => {
      const keys = new KeyBindings();
      keys.bind({ row: 'skill', index: 1 }, 'z');
      const { intent, sent } = withDragonFlight(keys);

      intent.key('w', 0);
      expect(sent).toHaveLength(0);
      intent.key('z', 0);
      expect(kinds(sent)).toEqual(['castSkill']);
    });

    it('waits for its cooldown before a new charge', () => {
      const { intent, sent } = withDragonFlight();
      intent.key('w', 0);
      intent.keyUp('w', 500);
      intent.key('w', 1000);

      expect(kinds(sent)).toEqual(['castSkill', 'castSkill']);
      intent.keyUp('w', 1100);
      intent.key('w', 3600);
      expect(kinds(sent)).toEqual(['castSkill', 'castSkill', 'castSkill']);
    });
  });
});
