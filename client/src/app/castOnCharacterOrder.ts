import { inAttackRange, nearestPointInAttackRange } from '../game/combat.js';
import type { Skill } from '../game/skills.js';
import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import type { Order } from './caster.js';
import type { Casting } from './casting.js';
import type { SkillCooldowns } from './skillCooldowns.js';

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

  inReach(self: Entity, target: Entity): boolean {
    return inAttackRange(self, target, this.skill.detail.rangeUnits);
  }

  approach(self: Entity, target: Entity): Point {
    return nearestPointInAttackRange(self, target, this.skill.detail.rangeUnits);
  }

  ready(now: number): boolean {
    return this.cooldowns.ready(this.skill.detail.skillId, now);
  }

  act(self: Entity, target: Entity, now: number): boolean {
    const character = target.character;
    if (character === undefined) return false;
    this.casting.cast(this.skill, { characterId: character.id }, target, self, now);
    return this.skill.repeats;
  }
}
