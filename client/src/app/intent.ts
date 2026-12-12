import { useItem, type CommandSender } from '../game/commands.js';
import { nearestItem, NEAREST_ITEM_UNITS, stackToUseFromSlot } from '../game/items.js';
import type { Settings } from '../game/settings.js';
import { NORMAL_ATTACK_KEY, PICK_UP_KEY, type KeyBindings } from '../game/keyBindings.js';
import type { Cooldown } from '../game/cooldown.js';
import type { Point } from '../world/geometry.js';
import {
  isTownsfolk, NORMAL_ATTACK_SKILL_ID, type Entity, type WorldModel, type ZoneLayerModel,
} from '../world/model.js';
import { CastOnCharacterOrder } from './castOnCharacterOrder.js';
import { Caster } from './caster.js';
import { casterOf, type SkillCaster } from '../skills/caster.js';
import { normalAttackOf, skillOfSlot, type Skill } from '../skills/index.js';
import { Casting, type CastForecast, type Refusals, type Thrower } from './casting.js';
import type { Mover } from './mover.js';
import { PickUpOrder } from './pickUpOrder.js';
import { SkillCooldowns } from './skillCooldowns.js';
import { TalkOrder, type Talks } from './talkOrder.js';

// What the intent needs of the screen: which character or item is under a point, which place of the
// ground a point shows, which place of the ground the mouse is on (none when it is off the screen),
// and where the player's character is drawn.
interface Picker {
  characterAt(screenX: number, screenY: number): Entity | undefined;
  itemAt(screenX: number, screenY: number): Entity | undefined;
  groundAt(screenX: number, screenY: number): Point;
  pointedGround(): Point | undefined;
  drawnSelf(): Point | undefined;
}

// What the intent needs of the screen to tell the player that a move was given: where to.
interface MoveMarks {
  markMove(ground: Point, now: number): void;
}

// ROUTE_SHOWN_FROM_CELLS is how far from the character, in cells and in a straight line, a place that
// is clicked on the screen has to be for the minimap to show the way there.
export const ROUTE_SHOWN_FROM_CELLS = 20;

// CastPrediction is what the intent shows of a cast before the server says what became of it: where
// the character will be when it takes effect, and the thing that it throws.
interface CastPrediction {
  forecast: CastForecast;
  thrower: Thrower;
}

// Intent turns what the player does into commands: it holds the skill that the player is aiming,
// casts a skill at a point at once, and hands an order on a character or an item to the Caster
// (the attack, which goes on until the target dies, the pick-up, and the talk to a townsfolk) and a
// place of the ground to the Mover. A move, a cast and a pick-up replace each other, as they do on the server. A skill that is
// held (dragon flight) is cast when its key goes down, and again, to let it go, when the key comes
// up or the left mouse is clicked. Nothing gives up an aim or a charge but what the game does.
export class Intent {
  private aimed: Skill | undefined;
  // held is the skill whose key is held down, with the key
  private held: { key: string; skill: Skill } | undefined;
  // layerOfCourse is the zonelayer that the way and the order of the player were given in
  private layerOfCourse: ZoneLayerModel | undefined;
  private readonly cooldowns = new SkillCooldowns();
  private readonly casting: Casting;
  private readonly caster: Caster;
  private refusalsSeen = 0;

  constructor(
    private readonly world: WorldModel,
    private readonly sender: CommandSender,
    private readonly picker: Picker,
    private readonly mover: Mover,
    private readonly settings: Settings,
    private readonly keys: KeyBindings,
    private readonly marks?: MoveMarks,
    prediction?: CastPrediction,
    private readonly refusals?: Refusals,
    private readonly talks?: Talks,
  ) {
    this.casting = new Casting(
      sender, mover, this.cooldowns, prediction?.forecast, prediction?.thrower, refusals,
    );
    this.caster = new Caster(world, mover);
  }

  // aiming is the skill that the player is aiming or holding, for the screen to show its range.
  get aiming(): Skill | undefined {
    return this.held?.skill ?? this.aimed;
  }

  // skillCooldownOf is the cooldown of a skill of the kind, none when it was never cast.
  skillCooldownOf(skillId: number): Cooldown | undefined {
    return this.cooldowns.cooldownOf(skillId);
  }

  // key starts the aim of the normal attack or of the skill of the slot of the key, uses the item of
  // the slot of the key, or picks up the nearest item, by the keys that the player set.
  key(key: string, now: number): void {
    if (key === PICK_UP_KEY) {
      this.pickUpNearest(now);
      return;
    }
    if (key === NORMAL_ATTACK_KEY) {
      const attack = normalAttackOf(this.world.selfEntity()?.character?.skills ?? [], this.skillCaster());
      if (attack !== undefined && !this.inactive(attack, now)) this.aimed = attack;
      return;
    }
    const slot = this.keys.slotOf(key);
    if (slot?.row === 'usable') {
      this.useItemOfSlot(slot.index, now);
      return;
    }
    if (slot?.row !== 'skill') return;
    const skill = skillOfSlot(slot.index, this.world.zoneLayerOfSelf()?.own.skillSlots ?? [], this.skillCaster());
    if (skill === undefined) return;
    if (skill.client.presses === 'aim') {
      // an inactive skill is not aimed: its key shows no range
      if (!this.inactive(skill, now)) this.aimed = skill;
      return;
    }
    const ground = this.picker.pointedGround();
    if (ground === undefined) return;
    this.aimed = undefined;
    this.held = { key, skill };
    this.castAt(skill, ground, now);
  }

  // keyUp lets go the skill whose key is held, toward the mouse.
  keyUp(key: string, now: number): void {
    if (this.held?.key === key) this.letGo(now);
  }

  // rightClick goes to the point, attacks the character that is under it until it dies, talks to the
  // townsfolk, or picks up the item.
  rightClick(screenX: number, screenY: number, now: number): void {
    this.aimed = undefined;
    // a skill that is held and keeps the walk stays held: an attack waits for its charge to end
    if (this.held?.skill.client.keepsWalk !== true) this.held = undefined;
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined && isTownsfolk(target)) {
      if (this.talks !== undefined) this.caster.start(new TalkOrder(target.id, this.talks), now);
      return;
    }
    if (target !== undefined) {
      const attack = normalAttackOf(this.world.selfEntity()?.character?.skills ?? [], this.skillCaster());
      if (attack !== undefined) this.castOn(attack, target, now);
      return;
    }
    const item = this.picker.itemAt(screenX, screenY);
    if (item !== undefined) {
      this.caster.start(new PickUpOrder(item.id, this.sender, this.settings), now);
      return;
    }
    this.goTo(this.picker.groundAt(screenX, screenY), now, false);
  }

  // goToOnMap sends the character to a place that was clicked on the minimap, from any distance, and
  // has the minimap show the way.
  goToOnMap(ground: Point, now: number): void {
    this.aimed = undefined;
    if (this.held?.skill.client.keepsWalk !== true) this.held = undefined;
    this.goTo(ground, now, true);
  }

  // leftClick lets go the skill that is held, or casts the skill that is aimed: on the character
  // that is under the point, or at the point of the ground. With no skill aimed it does nothing.
  leftClick(screenX: number, screenY: number, now: number): void {
    if (this.held !== undefined) {
      this.letGo(now);
      return;
    }
    const skill = this.aimed;
    if (skill === undefined) return;
    if (skill.client.aims === 'point') {
      const ground = this.picker.groundAt(screenX, screenY);
      this.aimed = undefined;
      this.castAt(skill, ground, now);
      return;
    }
    this.aimed = undefined;
    // a townsfolk is never a target: nobody fights it
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined && !isTownsfolk(target)) this.castOn(skill, target, now);
  }

  // cancelCourse drops the way and the order that the player had given the character, and the aim.
  cancelCourse(): void {
    this.aimed = undefined;
    this.held = undefined;
    this.caster.giveUp();
    this.mover.forget();
  }

  // update goes on with the way of the character and with its order, takes the word of the server
  // on the cooldowns, and tells the player of the commands that an activity of their character
  // refused on the server.
  update(now: number): void {
    const layer = this.world.zoneLayerOfSelf();
    // the way and the order that the player gave belong to the zonelayer they were given in
    if (layer !== undefined && layer !== this.layerOfCourse) {
      if (this.layerOfCourse !== undefined) this.cancelCourse();
      this.layerOfCourse = layer;
    }
    const self = this.world.selfEntity();
    if (self !== undefined) this.mover.keepOn(self, now);
    // a held skill whose charge has ended (it ran out of time, or a walk broke it) is let go: its
    // range is not shown again while the key stays down
    if (this.held !== undefined && !this.held.skill.client.cooldownAtPress(self?.activities)) this.held = undefined;
    this.cooldowns.update(layer);
    this.tellServerRefusals(layer);
    this.caster.update(now);
  }

  // useItemOfSlot uses one item of the kind that a slot of the items that are used names, from the
  // first stack of it, when the kind is ready; whether it did waits for the server.
  useItemOfSlot(slotIndex: number, now: number): void {
    const own = this.world.zoneLayerOfSelf()?.own;
    const stack = own === undefined ? undefined : stackToUseFromSlot(own, slotIndex, now);
    if (stack !== undefined) this.sender.send(useItem(stack.inventoryItemId));
  }

  // inactive says whether a skill cannot be used now, so the client shows it dimmed and its key aims
  // nothing: it cools down, or an activity of the character refuses it.
  inactive(skill: Skill, now: number): boolean {
    const activities = this.world.selfEntity()?.activities;
    return !this.cooldowns.ready(skill.detail.skillId, now) || skill.client.refusedBy(activities) !== 0;
  }

  // skillInactive says whether the skill of the kind that the character owns is inactive now; a kind
  // that the client does not cast, or that is not owned, is not.
  skillInactive(skillId: number, now: number): boolean {
    const slots = this.world.zoneLayerOfSelf()?.own.skillSlots ?? [];
    const caster = this.skillCaster();
    const skill = skillId === NORMAL_ATTACK_SKILL_ID
      ? normalAttackOf(this.world.selfEntity()?.character?.skills ?? [], caster)
      : skillOfSlot(slots.findIndex((slot) => slot.skill?.skillId === skillId), slots, caster);
    return skill !== undefined && this.inactive(skill, now);
  }

  // letGo casts the skill that is held again, toward the mouse, when its charge still runs: a charge
  // that a walk or its time broke is gone, and nothing is sent.
  private letGo(now: number): void {
    const held = this.held;
    this.held = undefined;
    const self = this.world.selfEntity();
    const ground = this.picker.pointedGround();
    if (held === undefined || self === undefined || ground === undefined) return;
    if (!held.skill.client.cooldownAtPress(self.activities)) return;
    this.castAt(held.skill, ground, now);
  }

  // skillCaster is the player's character as the formulas of the skills read it now.
  private skillCaster(): SkillCaster {
    return casterOf(this.world, this.settings.configNumbers);
  }

  // castOn has the Caster cast the skill on the character: at once in reach, or there.
  private castOn(skill: Skill, target: Entity, now: number): void {
    this.caster.start(new CastOnCharacterOrder(target.id, skill, this.casting, this.cooldowns), now);
  }

  // castAt casts the skill at a point of the ground at once, from where the character is, when it is
  // ready: it replaces the order that the character was on.
  private castAt(skill: Skill, ground: Point, now: number): void {
    const self = this.world.selfEntity();
    if (self === undefined || !this.cooldowns.ready(skill.detail.skillId, now)) return;
    if (!skill.client.keepsWalk) this.caster.giveUp();
    const point = { x: Math.round(ground.x), y: Math.round(ground.y) };
    this.casting.cast(skill, { point }, point, self, now);
  }

  // tellServerRefusals tells the player of each command that the server said an activity of the
  // character refused since the last time, and drops the way of a walk that it refused.
  private tellServerRefusals(layer: ZoneLayerModel | undefined): void {
    if (layer === undefined) return;
    const news = layer.resolvedCount - this.refusalsSeen;
    this.refusalsSeen = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      if (resolved.refusedByActivityKind === 0) continue;
      this.mover.refused(resolved.seq);
      this.refusals?.refused(resolved.refusedByActivityKind);
    }
  }

  // pickUpNearest picks up the item nearest to where the character is drawn, within
  // NEAREST_ITEM_UNITS, among the ones that the client sees lying on the ground.
  private pickUpNearest(now: number): void {
    const layer = this.world.zoneLayerOfSelf();
    const self = this.world.selfEntity();
    if (layer === undefined || self === undefined) return;
    const item = nearestItem(
      layer.entities.values(), this.picker.drawnSelf() ?? self, NEAREST_ITEM_UNITS, now,
    );
    if (item !== undefined) this.caster.start(new PickUpOrder(item.id, this.sender, this.settings), now);
  }

  // goTo sends the character to a place. The way is shown when the place is on the minimap's own
  // asking, or farther than ROUTE_SHOWN_FROM_CELLS from the character.
  private goTo(ground: Point, now: number, onMap: boolean): void {
    this.caster.giveUp();
    const self = this.world.selfEntity();
    if (self === undefined) return;
    const to = { x: Math.round(ground.x), y: Math.round(ground.y) };
    const far = Math.hypot(to.x - self.x, to.y - self.y) > ROUTE_SHOWN_FROM_CELLS * this.settings.cellUnit;
    this.marks?.markMove(to, now);
    this.mover.goTo(self, to, now, onMap || far);
  }
}
