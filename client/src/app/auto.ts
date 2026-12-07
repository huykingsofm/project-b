import { setAuto } from '../game/commands.js';
import type { AutoChoices, CommandSender } from '../game/commands.js';
import type { ClientMessage } from '../proto/game/v1/game_pb.js';

// The orders of the player that the server answers by turning the auto mode off, by the case of
// their message: whatever steers the character. A line of chat is not one.
const ORDERS_THAT_STEER = new Set<string | undefined>(['moveTo', 'castSkill', 'pickUp', 'takeExit']);

// The bits of whom the auto goes after and of what it picks up, as the server counts them
// (state.AutoTargetKinds and state.AutoPickupGroups).
export const AUTO_TARGET_BITS = { otherGroupPlayers: 1, monsters: 2, ownGroupPlayers: 4 } as const;
export const AUTO_PICKUP_BITS = { equipment: 1, skillBooks: 2, usable: 4, material: 8 } as const;

// DEFAULT_AUTO_CHOICES go after monsters and pick up everything, but a skill book that the
// character has, and walk to an item only when there is no target.
export const DEFAULT_AUTO_CHOICES: AutoChoices = {
  targetKinds: AUTO_TARGET_BITS.monsters,
  pickupGroups: AUTO_PICKUP_BITS.equipment | AUTO_PICKUP_BITS.skillBooks | AUTO_PICKUP_BITS.usable |
    AUTO_PICKUP_BITS.material,
  skipOwnedSkillBooks: true,
  itemsFirst: false,
};

// What the auto needs of the player's own orders: to drop the way and the chase when the mode goes
// on, since the character is steered by the server from then on.
export interface Course {
  cancelCourse(): void;
}

// ChoiceMemory keeps what the player chose, for the next time the game opens. `load` gives what
// was kept, whatever it is; Auto takes from it only what it can read.
export interface ChoiceMemory {
  load(): unknown;
  save(choices: AutoChoices): void;
}

// choicesFrom reads what a memory kept, taking the default for each choice that is missing or of
// another shape.
export function choicesFrom(kept: unknown): AutoChoices {
  const read = (kept ?? {}) as Partial<Record<keyof AutoChoices, unknown>>;
  const mask = (value: unknown, fallback: number, all: number) =>
    typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= all ? value : fallback;
  const flag = (value: unknown, fallback: boolean) => (typeof value === 'boolean' ? value : fallback);
  return {
    targetKinds: mask(read.targetKinds, DEFAULT_AUTO_CHOICES.targetKinds, 7),
    pickupGroups: mask(read.pickupGroups, DEFAULT_AUTO_CHOICES.pickupGroups, 15),
    skipOwnedSkillBooks: flag(read.skipOwnedSkillBooks, DEFAULT_AUTO_CHOICES.skipOwnedSkillBooks),
    itemsFirst: flag(read.itemsFirst, DEFAULT_AUTO_CHOICES.itemsFirst),
  };
}

// Auto is whether the player's character is in auto mode, as the player knows it, and the choices
// of what it does: the player turns it on and off, and changes the choices, which a change while it
// is on sends at once; an order that steers the character turns it off, as the server does. The
// server holds the truth and never tells it, since nothing but the player's own orders change it.
export class Auto {
  private on = false;
  private current: AutoChoices;
  private listener: ((on: boolean) => void) | undefined;

  constructor(
    private readonly sender: CommandSender,
    private readonly course: Course,
    private readonly memory?: ChoiceMemory,
  ) {
    this.current = choicesFrom(memory?.load());
  }

  get isOn(): boolean {
    return this.on;
  }

  get choices(): AutoChoices {
    return this.current;
  }

  // onChange tells whoever shows the auto when it turns on or off.
  onChange(listener: (on: boolean) => void): void {
    this.listener = listener;
  }

  // toggle turns the auto on with its choices, or off.
  toggle(): void {
    if (!this.on) this.course.cancelCourse();
    this.sender.send(setAuto(!this.on, this.current));
    this.set(!this.on);
  }

  // choose keeps the choices: the auto that is on goes on with them at once, and one that is off
  // uses them when it is turned on.
  choose(choices: AutoChoices): void {
    this.current = choices;
    this.memory?.save(choices);
    if (this.on) this.sender.send(setAuto(true, choices));
  }

  // noticeOrder is told of each message that the client sends, and turns the mode off for one that
  // steers the character.
  noticeOrder(message: ClientMessage): void {
    if (this.on && ORDERS_THAT_STEER.has(message.body.case)) this.set(false);
  }

  private set(on: boolean): void {
    this.on = on;
    this.listener?.(on);
  }
}
