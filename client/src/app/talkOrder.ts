import { inAttackRange, nearestPointInAttackRange } from '../game/combat.js';
import type { Point } from '../world/geometry.js';
import { isTownsfolk, type Entity } from '../world/model.js';
import type { Order } from './caster.js';

// TALK_REACH_UNITS is how near to the body of a townsfolk the player's character stands to talk to
// it, and TALK_LEAVE_UNITS how far from it the talk ends.
export const TALK_REACH_UNITS = 64;
export const TALK_LEAVE_UNITS = 192;

// Talks is what a talk opens: the words of the townsfolk with the body and the role.
export interface Talks {
  talkTo(townsfolkId: bigint, role: string): void;
}

// TalkOrder walks the character to a townsfolk, following it while it walks, and talks to it once it
// is near. Nothing of it goes to the server but the walk.
export class TalkOrder implements Order {
  constructor(
    readonly targetId: bigint,
    private readonly talks: Talks,
  ) {}

  stillTarget(target: Entity): boolean {
    return isTownsfolk(target);
  }

  inReach(self: Entity, target: Entity): boolean {
    return inAttackRange(self, target, TALK_REACH_UNITS);
  }

  approach(self: Entity, target: Entity): Point {
    return nearestPointInAttackRange(self, target, TALK_REACH_UNITS);
  }

  ready(): boolean {
    return true;
  }

  act(_self: Entity, target: Entity): boolean {
    this.talks.talkTo(target.id, target.character?.name ?? '');
    return false;
  }
}

// nearTownsfolk says whether the body is a townsfolk that the player's character stands near enough
// to go on talking to.
export function nearTownsfolk(self: Entity | undefined, target: Entity | undefined): boolean {
  return self !== undefined && target !== undefined && isTownsfolk(target) &&
    inAttackRange(self, target, TALK_LEAVE_UNITS);
}
