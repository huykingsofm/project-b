import { type Cooldown, cooldownOf } from '../game/cooldown.js';
import { NORMAL_ATTACK_SKILL_ID, type ZoneLayerModel } from '../world/model.js';

// PRESSES_KEPT is how many presses are kept for the server to answer.
const PRESSES_KEPT = 64;

// SkillCooldowns are the skills of the player's character that cannot be cast yet. A cast starts
// the cooldown at once when the server starts it at the press (R8), and the word of the server puts
// it right: the cooldown it tells of a skill, however the skill was cast (by the player, by the auto
// mode), an attack that it says missed, which begins none, a cast that it says made nothing when
// the skill makes something, which began none either, and a press that an activity of the character
// refused, whose skill is as it was before.
export class SkillCooldowns {
  private readonly cooldowns = new Map<number, Cooldown>();
  // the casts that make something (a projectile), by their number, with their kind
  private readonly makingCasts = new Map<number, number>();
  // told is the last cooldown of each skill that the server told, to know a new one
  private readonly told = new Map<number, Cooldown>();
  // the presses that the server has not answered, by their number, with the skill and its cooldown
  // before the press
  private readonly presses = new Map<number, { skillId: number; before: Cooldown | undefined }>();
  private seenOwnAttack = 0;
  private seenResolved = 0;

  // ready says whether a skill of the kind can be cast at the time.
  ready(skillId: number, now: number): boolean {
    return now >= (this.cooldowns.get(skillId)?.readyAt ?? 0);
  }

  // cooldownOf is the cooldown of a skill of the kind, none when it was never cast.
  cooldownOf(skillId: number): Cooldown | undefined {
    return this.cooldowns.get(skillId);
  }

  // pressed says that a skill of the kind was pressed with the number seq, before what the press
  // predicts: a press that the server refuses puts the cooldown back as it was.
  pressed(skillId: number, seq: number): void {
    this.presses.set(seq, { skillId, before: this.cooldowns.get(skillId) });
    const oldest = this.presses.keys().next();
    if (this.presses.size > PRESSES_KEPT && oldest.done !== true) this.presses.delete(oldest.value);
  }

  // started says that a skill of the kind was cast at the time with the number seq, and is not
  // ready for its cooldown; `makes` says that the cast makes something, which the server tells.
  started(skillId: number, seq: number, now: number, cooldownMilliseconds: number, makes: boolean): void {
    this.cooldowns.set(skillId, cooldownOf(now, cooldownMilliseconds));
    if (makes) this.makingCasts.set(seq, skillId);
  }

  // update takes the word of the server since the last time: the last attack of the character, the
  // casts that it says made nothing, and the cooldowns that it told.
  update(layer: ZoneLayerModel | undefined): void {
    if (layer === undefined) return;
    const attack = layer.ownAttack;
    if (attack !== undefined && attack.count !== this.seenOwnAttack) {
      this.seenOwnAttack = attack.count;
      if (!attack.hit) this.cooldowns.delete(NORMAL_ATTACK_SKILL_ID);
    }
    const news = layer.resolvedCount - this.seenResolved;
    this.seenResolved = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      const press = this.presses.get(resolved.seq);
      this.presses.delete(resolved.seq);
      if (press !== undefined && resolved.refusedByActivityKind !== 0) {
        this.makingCasts.delete(resolved.seq);
        if (press.before === undefined) this.cooldowns.delete(press.skillId);
        else this.cooldowns.set(press.skillId, press.before);
        continue;
      }
      const skillId = this.makingCasts.get(resolved.seq);
      if (skillId === undefined) continue;
      this.makingCasts.delete(resolved.seq);
      if (resolved.entityIds.length === 0) this.cooldowns.delete(skillId);
    }
    for (const [skillId, cooldown] of layer.own.skillCooldowns) {
      if (this.told.get(skillId) === cooldown) continue;
      this.told.set(skillId, cooldown);
      this.cooldowns.set(skillId, cooldown);
    }
  }
}
