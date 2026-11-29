import type {
  Event,
  EventBatch,
  ServerFrame,
  StateRefusal,
  StateResponse,
  Subscribed,
  Unsubscribed,
} from '../proto/transport/v1/transport_pb.js';
import { StateRefusalReason } from '../proto/transport/v1/transport_pb.js';

// SyncPort is what Sync needs of the connection: to ask for a state.
export interface SyncPort {
  requestState(engine: bigint, generation: bigint, minTick: bigint): void;
}

export type SyncFailure = 'lost-frame' | 'state-refused';

// SyncSink is what Sync gives, for each engine, in order: first a state, and then the events of
// each tick after it. What a state or an event says is not Sync's to know: they are bytes.
export interface SyncSink {
  state(engine: bigint, generation: bigint, tick: bigint, view: Uint8Array): void;
  events(engine: bigint, tick: bigint, events: readonly Event[]): void;
  forget(engine: bigint): void;
  // failed says that an engine cannot be followed any more: a frame was lost, or its state was
  // refused too many times. The client enters the world again.
  failed(engine: bigint, failure: SyncFailure): void;
}

// MAX_REFUSALS is how many times a state may be refused (too far ahead, or not ready in time)
// before the client gives up.
export const MAX_REFUSALS = 3;

interface Record {
  generation: bigint;
  // lastTick is the tick of the last frame taken, which the next one follows
  lastTick: bigint | null;
  // stateTick is the tick of the state that was given: frames up to it are not applied
  stateTick: bigint | null;
  // live says that the frames are applied as they come; before it they are kept
  live: boolean;
  kept: EventBatch[];
  requested: boolean;
  refusals: number;
  broken: boolean;
}

// Sync makes, for each engine that the connection subscribes to, one stream of a state and the
// frames after it, by the method of the protocol: it keeps the frames it gets, asks for a state
// once, drops the frames that the state holds, and applies the others in order. A tick that jumps
// is a lost frame.
export class Sync {
  private readonly records = new Map<bigint, Record>();

  constructor(
    private readonly port: SyncPort,
    private readonly sink: SyncSink,
  ) {}

  // handle takes a frame of the server if it is one that Sync follows, and says whether it was.
  handle(frame: ServerFrame): boolean {
    switch (frame.body.case) {
      case 'subscribed':
        this.subscribed(frame.body.value);
        return true;
      case 'unsubscribed':
        this.unsubscribed(frame.body.value);
        return true;
      case 'batch':
        this.batch(frame.body.value);
        return true;
      case 'state':
        this.stateResponse(frame.body.value);
        return true;
      case 'stateRefusal':
        this.stateRefusal(frame.body.value);
        return true;
      default:
        return false;
    }
  }

  subscribed(message: Subscribed): void {
    const engine = message.engineId;
    const existing = this.records.get(engine);
    if (existing === undefined) {
      this.records.set(engine, {
        generation: message.generation, lastTick: null, stateTick: null, live: false,
        kept: [], requested: false, refusals: 0, broken: false,
      });
      return;
    }
    // what the client has of the engine stays as it was at the tick before the change; the frames
    // of the new generation are kept, and the state is asked for again
    existing.generation = message.generation;
    existing.live = false;
    existing.kept = [];
    existing.requested = false;
    existing.refusals = 0;
  }

  unsubscribed(message: Unsubscribed): void {
    if (this.records.delete(message.engineId)) this.sink.forget(message.engineId);
  }

  batch(batch: EventBatch): void {
    const engine = batch.engineId;
    const record = this.records.get(engine);
    if (record === undefined || record.broken || batch.generation !== record.generation) return;
    if (record.lastTick !== null && batch.tick !== record.lastTick + 1n) {
      record.broken = true;
      this.sink.failed(engine, 'lost-frame');
      return;
    }
    record.lastTick = batch.tick;
    if (record.live) {
      this.apply(engine, record, batch);
      return;
    }
    record.kept.push(batch);
    this.requestState(engine, record);
  }

  stateResponse(response: StateResponse): void {
    const engine = response.engineId;
    const record = this.records.get(engine);
    if (record === undefined || record.broken || response.generation !== record.generation) return;
    this.sink.state(engine, response.generation, response.tick, response.view);
    record.stateTick = response.tick;
    record.live = true;
    const kept = record.kept;
    record.kept = [];
    for (const batch of kept) this.apply(engine, record, batch);
  }

  stateRefusal(refusal: StateRefusal): void {
    const engine = refusal.engineId;
    const record = this.records.get(engine);
    if (record === undefined || record.broken || refusal.generation !== record.generation) return;
    if (refusal.reason === StateRefusalReason.STALE_GENERATION) return; // a new Subscribed comes
    record.refusals += 1;
    if (record.refusals > MAX_REFUSALS || refusal.reason === StateRefusalReason.NOT_MADE) {
      record.broken = true;
      this.sink.failed(engine, 'state-refused');
      return;
    }
    record.requested = false;
    this.requestState(engine, record);
  }

  // requestState asks for the state once for a generation: the earliest tick that the state may be
  // of is the one before the first frame that is kept, so that no event is between the two.
  private requestState(engine: bigint, record: Record): void {
    const first = record.kept[0];
    if (record.requested || first === undefined) return;
    record.requested = true;
    this.port.requestState(engine, record.generation, first.tick > 0n ? first.tick - 1n : 0n);
  }

  private apply(engine: bigint, record: Record, batch: EventBatch): void {
    if (record.stateTick !== null && batch.tick <= record.stateTick) return;
    if (batch.events.length === 0) return;
    this.sink.events(engine, batch.tick, inOrderOnce(batch.events));
  }
}

// inOrderOnce puts the events of a frame in the order of their numbers, and drops one that came
// twice: an event that belongs to two channels that the client subscribes to is in the frame twice.
function inOrderOnce(events: readonly Event[]): Event[] {
  const sorted = [...events].sort((a, b) => a.number - b.number);
  return sorted.filter((event, i) => i === 0 || event.number !== sorted[i - 1]?.number);
}
