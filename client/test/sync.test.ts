import { describe, expect, it } from 'vitest';
import type { Event } from '../src/proto/transport/v1/transport_pb.js';
import { StateRefusalReason } from '../src/proto/transport/v1/transport_pb.js';
import { MAX_REFUSALS, Sync, type SyncFailure, type SyncSink } from '../src/sync/engineSync.js';
import { batch, event, stateRefusal, stateResponse, subscribed, ZONELAYER } from './helpers.js';
import { create } from '@bufbuild/protobuf';
import { ServerMessageSchema } from '../src/proto/game/v1/game_pb.js';

// recorder is a sink and a port that keep what Sync gives them.
function recorder() {
  const log: string[] = [];
  const requests: Array<{ generation: bigint; minTick: bigint }> = [];
  const failures: SyncFailure[] = [];
  const numbers: number[][] = [];
  const sink: SyncSink = {
    state: (_e, generation, tick) => log.push(`state ${generation}@${tick}`),
    events: (_e, tick, events: readonly Event[]) => {
      log.push(`events @${tick}`);
      numbers.push(events.map((e) => e.number));
    },
    forget: () => log.push('forget'),
    failed: (_e, failure) => failures.push(failure),
  };
  const sync = new Sync(
    { requestState: (_e, generation, minTick) => requests.push({ generation, minTick }) },
    sink,
  );
  return { sync, log, requests, failures, numbers };
}

const something = (n: number) => event(n, create(ServerMessageSchema));

describe('Sync', () => {
  it('keeps the frames, asks for a state once below the first of them, and applies what the state does not hold', () => {
    const { sync, log, requests } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));

    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));
    sync.batch(batch(ZONELAYER, 6n, 1n, [something(0)]));
    sync.batch(batch(ZONELAYER, 7n, 1n, [something(0)]));
    expect(requests).toEqual([{ generation: 1n, minTick: 4n }]);
    expect(log).toEqual([]);

    sync.stateResponse(stateResponse(ZONELAYER, 1n, 6n));
    sync.batch(batch(ZONELAYER, 8n, 1n, [something(0)]));

    expect(log).toEqual(['state 1@6', 'events @7', 'events @8']);
  });

  it('drops the frames that a state of a later tick holds, and the live ones that come up to it', () => {
    const { sync, log } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));
    sync.batch(batch(ZONELAYER, 6n, 1n, [something(0)]));

    sync.stateResponse(stateResponse(ZONELAYER, 1n, 6n));

    expect(log).toEqual(['state 1@6']);
  });

  it('says that a frame was lost when a tick jumps, and follows the engine no more', () => {
    const { sync, log, failures } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));
    sync.stateResponse(stateResponse(ZONELAYER, 1n, 5n));

    sync.batch(batch(ZONELAYER, 6n, 1n, [something(0)]));
    sync.batch(batch(ZONELAYER, 8n, 1n, [something(0)]));
    sync.batch(batch(ZONELAYER, 9n, 1n, [something(0)]));

    expect(failures).toEqual(['lost-frame']);
    expect(log).toEqual(['state 1@5', 'events @6']);
  });

  it('asks again for a new generation, keeping what it has until the new state comes', () => {
    const { sync, log, requests } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));
    sync.stateResponse(stateResponse(ZONELAYER, 1n, 5n));
    sync.batch(batch(ZONELAYER, 6n, 1n, [something(0)]));

    sync.subscribed(subscribed(ZONELAYER, 2n));
    sync.batch(batch(ZONELAYER, 7n, 2n, [something(0)]));
    sync.batch(batch(ZONELAYER, 8n, 2n, [something(0)]));
    expect(requests).toEqual([{ generation: 1n, minTick: 4n }, { generation: 2n, minTick: 6n }]);
    sync.stateResponse(stateResponse(ZONELAYER, 2n, 7n));

    expect(log).toEqual(['state 1@5', 'events @6', 'state 2@7', 'events @8']);
  });

  it('ignores a frame or a state of a generation that is not the current one', () => {
    const { sync, log } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 2n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));
    sync.stateResponse(stateResponse(ZONELAYER, 1n, 5n));

    expect(log).toEqual([]);
  });

  it('puts the events of a frame in the order of their numbers and drops one that came twice', () => {
    const { sync, numbers } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n));
    sync.stateResponse(stateResponse(ZONELAYER, 1n, 5n));

    sync.batch(batch(ZONELAYER, 6n, 1n, [something(2), something(0), something(2), something(1)]));

    expect(numbers).toEqual([[0, 1, 2]]);
  });

  it('asks again for a state that was not ready, and gives up after a few refusals', () => {
    const { sync, requests, failures } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));

    for (let i = 0; i < MAX_REFUSALS; i++) {
      sync.stateRefusal(stateRefusal(ZONELAYER, 1n, StateRefusalReason.TIMED_OUT));
    }
    expect(requests.length).toBe(1 + MAX_REFUSALS);
    expect(failures).toEqual([]);
    sync.stateRefusal(stateRefusal(ZONELAYER, 1n, StateRefusalReason.TIMED_OUT));

    expect(failures).toEqual(['state-refused']);
  });

  it('does not count a stale generation, which a new Subscribed answers', () => {
    const { sync, requests, failures } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));

    sync.stateRefusal(stateRefusal(ZONELAYER, 1n, StateRefusalReason.STALE_GENERATION));

    expect(requests.length).toBe(1);
    expect(failures).toEqual([]);
  });

  it('forgets an engine that is unsubscribed, and takes its frames for nothing', () => {
    const { sync, log } = recorder();
    sync.subscribed(subscribed(ZONELAYER, 1n));
    sync.batch(batch(ZONELAYER, 5n, 1n, [something(0)]));

    sync.unsubscribed({ engineId: ZONELAYER } as never);
    sync.batch(batch(ZONELAYER, 6n, 1n, [something(0)]));

    expect(log).toEqual(['forget']);
  });
});
