import { castSkill, type CastTarget, type CommandSender } from '../game/commands.js';
import { facingOfMove } from '../game/facing.js';
import type { Skill } from '../game/skills.js';
import type { Point } from '../world/geometry.js';
import type { Entity, Flight } from '../world/model.js';
import type { Mover } from './mover.js';
import type { SkillCooldowns } from './skillCooldowns.js';

// CastForecast is what a cast needs of the prediction of what the player did: where the character
// will be when a command that is sent now reaches the server, and the tick it takes effect in.
export interface CastForecast {
  startOfNext(now: number): Point | undefined;
  nextArrivalTick(now: number): number | undefined;
}

// Thrower shows a projectile that a cast throws, before the server says it did.
export interface Thrower {
  throw(seq: number, flight: Flight, thrownAtTick: number, now: number): void;
}

// Casting casts a skill of the player's character: it sends the cast, and plays at once what the
// player feels (R8): the character stops and turns to the target, the swing, the start of the
// cooldown, and the projectile that the skill throws. The server decides what comes of it.
export class Casting {
  constructor(
    private readonly sender: CommandSender,
    private readonly mover: Mover,
    private readonly cooldowns: SkillCooldowns,
    private readonly forecast?: CastForecast,
    private readonly thrower?: Thrower,
  ) {}

  // cast casts the skill on the target at the time: a character, at the point where its body is, or
  // a point of the ground.
  cast(skill: Skill, target: CastTarget, toward: Point, self: Entity, now: number): void {
    const { detail } = skill;
    const throws = detail.projectileSpeedPerSecond > 0;
    const seq = this.sender.send(castSkill(detail.skillId, target));
    this.mover.stopped(seq, now);
    this.cooldowns.started(detail.skillId, seq, now, detail.cooldownMilliseconds, throws);
    const facing = facingOfMove(toward.x - self.x, toward.y - self.y);
    if (facing !== undefined) self.facing = facing;
    self.swing = { at: now, skillId: detail.skillId };
    const thrownAtTick = this.forecast?.nextArrivalTick(now);
    if (!throws || this.thrower === undefined || thrownAtTick === undefined) return;
    const origin = this.forecast?.startOfNext(now) ?? self;
    this.thrower.throw(seq, {
      origin: { x: origin.x, y: origin.y },
      toward: { x: toward.x, y: toward.y },
      startUnits: detail.projectileStartUnits,
      skillId: detail.skillId,
      rangeUnits: detail.rangeUnits,
      speedPerSecond: detail.projectileSpeedPerSecond,
    }, thrownAtTick, now);
  }
}
