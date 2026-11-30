import type { ClientMessage } from '../proto/game/v1/game_pb.js';
import { attack, moveTo } from '../game/commands.js';
import {
  inAttackRange,
  nearestPointInAttackRange,
  type Position,
} from '../game/combat.js';
import { facingOfMove } from '../game/facing.js';
import type { Settings } from '../game/settings.js';
import { skillsOf, type Skill } from '../game/skills.js';
import type { Entity, WorldModel } from '../world/model.js';
import { Walking } from './walking.js';

// How far a target that is chased has to go before the destination is sent again, and how soon it
// may be: a command costs the limit of commands that the server gives.
const CHASE_RESEND_DISTANCE = 32;
const CHASE_RESEND_MS = 100;

// Pather works out the points of a way for a body of the radius from a position to a point.
export interface Pather {
  path(from: Position, to: Position, radius: number): Position[];
}

// CommandSender sends a command and returns the number that it was given.
export interface CommandSender {
  send(message: ClientMessage): number;
}

// Forecast is what the intent needs of the prediction of what the player did: where the character
// will be when a command that is sent now reaches the server, which is where its way is worked out
// from, and a way to say that a command was sent, so that it is predicted.
export interface Forecast {
  startOfNext(now: number): Position | undefined;
  sent(kind: string, command: unknown, seq: number, now: number): void;
}

// What the intent needs of the screen: which character is under a point, and which place of the
// ground a point shows.
export interface Picker {
  characterAt(screenX: number, screenY: number): Entity | undefined;
  groundAt(screenX: number, screenY: number): Position;
}

interface Chase {
  targetId: bigint;
  // where the target was when the destination was last sent
  sentAtX: number;
  sentAtY: number;
  sentAt: number;
}

// Intent turns what the player does into commands: it holds what the player is aiming, and the
// character that it chases, and acts at once on what the client knows (R8): the swing of an attack
// is played when the attack is sent, and the server decides if it lands. A move and an attack
// replace each other, as they do on the server.
export class Intent {
  private aimed: Skill | undefined;
  private chase: Chase | undefined;
  private cooldownUntil = 0;
  private seenOwnAttack = 0;
  private readonly skills: ReadonlyMap<string, Skill>;
  private readonly walking: Walking;

  constructor(
    private readonly world: WorldModel,
    private readonly sender: CommandSender,
    private readonly picker: Picker,
    private readonly pather: Pather,
    private readonly settings: Settings,
    private readonly tickMs: number,
    private readonly forecast?: Forecast,
  ) {
    this.skills = skillsOf(settings);
    this.walking = new Walking(tickMs);
  }

  // aiming is the skill that the player is aiming, for the screen to show its range.
  get aiming(): Skill | undefined {
    return this.aimed;
  }

  // key starts the aim of the skill of the key, or ends the aim with Escape.
  key(key: string, _now: number): void {
    if (key === 'escape') {
      this.aimed = undefined;
      return;
    }
    const skill = this.skills.get(key);
    if (skill !== undefined) this.aimed = skill;
  }

  // rightClick goes to the point, or attacks the character that is under it.
  rightClick(screenX: number, screenY: number, now: number): void {
    this.aimed = undefined;
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined) {
      this.attackOrChase(target, now);
      return;
    }
    this.chase = undefined;
    const self = this.world.selfEntity();
    if (self === undefined) return;
    const ground = this.picker.groundAt(screenX, screenY);
    this.goTo(self, { x: Math.round(ground.x), y: Math.round(ground.y) }, now);
  }

  // leftClick uses the skill that is aimed on the character that is under the point; with no skill
  // aimed it does nothing.
  leftClick(screenX: number, screenY: number, now: number): void {
    const skill = this.aimed;
    this.aimed = undefined;
    if (skill === undefined || skill.aims !== 'character') return;
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined) this.attackOrChase(target, now);
  }

  // update goes on with a chase: the attack is sent when the character is in range, and the
  // destination again when the target has gone far from the last one.
  update(now: number): void {
    const chase = this.chase;
    const layer = this.world.zoneLayerOfSelf();
    const self = this.world.selfEntity();
    this.takeOwnAttack(layer?.ownAttack);
    if (self !== undefined) this.walkOn(self, now);
    if (chase === undefined || layer === undefined || self === undefined) return;
    const target = layer.entities.get(chase.targetId);
    if (target === undefined || target.dead) {
      this.chase = undefined;
      return;
    }
    if (inAttackRange(self, target, this.settings.attackRange)) {
      if (now >= this.cooldownUntil) {
        this.chase = undefined;
        this.swing(self, target, now);
      }
      return;
    }
    const moved = Math.hypot(target.x - chase.sentAtX, target.y - chase.sentAtY);
    if (moved >= CHASE_RESEND_DISTANCE && now - chase.sentAt >= CHASE_RESEND_MS) {
      this.goToAttack(self, target, now);
    }
  }

  private attackOrChase(target: Entity, now: number): void {
    const self = this.world.selfEntity();
    if (self === undefined || target.character === undefined) return;
    if (inAttackRange(self, target, this.settings.attackRange)) {
      this.chase = undefined;
      if (now >= this.cooldownUntil) this.swing(self, target, now);
      return;
    }
    this.goToAttack(self, target, now);
  }

  // goToAttack sends the character to the nearest point from which its attack reaches the target,
  // and keeps the chase, to attack when it is there.
  private goToAttack(self: Entity, target: Entity, now: number): void {
    this.goTo(self, nearestPointInAttackRange(self, target, this.settings.attackRange), now);
    this.chase = { targetId: target.id, sentAtX: target.x, sentAtY: target.y, sentAt: now };
  }

  // takeOwnAttack puts the skill on its cooldown when the server says that the attack began it, and
  // leaves it as it is when it did not (a miss).
  private takeOwnAttack(told: { count: number; at: number; cooldown: boolean } | undefined): void {
    if (told === undefined || told.count === this.seenOwnAttack) return;
    this.seenOwnAttack = told.count;
    if (told.cooldown) {
      this.cooldownUntil = told.at + this.settings.attackCooldownTicks * this.tickMs;
    }
  }

  // goTo works out the way to a point and sends it, and notes where it ends: the point itself, or
  // the place nearest to it that the character can reach. A point with no way to it sends nothing.
  private goTo(self: Entity, to: Position, now: number): void {
    const points = this.pather.path(this.forecast?.startOfNext(now) ?? self, to, self.radius);
    const destination = points[points.length - 1];
    if (destination === undefined) {
      this.walking.end();
      return;
    }
    this.sendMove(points, now);
    this.walking.begin(destination, now);
  }

  // sendMove sends the points of a move, and has the prediction work out what the move does.
  private sendMove(points: Position[], now: number): void {
    const seq = this.sender.send(moveTo(points));
    this.forecast?.sent('moveTo', { points }, seq, now);
  }

  // walkOn sends the character again to its destination when it has stopped on the way to it, from
  // where the server last said it was.
  private walkOn(self: Entity, now: number): void {
    const destination = this.walking.update(self, now);
    if (destination === undefined) return;
    const points = this.pather.path(this.forecast?.startOfNext(now) ?? self, destination, self.radius);
    if (points.length > 0) this.sendMove(points, now);
  }

  // swing sends the attack and plays it on the character at once, turned to the target.
  private swing(self: Entity, target: Entity, now: number): void {
    if (target.character === undefined) return;
    const seq = this.sender.send(attack(target.character.id));
    this.forecast?.sent('stand', {}, seq, now);
    this.walking.end();
    const facing = facingOfMove(target.x - self.x, target.y - self.y);
    if (facing !== undefined) self.facing = facing;
    self.swungAt = now;
  }
}
