import type { ZoneLayerModel } from '../world/model.js';

// SkillCooldowns are when each kind of skill of the player's character can be cast again, in
// milliseconds of the clock of the client. A cast starts the cooldown at once, as the server will
// (R8), and the word of the server puts it right when it differs: an attack that it says missed, or
// a cast that it says made nothing when the skill makes something, did not start it.
export class SkillCooldowns {
  private readonly readyAt = new Map<number, number>();
  // the casts that make something (a projectile), by their number, with their kind
  private readonly makingCasts = new Map<number, number>();
  private seenOwnAttack = 0;
  private seenResolved = 0;

  // ready says whether a skill of the kind can be cast at the time.
  ready(skillId: number, now: number): boolean {
    return now >= (this.readyAt.get(skillId) ?? 0);
  }

  // readyAtOf is when a skill of the kind can be cast again, 0 when it can now.
  readyAtOf(skillId: number): number {
    return this.readyAt.get(skillId) ?? 0;
  }

  // started says that a skill of the kind was cast at the time with the number seq, and is not
  // ready for its cooldown; `makes` says that the cast makes something, which the server tells.
  started(skillId: number, seq: number, now: number, cooldownMilliseconds: number, makes: boolean): void {
    this.readyAt.set(skillId, now + cooldownMilliseconds);
    if (makes) this.makingCasts.set(seq, skillId);
  }

  // update takes the word of the server since the last time: the last attack of the character, which
  // says whether it began the cooldown of the attack, and the casts that it says made nothing.
  update(layer: ZoneLayerModel | undefined, attackSkillId: number, attackCooldownMilliseconds: number | undefined): void {
    if (layer === undefined) return;
    const told = layer.ownAttack;
    if (told !== undefined && told.count !== this.seenOwnAttack) {
      this.seenOwnAttack = told.count;
      if (!told.cooldown) this.readyAt.delete(attackSkillId);
      else if (attackCooldownMilliseconds !== undefined) {
        this.readyAt.set(attackSkillId, told.at + attackCooldownMilliseconds);
      }
    }
    const news = layer.resolvedCount - this.seenResolved;
    this.seenResolved = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      const skillId = this.makingCasts.get(resolved.seq);
      if (skillId === undefined) continue;
      this.makingCasts.delete(resolved.seq);
      if (resolved.entityIds.length === 0) this.readyAt.delete(skillId);
    }
  }
}
