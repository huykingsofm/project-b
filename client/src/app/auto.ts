import { setAuto } from '../game/commands.js';
import type { CommandSender } from '../game/commands.js';
import { AutoKind, type ClientMessage } from '../proto/game/v1/game_pb.js';

// The orders of the player that the server answers by turning the auto mode off, by the case of
// their message: whatever steers the character. A line of chat is not one.
const ORDERS_THAT_STEER = new Set<string | undefined>(['moveTo', 'castSkill', 'pickUp', 'takeExit']);

// What the auto needs of the player's own orders: to drop the way and the chase when the mode goes
// on, since the character is steered by the server from then on.
export interface Course {
  cancelCourse(): void;
}

// Auto is whether the player's character is in auto mode, as the player knows it: the player turns
// it on (the combat kind) and off, and an order that steers the character turns it off, as the
// server does. The server holds the truth and never tells it, since nothing but the player's own
// orders change it.
export class Auto {
  private on = false;
  private listener: ((on: boolean) => void) | undefined;

  constructor(
    private readonly sender: CommandSender,
    private readonly course: Course,
  ) {}

  get isOn(): boolean {
    return this.on;
  }

  // onChange tells whoever shows the mode when it changes.
  onChange(listener: (on: boolean) => void): void {
    this.listener = listener;
  }

  // toggle turns the mode on in the combat kind, or off.
  toggle(): void {
    if (!this.on) this.course.cancelCourse();
    this.sender.send(setAuto(this.on ? AutoKind.OFF : AutoKind.COMBAT));
    this.set(!this.on);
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
