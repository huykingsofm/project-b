import type { Collision } from '../world/collision.js';

// What the player's character is at the end of a tick, as far as a prediction changes it. A kind
// that changes more than the place adds to it.
export interface SelfState {
  x: number;
  y: number;
  // heading is the way that the character is going at the end of the tick, as a vector: for a walk, the
  // stretch of it that the character is on, from the point that it began it to the point that it is
  // going to. It is exact where the movement of a tick is a whole position off its line. A state that
  // is told by the server (the truth) has none.
  heading?: { x: number; y: number };
}

// What a rule needs of the world to work out a command: the map, and the numbers of the character.
export interface RuleWorld {
  collision: Collision;
  // speedAt is the speed of the character in the step of a tick: the gait that it goes in that tick,
  // which a command to run or walk changes from the tick that it takes effect in
  speedAt(tick: number): number;
  radius: number;
}

// Prediction is what a command of the player does to its character, as the client works it out with
// the rule of the server. It never changes: a prediction that has to be put right is made again.
export interface Prediction {
  // startTick is the first tick that the command is in effect in
  readonly startTick: number;
  // endTick is the last tick that it changes the character in, or Infinity while it has no end
  readonly endTick: number;
  // stateAt is the character at the end of a tick: what it was before the command for the ticks
  // before startTick, and what it stays at after endTick
  stateAt(tick: number): SelfState;
}

// Rule is how the client predicts a kind of command: the same function of the state and the
// command as the server's. A kind is added by adding a Rule to Rules, and nothing else changes.
export interface Rule<C> {
  readonly kind: string;
  // afterStep says that the command takes effect after the step that the character makes in the tick
  // the server tells (a cast, which the server works out after the walk of its tick), so that the
  // prediction begins in the tick after it
  readonly afterStep?: boolean;
  // predict is what the command does to the character that is in `before` at the end of the tick
  // before startTick
  predict(command: C, startTick: number, before: SelfState, world: RuleWorld): Prediction;
}

// Rules are the rules of the kinds of command that the client predicts, by kind. A command of a
// kind that has no rule is not predicted.
export type Rules = ReadonlyMap<string, Rule<never>>;
