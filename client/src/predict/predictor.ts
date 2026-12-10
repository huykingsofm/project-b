import { Collision } from '../world/collision.js';
import type { Point } from '../world/geometry.js';
import type { WorldModel, ZoneLayerModel } from '../world/model.js';
import type { Clock } from './clock.js';
import { ArrivalBias } from './arrivalBias.js';
import { PredictionLog } from './log.js';
import type { Rules, RuleWorld, SelfState } from './rule.js';
import { Smoother, type SmootherSettings } from './smoother.js';
import { SelfTruth } from './truth.js';

// How many of the last commands the bias of the arrival tick is the average of.
const BIAS_KEPT = 8;

// placeOf is where a state is, with nothing else that it tells.
function placeOf(state: SelfState | undefined): SelfState | undefined {
  return state === undefined ? undefined : { x: state.x, y: state.y };
}

// How long a command may wait for the server to say that it took effect, as a number of round
// trips, a number of ticks and a number of milliseconds on top: past this it is taken for lost.
const ACK_ROUND_TRIPS = 4;
const ACK_TICKS = 20;
const ACK_MS = 200;

// Options are what a Predictor may be told besides what it needs.
export interface PredictorOptions {
  smoothing: SmootherSettings;
  // biasKept is how many of the last commands the bias of the arrival tick is the average of
  biasKept?: number;
}

// Presented is where the player's character is drawn, and whether it is moving, and the way that it
// goes: the direction of the stretch of its walk that the prediction is on, exact and steady, which
// does not follow the little corrections of each frame or a slide along a wall. Nothing when the
// prediction has no stretch to tell (a step that the server told).
export interface Presented extends Point {
  moving: boolean;
  heading?: Point;
  // pace is how fast the prediction goes, in units a millisecond: even from tick to tick, while the
  // character is drawn at a pace that the Smoother bends to take away a difference. Nothing when the
  // prediction stands.
  pace?: number;
}

// Predictor makes the view of the player's own character: what the server told of it, with what the
// player did since over it, worked out with the rules of the server. It puts the pieces together: the
// clock says when a command arrives, the log keeps the commands and works them out, the bias learns
// how late the server takes them, and the Smoother draws the character.
//
// A command begins in the tick that it is predicted to reach the server in, and when the server says
// in which tick it took effect, the command is worked out again from the truth before that tick. The
// difference that this makes to where the character is drawn is taken away by walking (the Smoother),
// at a share of the speed of the character, and only a very large difference snaps it. The tick that
// the server says a command took effect in is also compared with the one that was worked out, and the
// average of the last few differences is added to the next, so that a clock that is always off is put
// right.
export class Predictor {
  private resolvedSeen = 0;
  private readonly log: PredictionLog;
  private readonly bias: ArrivalBias;
  private readonly smoother: Smoother;
  private shown: Presented | undefined;
  private layer: ZoneLayerModel | undefined;

  constructor(
    private readonly world: WorldModel,
    private readonly clock: Clock,
    rules: Rules,
    // speedOf is the units a character goes in a tick in the gait given (the run or the walk), and in
    // the one it goes in now when none is given: read again each time it is needed, since it may
    // change
    private readonly speedOf: (running?: boolean) => number,
    private readonly tickMs: number,
    options: PredictorOptions,
  ) {
    this.log = new PredictionLog(new SelfTruth(world), rules, () => this.ruleWorld(), () => this.ackWaitMs());
    this.bias = new ArrivalBias(options.biasKept ?? BIAS_KEPT);
    this.smoother = new Smoother(tickMs, options.smoothing);
  }

  // arrivalBiasTicks is how many ticks later than worked out the server took the last commands, on
  // the average.
  get arrivalBiasTicks(): number {
    return this.bias.ticks;
  }

  // sent records a command of a kind that the client sent with the number seq, and predicts it. It
  // says whether it did: a kind with no rule, or a world not known yet, is not predicted.
  sent(kind: string, command: unknown, seq: number, now: number): boolean {
    if (!this.clock.known) return false;
    const estimated = this.clock.arrivalTick(now);
    return this.log.add(kind, command, seq, now, estimated, estimated + Math.round(this.bias.ticks));
  }

  // sentGait records a command that sets the gait with the number seq, and predicts it: the moves are
  // worked out with the speed of the gait from the tick that it takes effect in. It says whether it did.
  sentGait(run: boolean, seq: number, now: number): boolean {
    if (!this.clock.known) return false;
    const estimated = this.clock.arrivalTick(now);
    const before = this.log.runAt(Infinity) ?? this.world.selfEntity()?.character?.running === true;
    this.log.addGait(run, before, seq, now, estimated, estimated + Math.round(this.bias.ticks));
    return true;
  }

  // update takes what the server told since the last time: the clock, the commands that took
  // effect, and the truth that has gone past a prediction.
  update(now: number): void {
    const layer = this.world.zoneLayerOfSelf();
    if (layer === undefined) return;
    if (layer !== this.layer) this.enter(layer);
    if (layer.tick > 0) this.clock.note(layer.tick, layer.tickAt);
    this.takeResolved(layer);
    this.log.drop(now);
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
    return placeOf(this.log.stateAt(this.clock.arrivalTick(now) - 1));
  }

  // nextArrivalTick is the tick that a command sent now is worked out to take effect in, as a
  // command that is predicted begins in: nothing when the client does not know yet.
  nextArrivalTick(now: number): number | undefined {
    if (!this.clock.known) return undefined;
    return this.clock.arrivalTick(now) + Math.round(this.bias.ticks);
  }

  // drawnTick is the tick, with a fraction, that the player's character is drawn at: what the player
  // did is shown on it.
  drawnTick(now: number): number | undefined {
    return this.clock.known ? this.clock.tickAt(now) : undefined;
  }

  // ackWaitMs is how long a command may wait for the server to say that it took effect, past which
  // it is taken for lost.
  ackWaitMs(): number {
    return ACK_ROUND_TRIPS * this.clock.roundTrip() + ACK_TICKS * this.tickMs + ACK_MS;
  }

  // stateAt is the character at the end of a tick, with what the player did.
  stateAt(tick: number): SelfState | undefined {
    return placeOf(this.log.stateAt(tick));
  }

  // show makes the character that is drawn: the Smoother follows the place that the prediction says
  // at the time, at the speed of the character now, and never draws the body in a wall.
  private show(now: number): void {
    if (!this.clock.known) return;
    const at = this.clock.tickAt(now);
    const tick = Math.floor(at);
    const a = this.log.stateAt(tick);
    const b = this.log.stateAt(tick + 1);
    const ruleWorld = this.ruleWorld();
    if (a === undefined || b === undefined || ruleWorld === undefined) return;
    const share = at - tick;
    const { collision, radius } = ruleWorld;
    // the speed of the character is the one of the ground that it is on
    const speed = collision.stepAt(this.speedOf(this.log.runAt(tick + 1)), a);
    const { target, velocity } = this.placeIn(a, b, this.log.stateAt(tick + 2), share, speed);
    const drawn = this.smoother.step(
      now,
      { target, velocity, speed: speed / this.tickMs },
      (from, to) => {
        if (collision.freeForBody(to, radius)) return to;
        const went = collision.go(from, to, radius);
        return went.moved ? went.at : from;
      },
    );
    const moving = velocity.x !== 0 || velocity.y !== 0 || Math.hypot(target.x - drawn.x, target.y - drawn.y) > 0.5;
    const heading = b.heading ?? a.heading;
    this.shown = {
      x: drawn.x,
      y: drawn.y,
      moving,
      ...(moving && heading !== undefined ? { heading } : {}),
      ...(velocity.x !== 0 || velocity.y !== 0 ? { pace: Math.hypot(velocity.x, velocity.y) } : {}),
    };
  }

  // placeIn is where the prediction is, and how fast it goes, a share of the way through the tick that
  // takes the character from `a` to `b` (`next` is where it is at the end of the tick after). A step
  // goes at an even speed over its tick, except the last, short one of a walk: it would be slow over
  // the whole tick, and then the character would seem to slow down as it comes to its place; it goes
  // at the speed of the character as far as it goes, and stands there for the rest of the tick.
  private placeIn(
    a: SelfState, b: SelfState, next: SelfState | undefined, share: number, speed: number,
  ): { target: Point; velocity: Point } {
    const dx = b.x - a.x;
    const dy = b.y - a.y;
    const length = Math.hypot(dx, dy);
    const lastStep = length > 0 && length < speed && next !== undefined && next.x === b.x && next.y === b.y;
    if (!lastStep) {
      return {
        target: { x: a.x + dx * share, y: a.y + dy * share },
        velocity: { x: dx / this.tickMs, y: dy / this.tickMs },
      };
    }
    const gone = Math.min(length, share * speed);
    const going = share * speed < length;
    const perMs = speed / this.tickMs / length;
    return {
      target: { x: a.x + (dx * gone) / length, y: a.y + (dy * gone) / length },
      velocity: going ? { x: dx * perMs, y: dy * perMs } : { x: 0, y: 0 },
    };
  }

  // enter starts again in a zonelayer that is not the one the player was in: it counts its own ticks
  // and the commands sent in the other one mean nothing in it.
  private enter(layer: ZoneLayerModel): void {
    this.layer = layer;
    this.clock.reset();
    this.log.clear();
    this.smoother.reset();
    this.shown = undefined;
    this.resolvedSeen = layer.resolvedCount;
  }

  // takeResolved gives the log the commands that the server said took effect, and learns from how
  // late each was taken.
  private takeResolved(layer: ZoneLayerModel): void {
    const news = layer.resolvedCount - this.resolvedSeen;
    this.resolvedSeen = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      if (resolved.refusedByActivityKind !== 0) {
        this.log.forget(resolved.seq);
        continue;
      }
      const estimated = this.log.resolve(resolved.seq, resolved.tick);
      if (estimated !== undefined) this.bias.note(resolved.tick - estimated, this.biasLimit());
    }
  }

  // biasLimit is how many ticks a command may be off for the bias to take it for: a round trip, and
  // a couple of ticks
  private biasLimit(): number {
    return Math.max(2, Math.ceil(this.clock.roundTrip() / this.tickMs) + 2);
  }

  private ruleWorld(): RuleWorld | undefined {
    const zone = this.world.zoneOfSelf();
    const self = this.world.selfEntity();
    if (zone === undefined || self === undefined) return undefined;
    return {
      collision: new Collision(zone), radius: self.radius,
      speedAt: (tick) => this.speedOf(this.log.runAt(tick)),
    };
  }
}
