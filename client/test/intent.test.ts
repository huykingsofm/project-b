import { describe, expect, it } from 'vitest';
import { Intent } from '../src/app/intent.js';
import type { ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { WorldModel, ZoneLayerModel, type Entity } from '../src/world/model.js';

const TICK = 50;
// what the server tells in Welcome
const SETTINGS = { attackRange: 64, attackCooldownTicks: 16 };

function body(id: bigint, name: string, x: number, y: number): Entity {
  return {
    id, x, y, radius: 12, facing: 4, dead: false,
    character: { id: id + 100n, name, health: 100, maxHealth: 100 },
  };
}

// A world with the player (entity 1) at (100, 100) and another character (entity 2) at (400, 100);
// a click on the right of the screen is on the other character, any other click is on the ground
// at the point of the screen itself.
function started() {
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
  const intent = new Intent(
    world,
    { send: (message) => sent.push(message) },
    {
      characterAt: (x) => (x >= 1000 ? other : undefined),
      groundAt: (x, y) => ({ x, y }),
    },
    { path: (_from, to) => [to] },
    SETTINGS,
    TICK,
  );
  return { intent, sent, self, other, layer };
}

const kinds = (sent: ClientMessage[]) => sent.map((m) => m.body.case);

describe('Intent', () => {
  it('goes to the point that the right mouse presses on the ground', () => {
    const { intent, sent } = started();

    intent.rightClick(300, 250, 0);

    expect(sent[0]?.body).toMatchObject({ case: 'moveTo', value: { points: [{ x: 300, y: 250 }] } });
  });

  it('attacks at once a character in range that the right mouse presses, and plays the swing', () => {
    const { intent, sent, self, other } = started();
    other.x = 140;

    intent.rightClick(1000, 0, 5000);

    expect(sent[0]?.body).toMatchObject({ case: 'attack', value: { targetCharacterId: 102n } });
    expect(self.swungAt).toBe(5000);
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

    expect(kinds(sent)).toEqual(['moveTo', 'attack']);
    intent.update(350);
    expect(kinds(sent)).toEqual(['moveTo', 'attack']);
  });

  it('sends the destination again when the chased character has gone far', () => {
    const { intent, sent, other } = started();
    intent.rightClick(1000, 0, 0);

    other.x = 420;
    intent.update(50);
    expect(kinds(sent)).toEqual(['moveTo']);

    other.x = 460;
    intent.update(200);
    expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
  });

  it('ends the chase when the character is told to go somewhere else', () => {
    const { intent, sent, self } = started();
    intent.rightClick(1000, 0, 0);
    intent.rightClick(300, 300, 10);
    self.x = 380;

    intent.update(400);

    expect(kinds(sent)).toEqual(['moveTo', 'moveTo']);
  });

  it('aims the normal attack with A, shows its range, and attacks the character that is clicked', () => {
    const { intent, sent, other } = started();
    other.x = 140;

    intent.key('a', 0);
    expect(intent.aiming?.range).toBe(64);
    intent.leftClick(1000, 0, 10);

    expect(kinds(sent)).toEqual(['attack']);
    expect(intent.aiming).toBeUndefined();
  });

  it('does nothing when the click of an aimed attack is not on a character, or when nothing is aimed', () => {
    const { intent, sent } = started();

    intent.key('a', 0);
    intent.leftClick(10, 10, 5);
    intent.leftClick(1000, 0, 6);

    expect(sent).toEqual([]);
    expect(intent.aiming).toBeUndefined();
  });

  it('cancels the aim with Escape', () => {
    const { intent } = started();

    intent.key('a', 0);
    intent.key('escape', 1);

    expect(intent.aiming).toBeUndefined();
  });

  it('goes on its cooldown when the server says the attack began it, and not before', () => {
    const { intent, sent, other, layer } = started();
    other.x = 140;

    intent.rightClick(1000, 0, 0);
    // no word of the server yet: nothing is on cooldown, and a second click attacks again
    intent.update(10);
    intent.rightClick(1000, 0, 20);
    expect(kinds(sent)).toEqual(['attack', 'attack']);

    layer.ownAttack = { count: 1, at: 100, hit: true, cooldown: true };
    intent.update(110);
    intent.rightClick(1000, 0, 100 + SETTINGS.attackCooldownTicks * TICK - 1);
    expect(kinds(sent)).toEqual(['attack', 'attack']);
    intent.rightClick(1000, 0, 100 + SETTINGS.attackCooldownTicks * TICK);
    expect(kinds(sent)).toEqual(['attack', 'attack', 'attack']);
  });

  it('does not go on cooldown for a miss', () => {
    const { intent, sent, other, layer } = started();
    other.x = 140;
    intent.rightClick(1000, 0, 0);

    layer.ownAttack = { count: 1, at: 100, hit: false, cooldown: false };
    intent.update(110);
    intent.rightClick(1000, 0, 120);

    expect(kinds(sent)).toEqual(['attack', 'attack']);
  });
});
