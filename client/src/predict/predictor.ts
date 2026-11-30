import { Collision } from '../world/collision.js';
import type { WorldModel, ZoneLayerModel } from '../world/model.js';
import type { Clock } from './clock.js';
import { ArrivalBias } from './arrivalBias.js';
import type { Prediction, Rule, Rules, RuleWorld, SelfState } from './rule.js';
import { DEFAULT_SMOOTHING, Smoother, type SmootherSettings } from './smoother.js';

// How many of the last commands the bias of the arrival tick is the average of.
const BIAS_KEPT = 8;

// How long a command may wait for the server to say that it took effect, as a number of round
// trips, a number of ticks and a number of milliseconds on top: past this it is taken for lost.
const ACK_ROUND_TRIPS = 4;
const ACK_TICKS = 20;
const ACK_MS = 200;

// Pending is a command of the player that the client predicted and that the server has not
// finished with: it is dropped when the truth that the server told has gone past it.
interface Pending {
  seq: number;
  kind: string;
  // estimated is the tick the command was worked out to arrive in, before the bias that is added to
  // it, and what the bias learns from
  estimated: number;
  command: unknown;
  sentAt: number;
  // acked says that the server told the tick the command took effect in, which is then the start
  acked: boolean;
  prediction: Prediction;
}

// Options are what a Predictor may be told besides what it needs.
export interface PredictorOptions {
  smoothing?: SmootherSettings;
  // biasKept is how many of the last commands the bias of the arrival tick is the average of
  biasKept?: number;
}

// Presented is where the player's character is drawn, and whether it is moving.
export interface Presented {
  x: number;
  y: number;
  moving: boolean;
}

// Predictor makes the view of the player's own character: what the server told of it, with what the
// player did since over it, worked out with the rules of the server. It knows no kind of command:
// it asks the rule of the kind (the table of rules), and it takes a command by its number.
//
// What the server told is the truth for every tick that it told of. Past that, the character is
// where the last command that is in effect puts it. A command begins in the tick that it is
// predicted to reach the server in, and when the server says in which tick it took effect, the
// command is worked out again from the truth before that tick. The difference that this makes to
// where the character is drawn is taken away by walking (the Smoother), at a share of the speed of the
// character, and only a very large difference snaps it. The tick that the server says a command took
// effect in is also compared with the one that was worked out, and the average of the last few
// differences is added to the next, so that a clock that is always off is put right.
export class Predictor {
  private pending: Pending[] = [];
  private resolvedSeen = 0;
  private readonly bias: ArrivalBias;
  private readonly smoother: Smoother;
  private shown: Presented | undefined;

  constructor(
    private readonly world: WorldModel,
    private readonly clock: Clock,
    private readonly rules: Rules,
    // speedOf is the units a character goes in a tick now, which is read again each time it is
    // needed, since it may change
    private readonly speedOf: () => number,
    private readonly tickMs: number,
    options: PredictorOptions = {},
  ) {
    this.bias = new ArrivalBias(options.biasKept ?? BIAS_KEPT);
    this.smoother = new Smoother(tickMs, options.smoothing ?? DEFAULT_SMOOTHING);
  }

  // arrivalBiasTicks is how many ticks later than worked out the server took the last commands, on
  // the average.
  get arrivalBiasTicks(): number {
    return this.bias.ticks;
  }

  // sent records a command of a kind that the client sent with the number seq, and predicts it. It
  // says whether it did: a kind with no rule, or a world not known yet, is not predicted.
  sent(kind: string, command: unknown, seq: number, now: number): boolean {
    const rule = this.rules.get(kind) as Rule<unknown> | undefined;
    const ruleWorld = this.ruleWorld();
    if (rule === undefined || ruleWorld === undefined || !this.clock.known) return false;
    const estimated = this.clock.arrivalTick(now);
    const startTick = estimated + Math.round(this.bias.ticks);
    const before = this.stateBefore(this.pending.length, startTick - 1);
    if (before === undefined) return false;
    this.pending.push({
      seq, kind, command, sentAt: now, acked: false, estimated,
      prediction: rule.predict(command, startTick, before, ruleWorld),
    });
    return true;
  }

  // update takes what the server told since the last time: the clock, the commands that took
  // effect, and the truth that has gone past a prediction.
  update(now: number): void {
    const layer = this.world.zoneLayerOfSelf();
    if (layer === undefined) return;
    if (layer.tick > 0) this.clock.note(layer.tick, layer.tickAt);
    this.takeResolved(layer);
    this.drop(layer, now);
    this.show(now);
  }

  // presented is where the character is drawn as of the last update, or nothing when the client
  // knows too little to say: it is the character a tick ahead of what the server told, as the server
  // will have it when what the player did arrives.
  presented(): Presented | undefined {
    return this.shown;
  }

  // startOfNext is where the character will be when a command that is sent now reaches the server:
  // the place to work the way from. Nothing when the client does not know yet.
  startOfNext(now: number): SelfState | undefined {
    if (!this.clock.known) return undefined;
    return this.stateBefore(this.pending.length, this.clock.arrivalTick(now) - 1);
  }

  // stateAt is the character at the end of a tick, with what the player did.
  stateAt(tick: number): SelfState | undefined {
    return this.stateBefore(this.pending.length, tick);
  }

  // show makes the character that is drawn: the Smoother follows the place that the prediction says
  // at the time, at the speed of the character now, and never draws the body in a wall.
  private show(now: number): void {
    if (!this.clock.known) return;
    const at = this.clock.tickAt(now);
    const tick = Math.floor(at);
    const a = this.stateAt(tick);
    const b = this.stateAt(tick + 1);
    const ruleWorld = this.ruleWorld();
    if (a === undefined || b === undefined || ruleWorld === undefined) return;
    const share = at - tick;
    const target = { x: a.x + (b.x - a.x) * share, y: a.y + (b.y - a.y) * share };
    const velocity = { x: (b.x - a.x) / this.tickMs, y: (b.y - a.y) / this.tickMs };
    const { collision, radius } = ruleWorld;
    const drawn = this.smoother.step(
      now,
      { target, velocity, speed: this.speedOf() / this.tickMs },
      (from, to) => {
        if (collision.freeForBody(to, radius)) return to;
        const went = collision.go(from, to, radius);
        return went.moved ? went.at : from;
      },
    );
    this.shown = {
      x: drawn.x,
      y: drawn.y,
      moving: velocity.x !== 0 || velocity.y !== 0 || Math.hypot(target.x - drawn.x, target.y - drawn.y) > 0.5,
    };
  }

  // stateBefore is the character at the end of a tick with the truth and the first `count` of the
  // predictions: the truth for the ticks that the server told of, then the last prediction that is in
  // effect, then where the server last put the character.
  private stateBefore(count: number, tick: number): SelfState | undefined {
    const layer = this.world.zoneLayerOfSelf();
    const self = this.world.selfEntity();
    if (layer === undefined || self === undefined) return undefined;
    const truth = truthAt(layer, tick);
    if (truth !== undefined) return truth;
    for (let i = count - 1; i >= 0; i--) {
      const prediction = (this.pending[i] as Pending).prediction;
      if (prediction.startTick <= tick) return prediction.stateAt(tick);
    }
    return { x: self.x, y: self.y };
  }

  // takeResolved works again the commands that the server said took effect: from the tick it said,
  // and from the truth before it.
  private takeResolved(layer: ZoneLayerModel): void {
    const news = layer.resolvedCount - this.resolvedSeen;
    this.resolvedSeen = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      const index = this.pending.findIndex((p) => p.seq === resolved.seq);
      const pending = this.pending[index];
      if (pending === undefined) continue;
      pending.acked = true;
      this.bias.note(resolved.tick - pending.estimated, this.biasLimit());
      this.again(index, resolved.tick);
    }
  }

  // biasLimit is how many ticks a command may be off for the bias to take it for: a round trip, and
  // a couple of ticks
  private biasLimit(): number {
    return Math.max(2, Math.ceil(this.clock.roundTrip() / this.tickMs) + 2);
  }

  // again makes the prediction of a command anew, from a tick, and those after it from where they
  // began, since each begins where the one before it leaves the character.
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

  // drop forgets the predictions that are of no use: a command that the server never said took
  // effect, one that the truth contradicts, one that a later command or the truth has gone past.
  private drop(layer: ZoneLayerModel, now: number): void {
    const told = layer.trail.length === 0 ? -Infinity : (layer.trail[layer.trail.length - 1] as { tick: number }).tick;
    for (let i = this.pending.length - 1; i >= 0; i--) {
      const pending = this.pending[i] as Pending;
      const prediction = pending.prediction;
      const next = this.pending[i + 1];
      let drop = false;
      if (!pending.acked && now - pending.sentAt > this.ackWaitMs()) {
        drop = true;
      } else if (pending.acked && prediction.startTick <= told) {
        const tick = Math.min(told, prediction.endTick);
        const truth = truthAt(layer, tick);
        const predicted = prediction.stateAt(tick);
        drop = truth !== undefined && (truth.x !== predicted.x || truth.y !== predicted.y);
      }
      if (!drop && next !== undefined && next.prediction.startTick <= told) drop = true;
      if (!drop && next === undefined && pending.acked && prediction.endTick <= told) drop = true;
      if (drop) this.pending.splice(i, 1);
    }
  }

  private ackWaitMs(): number {
    return ACK_ROUND_TRIPS * this.clock.roundTrip() + ACK_TICKS * this.tickMs + ACK_MS;
  }

  private ruleWorld(): RuleWorld | undefined {
    const zone = this.world.zoneOfSelf();
    const self = this.world.selfEntity();
    if (zone === undefined || self === undefined) return undefined;
    return { collision: new Collision(zone), speed: this.speedOf(), radius: self.radius };
  }
}

// truthAt is where the server put the player's character at the end of a tick, or nothing for a
// tick that it has not told of.
function truthAt(layer: ZoneLayerModel, tick: number): SelfState | undefined {
  const trail = layer.trail;
  const last = trail[trail.length - 1];
  if (last === undefined || tick > last.tick) return undefined;
  for (let i = trail.length - 1; i >= 0; i--) {
    const step = trail[i] as { tick: number; x: number; y: number };
    if (step.tick <= tick) return { x: step.x, y: step.y };
  }
  const first = trail[0] as { fromX: number; fromY: number };
  return { x: first.fromX, y: first.fromY };
}
