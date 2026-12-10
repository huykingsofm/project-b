import { describe, expect, it } from 'vitest';
import { Caster, type Order } from '../src/app/caster.js';
import { inAttackRange, nearestPointInAttackRange } from '../src/game/combat.js';
import type { Entity } from '../src/world/model.js';

const RANGE = 300;

// a world with the player's character at (0, 0) and a target at (600, 0), and a mover that goes to
// the place that it is sent to at once, or never moves when `stuck`
function started(stuck = false) {
  const self = { x: 0, y: 0, radius: 12, activities: [] } as unknown as Entity;
  const target = { x: 600, y: 0, radius: 12, dead: false } as unknown as Entity;
  const world = {
    selfEntity: () => self,
    zoneLayerOfSelf: () => ({ entities: new Map([[1n, target]]) }),
  };
  const sent: Array<{ x: number; y: number }> = [];
  let onItsWay = false;
  const mover = {
    goTo: (_self: Entity, to: { x: number; y: number }) => {
      sent.push(to);
      onItsWay = true;
      if (!stuck) {
        self.x = to.x;
        self.y = to.y;
      }
    },
    get onItsWay() { return onItsWay; },
    arrive: () => { onItsWay = false; },
  };
  let acted = 0;
  const order: Order = {
    targetId: 1n,
    stillTarget: () => true,
    inReach: (from, to) => inAttackRange(from, to, RANGE),
    approach: (from, to) => nearestPointInAttackRange(from, to, RANGE),
    ready: () => true,
    act: () => { acted++; return true; },
  };
  const caster = new Caster(world as never, mover as never);
  return { caster, order, target, self, sent, mover, acted: () => acted };
}

describe('Caster', () => {
  it('goes on to the target when it came to the end of its way and the target moved a little meanwhile', () => {
    const { caster, order, target, sent, mover, acted } = started();
    caster.start(order, 0);
    // the target steps away by less than the distance that sends the way again, while the character goes
    target.x += 25;
    mover.arrive();
    for (let now = 100; now < 1000; now += 50) caster.update(now);
    expect(sent.length).toBeGreaterThan(1);
    expect(acted()).toBeGreaterThan(0);
  });

  it('does not send the same place again and again when it cannot get nearer', () => {
    const { caster, order, target, sent, mover } = started(true);
    caster.start(order, 0);
    target.x += 25;
    for (let now = 100; now < 3000; now += 50) {
      mover.arrive();
      caster.update(now);
    }
    // one more place for the target that moved, and no more while nothing changes
    expect(sent.length).toBeLessThanOrEqual(2);
  });

  it('acts at once when the target is in reach already', () => {
    const { caster, order, target, sent, acted } = started();
    target.x = 200;
    caster.start(order, 0);
    expect(sent).toHaveLength(0);
    expect(acted()).toBe(1);
  });
});
