import { STAND_KIND } from '../game/commands.js';
import type { Prediction, Rule, SelfState } from './rule.js';

// StandCommand is an order that stops the character where it is: an attack replaces a move.
export type StandCommand = Record<string, never>;

// StandRule predicts the character standing where it was: the order that replaces a move. The server
// works out what stops a walk (a cast) after the walk has made its step of the tick, so the character
// stands from the tick after.
export const StandRule: Rule<StandCommand> = {
  kind: STAND_KIND,
  afterStep: true,
  predict: (_command, startTick, before): Prediction => ({
    startTick,
    endTick: startTick,
    stateAt: (): SelfState => before,
  }),
};
