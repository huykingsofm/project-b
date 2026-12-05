import { setAuto } from '../game/commands.js';
import type { CommandSender } from '../game/commands.js';
import { AutoKind, type ClientMessage } from '../proto/game/v1/game_pb.js';

// The orders of the player that the server answers by turning the auto mode off, by the case of
// their message: whatever steers the character. A line of chat is not one.
const ORDERS_THAT_STEER = new Set<string | undefined>(['moveTo', 'castSkill', 'pickUp', 'takeExit']);

// AutoMode is a mode that the player picks for the auto: its name, which names its pictures and
// its label, and the kind that the server is asked for.
export interface AutoMode {
  readonly name: string;
  readonly kind: AutoKind;
}

// AUTO_MODES are the modes in the order of the menu: farming in peace goes after monsters only,
// farming with combat after every enemy, and frenzy after anyone.
export const AUTO_MODES: readonly AutoMode[] = [
  { name: 'peaceful', kind: AutoKind.NORMAL },
  { name: 'combat', kind: AutoKind.COMBAT },
  { name: 'frenzy', kind: AutoKind.AGGRESSIVE },
];

// What the auto needs of the player's own orders: to drop the way and the chase when the mode goes
// on, since the character is steered by the server from then on.
export interface Course {
  cancelCourse(): void;
}

// ModeMemory keeps the name of the mode that the player picked, for the next time the game opens.
export interface ModeMemory {
  load(): string | undefined;
  save(name: string): void;
}

// Auto is whether the player's character is in auto mode, and in which mode, as the player knows
// it: the player turns it on and off, and picks the mode, which a later turn on uses when it is
// off; an order that steers the character turns it off, as the server does. The server holds the
// truth and never tells it, since nothing but the player's own orders change it. The first mode is
// the one remembered, or the first of AUTO_MODES.
export class Auto {
  private on = false;
  private current: AutoMode;
  private listener: ((on: boolean, mode: AutoMode) => void) | undefined;

  constructor(
    private readonly sender: CommandSender,
    private readonly course: Course,
    private readonly memory?: ModeMemory,
  ) {
    const remembered = memory?.load();
    this.current = AUTO_MODES.find((mode) => mode.name === remembered) ?? AUTO_MODES[0]!;
  }

  get isOn(): boolean {
    return this.on;
  }

  get mode(): AutoMode {
    return this.current;
  }

  // onChange tells whoever shows the auto when it turns on or off, or changes its mode.
  onChange(listener: (on: boolean, mode: AutoMode) => void): void {
    this.listener = listener;
  }

  // toggle turns the auto on in its mode, or off.
  toggle(): void {
    if (!this.on) this.course.cancelCourse();
    this.sender.send(setAuto(this.on ? AutoKind.OFF : this.current.kind));
    this.set(!this.on);
  }

  // choose picks the mode: the auto that is on goes on in it at once, and one that is off stays off
  // and uses it when it is turned on.
  choose(mode: AutoMode): void {
    if (mode === this.current) return;
    this.current = mode;
    this.memory?.save(mode.name);
    if (this.on) this.sender.send(setAuto(mode.kind));
    this.listener?.(this.on, this.current);
  }

  // noticeOrder is told of each message that the client sends, and turns the mode off for one that
  // steers the character.
  noticeOrder(message: ClientMessage): void {
    if (this.on && ORDERS_THAT_STEER.has(message.body.case)) this.set(false);
  }

  private set(on: boolean): void {
    this.on = on;
    this.listener?.(on, this.current);
  }
}
