import type { CommandSender } from '../game/commands.js';
import type { Settings } from '../game/settings.js';
import { skillsOf, type Skill } from '../game/skills.js';
import type { Point } from '../world/geometry.js';
import type { Entity, WorldModel } from '../world/model.js';
import { Attacker } from './attacker.js';
import type { Mover } from './mover.js';

// What the intent needs of the screen: which character is under a point, and which place of the
// ground a point shows.
export interface Picker {
  characterAt(screenX: number, screenY: number): Entity | undefined;
  groundAt(screenX: number, screenY: number): Point;
}

// What the intent needs of the screen to tell the player that a move was given: where to.
export interface MoveMarks {
  markMove(ground: Point, now: number): void;
}

// ROUTE_SHOWN_FROM_CELLS is how far from the character, in cells and in a straight line, a place that
// is clicked on the screen has to be for the minimap to show the way there.
export const ROUTE_SHOWN_FROM_CELLS = 20;

// Intent turns what the player does into commands: it holds what the player is aiming, and hands a
// click to the Mover (a place of the ground) or to the Attacker (a character). A move and an attack
// replace each other, as they do on the server.
export class Intent {
  private aimed: Skill | undefined;
  private readonly attacker: Attacker;

  constructor(
    private readonly world: WorldModel,
    sender: CommandSender,
    private readonly picker: Picker,
    private readonly mover: Mover,
    private readonly settings: Settings,
    private readonly marks?: MoveMarks,
  ) {
    this.attacker = new Attacker(world, sender, mover, settings);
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
    const skill = skillsOf(this.world.selfEntity()?.character?.skills ?? []).get(key);
    if (skill !== undefined) this.aimed = skill;
  }

  // rightClick goes to the point, or attacks the character that is under it.
  rightClick(screenX: number, screenY: number, now: number): void {
    this.aimed = undefined;
    const target = this.picker.characterAt(screenX, screenY);
    if (target !== undefined) {
      this.attacker.attackOrChase(target, now);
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
    if (target !== undefined) this.attacker.attackOrChase(target, now);
  }

  // cancelCourse drops the way and the chase that the player had given the character, and the aim.
  cancelCourse(): void {
    this.aimed = undefined;
    this.attacker.giveUp();
    this.mover.forget();
  }

  // update goes on with the way of the character and with a chase.
  update(now: number): void {
    const self = this.world.selfEntity();
    if (self !== undefined) this.mover.keepOn(self, now);
    this.attacker.update(now);
  }
}
