// The time of the bar of health over a head: a blow that takes a big share of the health holds the
// bar back until it lands, then the bar goes down at once, a strip of red shows what was lost for a
// moment and drains away to the new edge, and the bar shakes; a big heal grows the bar over a short
// time. A change that is small makes none of this: the bar is at the new health at once. Every number
// is the client's own (rule R2); the bar is a pure function of the changes and the time, so it is
// tested without a screen.

// BAR_EFFECT_MIN_SHARE is the least share of the maximum health that a change must be, in one go,
// for the effect to show.
export const BAR_EFFECT_MIN_SHARE = 0.05;
export const GHOST_HOLD_MS = 45;
export const GHOST_DRAIN_MS = 145;
export const HEAL_MS = 300;
export const BAR_SHAKE_MS = 100;
export const BAR_SHAKE_PX = 3;
// HIT_MATCH_MS is how recent the hit of a health change must be to be the cause of it.
const HIT_MATCH_MS = 1000;

export interface BarInput {
  health: number;
  maxHealth: number;
  // hit is the last damage or heal of the character, with the time that it was told at
  hit: { at: number; change: number } | undefined;
  // impactMs is how long after it was told that the blow of the hit lands
  impactMs: number;
  now: number;
}

export interface BarFrame {
  // health is the health that the red or green part is drawn to
  health: number;
  // ghost is the part of the bar that was lost and drains, from a health to a health, or none
  ghost: { from: number; to: number } | undefined;
  // shakePx is how far the bar is moved sideways
  shakePx: number;
  // started is the effect of the sprite that starts in this frame, if any
  started: 'slash' | 'restore' | undefined;
}

interface Pending {
  at: number;
  kind: 'slash' | 'restore';
}

export class HealthBarTrail {
  private shown: number;
  private target: number;
  private pending: Pending | undefined;
  private ghost: { from: number; to: number; at: number } | undefined;
  private heal: { from: number; to: number; at: number } | undefined;

  constructor(health: number) {
    this.shown = health;
    this.target = health;
  }

  step(input: BarInput): BarFrame {
    const { now } = input;
    let started: BarFrame['started'];
    if (input.health !== this.target) {
      const change = input.health - this.target;
      this.target = input.health;
      const hit = input.hit;
      const big = hit !== undefined && input.maxHealth > 0 && Math.sign(hit.change) === Math.sign(change) &&
        now - hit.at < HIT_MATCH_MS && Math.abs(change) / input.maxHealth >= BAR_EFFECT_MIN_SHARE;
      if (big) {
        if (this.pending !== undefined) started = this.land(this.pending, now);
        this.pending = { at: hit.at + input.impactMs, kind: change < 0 ? 'slash' : 'restore' };
      } else {
        this.pending = undefined;
        this.ghost = undefined;
        this.heal = undefined;
        this.shown = input.health;
      }
    }
    if (this.pending !== undefined && now >= this.pending.at) {
      started = this.land(this.pending, now);
      this.pending = undefined;
    }
    return { health: this.healthAt(now), ghost: this.ghostAt(now), shakePx: this.shakeAt(now), started };
  }

  // land puts the change that was held back on the bar, and says what starts with it.
  private land(pending: Pending, now: number): 'slash' | 'restore' {
    if (pending.kind === 'slash') {
      this.ghost = { from: this.shown, to: this.target, at: now };
      this.shown = this.target;
    } else {
      this.heal = { from: this.shown, to: this.target, at: now };
      this.shown = this.target;
    }
    return pending.kind;
  }

  private healthAt(now: number): number {
    if (this.heal === undefined) return this.shown;
    const time = Math.min(1, (now - this.heal.at) / HEAL_MS);
    if (time >= 1) {
      this.heal = undefined;
      return this.shown;
    }
    return this.heal.from + (this.heal.to - this.heal.from) * (1 - (1 - time) ** 2);
  }

  private ghostAt(now: number): BarFrame['ghost'] {
    if (this.ghost === undefined) return undefined;
    const age = now - this.ghost.at;
    if (age >= GHOST_HOLD_MS + GHOST_DRAIN_MS) {
      this.ghost = undefined;
      return undefined;
    }
    const drained = age < GHOST_HOLD_MS ? 0 : (age - GHOST_HOLD_MS) / GHOST_DRAIN_MS;
    return { from: this.ghost.to, to: this.ghost.from - (this.ghost.from - this.ghost.to) * drained };
  }

  private shakeAt(now: number): number {
    if (this.ghost === undefined) return 0;
    const age = now - this.ghost.at;
    return age >= BAR_SHAKE_MS ? 0 : BAR_SHAKE_PX * (1 - age / BAR_SHAKE_MS) * Math.sin(age * 0.8);
  }
}
