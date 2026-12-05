import { castSkill, type CommandSender } from '../game/commands.js';
import { inAttackRange, nearestPointInAttackRange } from '../game/combat.js';
import { facingOfMove } from '../game/facing.js';
import { cooldownOfNormalAttack, reachOfNormalAttack } from '../game/skills.js';
import type { Settings } from '../game/settings.js';
import { NORMAL_ATTACK_SKILL_ID, type Entity, type WorldModel } from '../world/model.js';
import type { Mover } from './mover.js';

// How far a target that is chased has to go before the destination is sent again, and how soon it
// may be: a command costs the limit of commands that the server gives.
const CHASE_RESEND_DISTANCE = 32;
const CHASE_RESEND_MS = 100;

interface Chase {
  targetId: bigint;
  // where the target was when the destination was last sent
  sentAtX: number;
  sentAtY: number;
  sentAt: number;
}

// Attacker attacks a character: it goes to the nearest point from which the attack reaches, chases
// the target, and sends the attack when it is in range and the cooldown is over. It acts at once on
// what the client knows (R8): the swing is played when the attack is sent, and the server decides if
// it lands.
export class Attacker {
  private chase: Chase | undefined;
  private cooldownUntil = 0;
  private seenOwnAttack = 0;

  constructor(
    private readonly world: WorldModel,
    private readonly sender: CommandSender,
    private readonly mover: Mover,
    private readonly settings: Settings,
  ) {}

  // attackOrChase attacks the target at once if it is in range, or goes to it and attacks there.
  attackOrChase(target: Entity, now: number): void {
    const self = this.world.selfEntity();
    if (self === undefined || target.character === undefined) return;
    const reach = reachOfNormalAttack(self.character?.skills ?? []);
    if (reach === undefined) return;
    if (inAttackRange(self, target, reach)) {
      this.chase = undefined;
      if (now >= this.cooldownUntil) this.swing(self, target, now);
      return;
    }
    this.goToAttack(self, target, reach, now);
  }

  // giveUp ends the chase, since another order replaces it.
  giveUp(): void {
    this.chase = undefined;
  }

  // update goes on with a chase: the attack is sent when the character is in range, and the
  // destination again when the target has gone far from the last one.
  update(now: number): void {
    const layer = this.world.zoneLayerOfSelf();
    const self = this.world.selfEntity();
    this.takeOwnAttack(layer?.ownAttack, self);
    const chase = this.chase;
    if (chase === undefined || layer === undefined || self === undefined) return;
    const target = layer.entities.get(chase.targetId);
    const reach = reachOfNormalAttack(self.character?.skills ?? []);
    if (target === undefined || target.dead || reach === undefined) {
      this.chase = undefined;
      return;
    }
    if (inAttackRange(self, target, reach)) {
      if (now >= this.cooldownUntil) {
        this.chase = undefined;
        this.swing(self, target, now);
      }
      return;
    }
    const moved = Math.hypot(target.x - chase.sentAtX, target.y - chase.sentAtY);
    if (moved >= CHASE_RESEND_DISTANCE && now - chase.sentAt >= CHASE_RESEND_MS) {
      this.goToAttack(self, target, reach, now);
    }
  }

  // goToAttack sends the character to the nearest point from which its attack reaches the target,
  // and keeps the chase, to attack when it is there.
  private goToAttack(self: Entity, target: Entity, reach: number, now: number): void {
    this.mover.goTo(self, nearestPointInAttackRange(self, target, reach), now);
    this.chase = { targetId: target.id, sentAtX: target.x, sentAtY: target.y, sentAt: now };
  }

  // takeOwnAttack puts the skill on its cooldown when the server says that the attack began it, and
  // leaves it as it is when it did not (a miss).
  private takeOwnAttack(
    told: { count: number; at: number; cooldown: boolean } | undefined,
    self: Entity | undefined,
  ): void {
    if (told === undefined || told.count === this.seenOwnAttack) return;
    this.seenOwnAttack = told.count;
    const cooldown = cooldownOfNormalAttack(self?.character?.skills ?? []);
    if (told.cooldown && cooldown !== undefined) {
      this.cooldownUntil = told.at + cooldown;
    }
  }

  // swing sends the attack and plays it on the character at once, turned to the target.
  private swing(self: Entity, target: Entity, now: number): void {
    if (target.character === undefined) return;
    const seq = this.sender.send(
      castSkill(NORMAL_ATTACK_SKILL_ID, { characterId: target.character.id }),
    );
    this.mover.stopped(seq, now);
    const facing = facingOfMove(target.x - self.x, target.y - self.y);
    if (facing !== undefined) self.facing = facing;
    self.swungAt = now;
  }
}
