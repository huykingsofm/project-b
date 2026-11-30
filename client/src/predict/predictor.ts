import { Collision } from '../world/collision.js';
import type { WorldModel, ZoneLayerModel } from '../world/model.js';
import type { Clock } from './clock.js';
import type { Prediction, Rule, Rules, RuleWorld, SelfState } from './rule.js';

// How far, in units, a prediction may turn out to be off and be put right by easing the view back
// over EASE_TICKS ticks; farther than this the view snaps to the new place.
const SNAP_UNITS = 64;
const EASE_TICKS = 3;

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
  command: unknown;
  sentAt: number;
  // acked says that the server told the tick the command took effect in, which is then the start
  acked: boolean;
  prediction: Prediction;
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
// where the character is drawn is eased out over a few ticks, or it snaps when it is large.
export class Predictor {
  private pending: Pending[] = [];
  private resolvedSeen = 0;
  private ease: { dx: number; dy: number; at: number } | undefined;

  constructor(
    private readonly world: WorldModel,
    private readonly clock: Clock,
    private readonly rules: Rules,
    // speed is the units a character goes in a tick, as the server tells it
    private readonly speed: number,
    private readonly tickMs: number,
  ) {}

  // sent records a command of a kind that the client sent with the number seq, and predicts it. It
  // says whether it did: a kind with no rule, or a world not known yet, is not predicted.
  sent(kind: string, command: unknown, seq: number, now: number): boolean {
    const rule = this.rules.get(kind) as Rule<unknown> | undefined;
    const ruleWorld = this.ruleWorld();
    if (rule === undefined || ruleWorld === undefined || !this.clock.known) return false;
    const startTick = this.clock.arrivalTick(now);
    const before = this.stateBefore(this.pending.length, startTick - 1);
    if (before === undefined) return false;
    this.pending.push({
      seq, kind, command, sentAt: now, acked: false,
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
    const before = this.raw(now);
    let changed = this.takeResolved(layer);
    changed = this.drop(layer, now) || changed;
    if (changed) this.correct(before, this.raw(now), now);
  }

  // presented is where the character is drawn at the time, or nothing when the client knows too
  // little to say: it is the character a tick ahead of what the server told, as the server will
  // have it when what the player did arrives.
  presented(now: number): Presented | undefined {
    const place = this.raw(now);
    if (place === undefined) return undefined;
    const offset = this.easeAt(now);
    return { x: place.x + offset.dx, y: place.y + offset.dy, moving: place.moving };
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

  private raw(now: number): (SelfState & { moving: boolean }) | undefined {
    if (!this.clock.known) return undefined;
    const at = this.clock.tickAt(now);
    const tick = Math.floor(at);
    const a = this.stateAt(tick);
    const b = this.stateAt(tick + 1);
    if (a === undefined || b === undefined) return undefined;
    const share = at - tick;
    return {
      x: a.x + (b.x - a.x) * share,
      y: a.y + (b.y - a.y) * share,
      moving: a.x !== b.x || a.y !== b.y,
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
  private takeResolved(layer: ZoneLayerModel): boolean {
    let changed = false;
    const news = layer.resolvedCount - this.resolvedSeen;
    this.resolvedSeen = layer.resolvedCount;
    for (const resolved of layer.resolved.slice(Math.max(0, layer.resolved.length - news))) {
      const index = this.pending.findIndex((p) => p.seq === resolved.seq);
      const pending = this.pending[index];
      if (pending === undefined) continue;
      pending.acked = true;
      this.again(index, resolved.tick);
      changed = true;
    }
    return changed;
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
  private drop(layer: ZoneLayerModel, now: number): boolean {
    const told = layer.trail.length === 0 ? -Infinity : (layer.trail[layer.trail.length - 1] as { tick: number }).tick;
    let changed = false;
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
      if (drop) {
        this.pending.splice(i, 1);
        changed = true;
      }
    }
    return changed;
  }

  // correct eases out the jump that a change made to where the character is drawn.
  private correct(
    before: (SelfState & { moving: boolean }) | undefined,
    after: (SelfState & { moving: boolean }) | undefined,
    now: number,
  ): void {
    if (before === undefined || after === undefined) return;
    const left = this.easeAt(now);
    const dx = before.x - after.x + left.dx;
    const dy = before.y - after.y + left.dy;
    this.ease = Math.hypot(dx, dy) > SNAP_UNITS || (dx === 0 && dy === 0) ? undefined : { dx, dy, at: now };
  }

  private easeAt(now: number): { dx: number; dy: number } {
    const ease = this.ease;
    if (ease === undefined) return { dx: 0, dy: 0 };
    const left = 1 - (now - ease.at) / (EASE_TICKS * this.tickMs);
    return left <= 0 ? { dx: 0, dy: 0 } : { dx: ease.dx * left, dy: ease.dy * left };
  }

  private ackWaitMs(): number {
    return ACK_ROUND_TRIPS * this.clock.roundTrip() + ACK_TICKS * this.tickMs + ACK_MS;
  }

  private ruleWorld(): RuleWorld | undefined {
    const zone = this.world.zoneOfSelf();
    const self = this.world.selfEntity();
    if (zone === undefined || self === undefined) return undefined;
    return { collision: new Collision(zone), speed: this.speed, radius: self.radius };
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
