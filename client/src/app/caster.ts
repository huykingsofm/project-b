import type { Point } from '../world/geometry.js';
import type { Entity, WorldModel } from '../world/model.js';
import type { Mover } from './mover.js';

// How far a target that is chased has to go before the destination is sent again, and how soon it
// may be: a command costs the limit of commands that the server gives.
const CHASE_RESEND_DISTANCE = 32;
const CHASE_RESEND_MS = 100;

// An Order is what the Caster keeps the character on: a target that it goes to until it is in reach,
// and what it does there, once or again each time it is ready. Each kind of order (a skill cast on a
// character, a pick-up) is one, and the Caster knows none of them (R0).
export interface Order {
  readonly targetId: bigint;
  // stillTarget says whether the target is still one that the order is for: a character that is not
  // dead, an item that lies on the ground
  stillTarget(target: Entity): boolean;
  // inReach says whether the character can do it to the target from where it is, at the time
  inReach(self: Entity, target: Entity, now: number): boolean;
  // approach is where the character goes to have the target in reach, at the time
  approach(self: Entity, target: Entity, now: number): Point;
  // ready says whether it can be done at the time: not cooling down, and no activity of the
  // character refuses it (a charge that runs: the order waits for it to end)
  ready(self: Entity, now: number): boolean;
  // act does it at the time, and says whether the order goes on, to do it again when it is ready
  act(self: Entity, target: Entity, now: number): boolean;
}

interface Chase {
  // where the target was when the destination was last sent, and when
  sentAtX: number;
  sentAtY: number;
  sentAt: number;
}

// Caster carries out an order: it does it at once when the target is in reach and the order is
// ready, or goes to the nearest place from which it is, chasing a target that moves, and does it
// there. An order that goes on is done again each time it is ready, until the target is not one any
// more or another order replaces it. It acts at once on what the client knows (R8), and the server
// decides what comes of it.
export class Caster {
  private order: Order | undefined;
  private chase: Chase | undefined;

  constructor(
    private readonly world: WorldModel,
    private readonly mover: Mover,
  ) {}

  // start replaces the order that the character is on with this one, and carries it out at once.
  start(order: Order, now: number): void {
    this.order = order;
    this.chase = undefined;
    this.update(now);
  }

  // giveUp ends the order, since another one replaces it.
  giveUp(): void {
    this.order = undefined;
    this.chase = undefined;
  }

  // update goes on with the order: it is done when the character is in reach and it is ready, and
  // the destination is sent again when the target has gone far from the last one.
  update(now: number): void {
    const order = this.order;
    const self = this.world.selfEntity();
    if (order === undefined || self === undefined) return;
    const target = this.world.zoneLayerOfSelf()?.entities.get(order.targetId);
    if (target === undefined || !order.stillTarget(target)) {
      this.giveUp();
      return;
    }
    if (order.inReach(self, target, now)) {
      this.chase = undefined;
      if (order.ready(self, now) && !order.act(self, target, now)) this.giveUp();
      return;
    }
    const chase = this.chase;
    const moved = chase === undefined ? Infinity : Math.hypot(target.x - chase.sentAtX, target.y - chase.sentAtY);
    if (chase === undefined || (moved >= CHASE_RESEND_DISTANCE && now - chase.sentAt >= CHASE_RESEND_MS)) {
      this.mover.goTo(self, order.approach(self, target, now), now);
      this.chase = { sentAtX: target.x, sentAtY: target.y, sentAt: now };
    }
  }
}
