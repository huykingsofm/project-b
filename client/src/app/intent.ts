import { useItem, type CommandSender } from '../game/commands.js';
import { stackToUseFromSlot } from '../game/items.js';
import type { Settings } from '../game/settings.js';
import { skillsOf, type Skill } from '../game/skills.js';
import type { Point } from '../world/geometry.js';
import type { Entity, WorldModel } from '../world/model.js';
import { Attacker } from './attacker.js';
import { ItemTaker } from './itemTaker.js';
import type { Mover } from './mover.js';

// What the intent needs of the screen: which character or item is under a point, which place of the
// ground a point shows, and where the player's character is drawn.
export interface Picker {
  characterAt(screenX: number, screenY: number): Entity | undefined;
  itemAt(screenX: number, screenY: number): Entity | undefined;
  groundAt(screenX: number, screenY: number): Point;
  drawnSelf(): Point | undefined;
}

// What the intent needs of the screen to tell the player that a move was given: where to.
export interface MoveMarks {
  markMove(ground: Point, now: number): void;
}

// USABLE_ITEM_KEYS are the keys of the slots of the items that are used, in order.
const USABLE_ITEM_KEYS: readonly string[] = ['1', '2', '3', '4', '5', '6'];
// PICK_UP_KEY picks up the nearest item.
const PICK_UP_KEY = 'f';

// ROUTE_SHOWN_FROM_CELLS is how far from the character, in cells and in a straight line, a place that
// is clicked on the screen has to be for the minimap to show the way there.
export const ROUTE_SHOWN_FROM_CELLS = 20;

// Intent turns what the player does into commands: it holds what the player is aiming, and hands a
// click to the Mover (a place of the ground), to the Attacker (a character) or to the ItemTaker (an
// item). A move, an attack and a pick-up replace each other, as a move and an attack do on the
// server.
export class Intent {
  private aimed: Skill | undefined;
  private readonly attacker: Attacker;
  private readonly taker: ItemTaker;

  constructor(
    private readonly world: WorldModel,
    private readonly sender: CommandSender,
    private readonly picker: Picker,
    private readonly mover: Mover,
    private readonly settings: Settings,
    private readonly marks?: MoveMarks,
  ) {
    this.attacker = new Attacker(world, sender, mover, settings);
    this.taker = new ItemTaker(world, sender, mover, settings);
  }

  // aiming is the skill that the player is aiming, for the screen to show its range.
  get aiming(): Skill | undefined {
    return this.aimed;
  }

  // key starts the aim of the skill of the key, ends the aim with Escape, uses the item of a slot of
  // the items that are used, or picks up the nearest item.
  key(key: string, now: number): void {
    if (key === 'escape') {
      this.aimed = undefined;
      return;
    }
    const usableSlot = USABLE_ITEM_KEYS.indexOf(key);
    if (usableSlot >= 0) {
      this.useItemOfSlot(usableSlot, now);
      return;
    }
    if (key === PICK_UP_KEY) {
      this.attacker.giveUp();
      this.taker.takeNearest(this.picker.drawnSelf(), now);
      return;
    }
    const skill = skillsOf(this.world.selfEntity()?.character?.skills ?? []).get(key);
    if (skill !== undefined) this.aimed = skill;
  }

  // rightClick goes to the point, attacks the character that is under it, or picks up the item.
  rightClick(screenX: number, screenY: number, now: number): void {
    this.aimed = undefined;
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined) {
      this.taker.giveUp();
      this.attacker.attackOrChase(target, now);
      return;
    }
    const item = this.picker.itemAt(screenX, screenY);
    if (item !== undefined) {
      this.attacker.giveUp();
      this.taker.take(item, now);
      return;
    }
    this.goTo(this.picker.groundAt(screenX, screenY), now, false);
  }

  // goToOnMap sends the character to a place that was clicked on the minimap, from any distance, and
  // has the minimap show the way.
  goToOnMap(ground: Point, now: number): void {
    this.aimed = undefined;
    this.goTo(ground, now, true);
  }

  // goTo sends the character to a place. The way is shown when the place is on the minimap's own
  // asking, or farther than ROUTE_SHOWN_FROM_CELLS from the character.
  private goTo(ground: Point, now: number, onMap: boolean): void {
    this.attacker.giveUp();
    this.taker.giveUp();
    const self = this.world.selfEntity();
    if (self === undefined) return;
    const to = { x: Math.round(ground.x), y: Math.round(ground.y) };
    const far = Math.hypot(to.x - self.x, to.y - self.y) > ROUTE_SHOWN_FROM_CELLS * this.settings.cellUnit;
    this.marks?.markMove(to, now);
    this.mover.goTo(self, to, now, onMap || far);
  }

  // leftClick uses the skill that is aimed on the character that is under the point; with no skill
  // aimed it does nothing.
  leftClick(screenX: number, screenY: number, now: number): void {
    const skill = this.aimed;
    this.aimed = undefined;
    if (skill === undefined || skill.aims !== 'character') return;
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined) {
      this.taker.giveUp();
      this.attacker.attackOrChase(target, now);
    }
  }

  // cancelCourse drops the way and the chase that the player had given the character, and the aim.
  cancelCourse(): void {
    this.aimed = undefined;
    this.attacker.giveUp();
    this.taker.giveUp();
    this.mover.forget();
  }

  // update goes on with the way of the character and with a chase.
  update(now: number): void {
    const self = this.world.selfEntity();
    if (self !== undefined) this.mover.keepOn(self, now);
    this.attacker.update(now);
    this.taker.update();
  }

  // useItemOfSlot uses one item of the kind that a slot of the items that are used names, from the
  // first stack of it, when the kind is ready; whether it did waits for the server.
  useItemOfSlot(slotIndex: number, now: number): void {
    const own = this.world.zoneLayerOfSelf()?.own;
    const stack = own === undefined ? undefined : stackToUseFromSlot(own, slotIndex, now);
    if (stack !== undefined) this.sender.send(useItem(stack.inventoryItemId));
  }
}
