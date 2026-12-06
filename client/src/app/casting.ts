import { castSkill, type CastTarget, type CommandSender } from '../game/commands.js';
import { facingOfMove } from '../game/facing.js';
import type { Skill } from '../skills/index.js';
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

// Thrower shows a thing of the skill that a cast throws, before the server says it did.
export interface Thrower {
  throw(seq: number, skillId: number, flight: Flight, thrownAtTick: number, now: number): void;
}

// Refusals tell the player that an activity of their character refused what they did: the kind of
// the activity.
export interface Refusals {
  refused(activityKind: number): void;
}

// Casting casts a skill of the player's character: it sends the cast, and plays at once what the
// player feels (R8): the character stops (unless the skill keeps its walk) and turns to the target, the swing, the start of the
// cooldown when the skill starts it at the press, the activity that the press starts, and the thing
// that it throws, each as the skill says. A press that an activity of the character refuses is not
// sent, and the player is told. The server decides what comes of it.
export class Casting {
  constructor(
    private readonly sender: CommandSender,
    private readonly mover: Mover,
    private readonly cooldowns: SkillCooldowns,
    private readonly forecast?: CastForecast,
    private readonly thrower?: Thrower,
    private readonly refusals?: Refusals,
  ) {}

  // cast casts the skill on the target at the time: a character, at the point where its body is, or
  // a point of the ground.
  cast(skill: Skill, target: CastTarget, toward: Point, self: Entity, now: number): void {
    const { detail, client, caster } = skill;
    const refusedBy = client.refusedBy(self.activities);
    if (refusedBy !== 0) {
      this.refusals?.refused(refusedBy);
      return;
    }
    const thrownAtTick = this.forecast?.nextArrivalTick(now);
    const origin = this.forecast?.startOfNext(now) ?? self;
    const flight = client.predictedFlight?.(self.activities, origin, toward, caster, now);
    const cooldownStarts = client.cooldownAtPress(self.activities);
    const seq = this.sender.send(castSkill(detail.skillId, target));
    if (!client.keepsWalk) this.mover.stopped(seq, now);
    this.cooldowns.pressed(detail.skillId, seq);
    if (cooldownStarts) {
      this.cooldowns.started(detail.skillId, seq, now, client.cooldownMilliseconds(caster), flight !== undefined);
    }
    const predicted = client.predictedActivity?.(self.activities, self, toward, caster, now);
    if (predicted !== undefined) {
      self.activities = [...(self.activities ?? []), { ...predicted, predictedSeq: seq }];
    }
    const facing = facingOfMove(toward.x - self.x, toward.y - self.y);
    if (facing !== undefined) self.facing = facing;
    self.swing = { at: now, skillId: detail.skillId };
    if (flight === undefined || this.thrower === undefined || thrownAtTick === undefined) return;
    this.thrower.throw(seq, detail.skillId, flight, thrownAtTick, now);
  }
}
