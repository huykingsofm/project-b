import type { Prediction, Rule, Rules, RuleWorld, SelfState } from './rule.js';
import type { Truth } from './truth.js';

// Pending is a command of the player that the client predicted and that the server has not
// finished with: it is dropped when the truth that the server told has gone past it.
interface Pending {
  seq: number;
  kind: string;
  // estimated is the tick the command was worked out to arrive in, before any bias that was added
  estimated: number;
  command: unknown;
  sentAt: number;
  // acked says that the server told the tick the command took effect in, which is then the start
  acked: boolean;
  prediction: Prediction;
}

// PredictionLog is the commands of the player that the client predicted and the server has not
// finished with, in the order they were sent. It works out where the character is with them over
// the truth, works a command again when the server says the tick it took effect in, and forgets
// what is of no use. It knows no kind of command: it asks the rule of the kind.
//
// What the server told is the truth for every tick that it told of. Past that, the character is
// where the last command that is in effect puts it, and then where the server last put it.
export class PredictionLog {
  private pending: Pending[] = [];

  constructor(
    private readonly truth: Truth,
    private readonly rules: Rules,
    // ruleWorld is what a rule needs of the world now, or nothing when it is not known
    private readonly ruleWorld: () => RuleWorld | undefined,
    // ackWaitMs is how long a command may wait for the server to say that it took effect
    private readonly ackWaitMs: () => number,
  ) {}

  // add predicts a command that begins in the tick startTick, and says whether it did: a kind with
  // no rule, or a world not known yet, is not predicted. `estimated` is the tick that the command
  // was worked out to arrive in before any bias, which resolve gives back.
  add(
    kind: string, command: unknown, seq: number, now: number, estimated: number, startTick: number,
  ): boolean {
    const rule = this.rules.get(kind) as Rule<unknown> | undefined;
    const ruleWorld = this.ruleWorld();
    const start = startTick + (rule?.afterStep === true ? 1 : 0);
    const before = this.stateBefore(this.pending.length, start - 1);
    if (rule === undefined || ruleWorld === undefined || before === undefined) return false;
    this.pending.push({
      seq, kind, command, sentAt: now, acked: false, estimated,
      prediction: rule.predict(command, start, before, ruleWorld),
    });
    return true;
  }

  // stateAt is the character at the end of a tick, with everything the player did.
  stateAt(tick: number): SelfState | undefined {
    return this.stateBefore(this.pending.length, tick);
  }

  // resolve takes that the server said that the command with the number seq took effect in a tick:
  // the command is worked out again from that tick and from the truth before it, and so are the
  // ones after it, since each begins where the one before it leaves the character. It gives back
  // the tick that the command was worked out to arrive in, or nothing when it is not in the log.
  resolve(seq: number, tick: number): number | undefined {
    const index = this.pending.findIndex((p) => p.seq === seq);
    const resolved = this.pending[index];
    if (resolved === undefined) return undefined;
    resolved.acked = true;
    const rule = this.rules.get(resolved.kind) as Rule<unknown> | undefined;
    this.again(index, tick + (rule?.afterStep === true ? 1 : 0));
    return resolved.estimated;
  }

  // forget takes that the server refused the command with the number seq: it never took effect, so
  // it is taken out, and the ones after it are worked out again from where the ones before leave
  // the character.
  forget(seq: number): void {
    const index = this.pending.findIndex((p) => p.seq === seq);
    if (index < 0) return;
    this.pending.splice(index, 1);
    const next = this.pending[index];
    if (next !== undefined) this.again(index, next.prediction.startTick);
  }

  // drop forgets the predictions that are of no use: a command that the server never said took
  // effect, one that the truth contradicts, one that a later command or the truth has gone past.
  drop(now: number): void {
    const told = this.truth.lastTick;
    for (let i = this.pending.length - 1; i >= 0; i--) {
      const pending = this.pending[i] as Pending;
      const prediction = pending.prediction;
      const next = this.pending[i + 1];
      let drop = false;
      if (!pending.acked && now - pending.sentAt > this.ackWaitMs()) {
        drop = true;
      } else if (pending.acked && prediction.startTick <= told) {
        const tick = Math.min(told, prediction.endTick);
        const truth = this.truth.at(tick);
        const predicted = prediction.stateAt(tick);
        drop = truth !== undefined && (truth.x !== predicted.x || truth.y !== predicted.y);
      }
      if (!drop && next !== undefined && next.prediction.startTick <= told) drop = true;
      if (!drop && next === undefined && pending.acked && prediction.endTick <= told) drop = true;
      if (drop) this.pending.splice(i, 1);
    }
  }

  // stateBefore is the character at the end of a tick with the truth and the first `count` of the
  // predictions.
  private stateBefore(count: number, tick: number): SelfState | undefined {
    const last = this.truth.last();
    if (last === undefined) return undefined;
    const told = this.truth.at(tick);
    if (told !== undefined) return told;
    for (let i = count - 1; i >= 0; i--) {
      const prediction = (this.pending[i] as Pending).prediction;
      if (prediction.startTick <= tick) return prediction.stateAt(tick);
    }
    return last;
  }

  private again(index: number, startTick: number): void {
    const ruleWorld = this.ruleWorld();
    if (ruleWorld === undefined) return;
    for (let i = index; i < this.pending.length; i++) {
      const pending = this.pending[i] as Pending;
      const rule = this.rules.get(pending.kind) as Rule<unknown> | undefined;
      const start = i === index ? startTick : pending.prediction.startTick;
      const before = this.stateBefore(i, start - 1);
      if (rule === undefined || before === undefined) continue;
      pending.prediction = rule.predict(pending.command, start, before, ruleWorld);
    }
  }
}
