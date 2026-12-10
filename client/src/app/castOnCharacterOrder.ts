import { inAttackRange, nearestPointInAttackRange } from '../game/combat.js';
import type { Skill } from '../skills/index.js';
import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import type { Order } from './caster.js';
import type { Casting } from './casting.js';
import type { SkillCooldowns } from './skillCooldowns.js';

// The skill is cast only when the target is this far inside its reach, and the character goes to this
// far inside it: the client sees the target as it was told a moment ago, and a target that goes away
// is farther at the server by then.
const REACH_MARGIN_UNITS = 16;

// CastOnCharacterOrder casts a skill on a character once the skill reaches it and is ready: again each
// time it is ready for a skill that repeats (the normal attack), until the target dies.
export class CastOnCharacterOrder implements Order {
  constructor(
    readonly targetId: bigint,
    private readonly skill: Skill,
    private readonly casting: Casting,
    private readonly cooldowns: SkillCooldowns,
  ) {}

  stillTarget(target: Entity): boolean {
    return target.character !== undefined && !target.dead;
  }

  inReach(self: Entity, target: Entity, now: number): boolean {
    return inAttackRange(self, target, this.rangeUnits(self, now));
  }

  approach(self: Entity, target: Entity, now: number): Point {
    return nearestPointInAttackRange(self, target, this.rangeUnits(self, now));
  }

  // rangeUnits is how far the skill reaches at the time, by its formula.
  private rangeUnits(self: Entity, now: number): number {
    return Math.max(0, this.skill.client.rangeUnits(this.skill.caster, self.activities, now) - REACH_MARGIN_UNITS);
  }

  ready(self: Entity, now: number): boolean {
    return this.cooldowns.ready(this.skill.detail.skillId, now) && this.skill.client.refusedBy(self.activities) === 0;
  }

  act(self: Entity, target: Entity, now: number): boolean {
    const character = target.character;
    if (character === undefined) return false;
    this.casting.cast(this.skill, { characterId: character.id }, target, self, now);
    return this.skill.client.repeats;
  }
}
