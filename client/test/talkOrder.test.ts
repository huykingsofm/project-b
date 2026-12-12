import { describe, expect, it } from 'vitest';
import { nearTownsfolk, TALK_LEAVE_UNITS, TALK_REACH_UNITS, TalkOrder } from '../src/app/talkOrder.js';
import { SPECIES_TOWNSFOLK, type Entity } from '../src/world/model.js';
import { aProgress, aStats } from './stats.js';

function body(id: bigint, name: string, x: number, species: number): Entity {
  return {
    id, x, y: 100, radius: 12, facing: 4, dead: false,
    character: {
      id: id + 100n, name, health: 1, energy: 0, stamina: 0, running: false, progress: aProgress(),
      stats: aStats({ maxHealth: 1, walkSpeedPerSecond: 60 }), species, formId: 0, groupId: 0n,
      sharesSight: false, weaponItemId: 0, lookId: 1, majorRealm: 0, skills: [],
    },
  };
}

describe('TalkOrder', () => {
  const self = body(1n, 'An', 100, 0);
  const ferryChief = body(2n, 'ferry_chief', 400, SPECIES_TOWNSFOLK);

  it('walks to the townsfolk until it is near enough, and then opens what it says', () => {
    const talks: Array<[bigint, string]> = [];
    const order = new TalkOrder(2n, { talkTo: (id, role) => talks.push([id, role]) });

    expect(order.inReach(self, ferryChief)).toBe(false);
    const stop = order.approach(self, ferryChief);
    expect(order.inReach({ ...self, ...stop }, ferryChief)).toBe(true);
    expect(400 - ferryChief.radius - stop.x).toBeLessThanOrEqual(TALK_REACH_UNITS);

    // the talk is once: the order ends with it
    expect(order.act(self, ferryChief)).toBe(false);
    expect(talks).toEqual([[2n, 'ferry_chief']]);
  });

  it('is only for a townsfolk', () => {
    const order = new TalkOrder(2n, { talkTo: () => {} });
    expect(order.stillTarget(ferryChief)).toBe(true);
    expect(order.stillTarget(body(3n, 'Binh', 400, 0))).toBe(false);
  });
});

describe('nearTownsfolk', () => {
  const self = body(1n, 'An', 100, 0);

  it('keeps a talk while the character stands near the townsfolk, and ends it when it walks away or the townsfolk is gone', () => {
    const near = body(2n, 'ferry_chief', 100 + TALK_LEAVE_UNITS, SPECIES_TOWNSFOLK);
    const far = body(2n, 'ferry_chief', 100 + TALK_LEAVE_UNITS + 40, SPECIES_TOWNSFOLK);
    expect(nearTownsfolk(self, near)).toBe(true);
    expect(nearTownsfolk(self, far)).toBe(false);
    expect(nearTownsfolk(self, undefined)).toBe(false);
  });
});
