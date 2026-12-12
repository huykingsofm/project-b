import { fromBinary } from '@bufbuild/protobuf';
import WebSocket from 'ws';
import { Entering } from '../../src/app/entering.js';
import { moveTo } from '../../src/game/commands.js';
import { Decoder } from '../../src/game/decoder.js';
import { settingsOf, type Settings } from '../../src/game/settings.js';
import type { Point } from '../../src/world/geometry.js';
import { Connection } from '../../src/net/connection.js';
import type { Transport } from '../../src/net/transport.js';
import { ServerMessageSchema } from '../../src/proto/game/v1/game_pb.js';
import type { Event } from '../../src/proto/transport/v1/transport_pb.js';
import { Sync, type SyncSink } from '../../src/sync/engineSync.js';
import { StateType, engineType } from '../../src/world/engineId.js';
import { WorldModel, type Entity, type ZoneModel } from '../../src/world/model.js';

// QUIET_TICKS is how many ticks, and QUIET_MS how many milliseconds, without a step show that a
// move has ended.
const QUIET_TICKS = 12n;
const QUIET_MS = 150;
const SILENCE_MS = 1000;

// SendRecord is a move command of the player: the latest tick that the client had heard of, the
// time on its clock, how many steps it had been told so far, and the points sent.
export interface SendRecord {
  tick: bigint;
  ms: number;
  // planMs is how long the client took to work out the way before it sent it
  planMs: number;
  movesBefore: number;
  points: Point[];
}

// MoveRecord is one step of the character of a player, as the server told it: the tick, where the
// step began and where it ended.
export interface MoveRecord {
  tick: bigint;
  from: Point;
  to: Point;
  // path is every position the step went through, the last of which is `to`
  path: Point[];
}

// Player is a client logged in to the real server, with the model of what it is told and a record
// of every step that its own character took.
export class Player {
  readonly world = new WorldModel();
  readonly moves: MoveRecord[] = [];
  readonly sends: SendRecord[] = [];
  readonly refusals: number[] = [];
  readonly failures: string[] = [];
  // subscriptions counts the `Subscribed` that came for each engine: a new one is a new generation,
  // which is when what the player subscribes to changed
  readonly subscriptions = new Map<bigint, number>();
  // lastTick is the latest tick that the server told of, lastMoveTick the tick of the last step of
  // the character, and lastEventAt when anything last came, in milliseconds of the clock
  lastTick = 0n;
  lastMoveTick = 0n;
  lastEventAt = 0;
  lastMoveAt = 0;
  // lastStateTick is the tick of the latest state of a zonelayer: the events up to it were not given
  lastStateTick = 0n;
  closedWith: number | undefined;
  tickMs = 0;
  connection!: Connection;
  // settings are the numbers that the server told in Welcome
  settings!: Settings;

  // enter logs in and enters the world; with `latency` the connection is as slow as that.
  static async enter(url: string, name: string, latency?: Latency): Promise<Player> {
    const player = new Player();
    const transport = nodeTransport(url);
    player.connection = await Connection.login(latency === undefined ? transport : slowed(transport, latency), {
      temporary: name,
    });
    player.settings = settingsOf(player.connection.welcome);
    const decoder = new Decoder(
      player.world,
      () => performance.now(),
      { failed: (_engine, failure) => player.failures.push(String(failure)) },
      player.settings.cellUnit,
      player.settings.speedDeltas,
    );
    const sink = player.recording(decoder);
    const sync = new Sync(player.connection, sink);
    const entering = new Entering(
      { send: (message) => player.connection.sendCommand(message) }, player.world,
      () => Promise.resolve({ name, groupId: 0n, lookId: 1, startZone: 1 }), { entered: () => {} },
    );
    player.connection.listen({
      frame: (frame) => {
        if (sync.handle(frame)) entering.check();
        if (frame.body.case === 'refusal' && !entering.refused(frame.body.value.clientSeq, frame.body.value.code)) {
          player.refusals.push(frame.body.value.code);
        }
        if (frame.body.case === 'subscribed') {
          const engine = frame.body.value.engineId;
          player.subscriptions.set(engine, (player.subscriptions.get(engine) ?? 0) + 1);
        }
      },
      closed: (info) => {
        player.closedWith = info.code;
      },
    });
    entering.start(player.connection.welcome.hasCharacter);
    await until(
      () => player.entity() !== undefined && player.zone() !== undefined,
      `entering the world (failures ${JSON.stringify(player.failures)}, refusals ${JSON.stringify(player.refusals)}, entity ${player.entity() !== undefined}, zone ${player.zone() !== undefined}, layers ${player.world.zoneLayers.size}, zones ${player.world.zones.size}, closed ${player.closedWith})`,
      20_000,
    );
    player.tickMs = player.zone()?.tickMs ?? 0;
    return player;
  }

  entity(): Entity | undefined {
    return this.world.selfEntity();
  }

  zone(): ZoneModel | undefined {
    return this.world.zoneOfSelf();
  }

  // position is where the client reads its character: the last place the server said.
  position(): Point {
    const entity = this.entity();
    return { x: entity?.x ?? 0, y: entity?.y ?? 0 };
  }

  // send gives the server a move through the points, and returns the number that it was given
  send(points: Point[], planMs = 0): number {
    this.sends.push({ tick: this.lastTick, ms: performance.now(), planMs, movesBefore: this.moves.length, points });
    return this.connection.sendCommand(moveTo(points));
  }

  // waitStopped waits until the character has taken no step for QUIET_TICKS ticks of the server,
  // counted by the ticks that the server tells of; when it tells of none (nothing else moves), a
  // second of silence is the same.
  async waitStopped(limit: number): Promise<void> {
    const end = Date.now() + limit;
    for (;;) {
      // both the ticks and the clock must be quiet: a server that was held up runs the ticks it
      // missed one after the other
      if (this.lastTick - this.lastMoveTick >= QUIET_TICKS && performance.now() - this.lastMoveAt >= QUIET_MS) return;
      if (performance.now() - this.lastEventAt >= SILENCE_MS) return;
      if (Date.now() > end) throw new Error('the character did not stop');
      await sleep(5);
    }
  }

  private recording(inner: Decoder): SyncSink {
    return {
      state: (engine, generation, tick, view) => {
        if (engineType(engine) === StateType.ZoneLayer) this.lastStateTick = tick;
        inner.state(engine, generation, tick, view);
      },
      forget: (engine) => inner.forget(engine),
      failed: (engine, failure) => inner.failed(engine, failure),
      events: (engine, tick, events: readonly Event[]) => {
        // the engines tick at their own pace: only the ticks of the zonelayer count
        if (engineType(engine) === StateType.ZoneLayer && tick > this.lastTick) this.lastTick = tick;
        this.lastEventAt = performance.now();
        this.record(tick, events);
        inner.events(engine, tick, events);
      },
    };
  }

  private record(tick: bigint, events: readonly Event[]): void {
    const self = this.world.zoneLayerOfSelf()?.viewerEntityId;
    if (self === undefined) return;
    for (const event of events) {
      const message = fromBinary(ServerMessageSchema, event.message);
      if (message.body.case !== 'entityMoved' || message.body.value.entityId !== self) continue;
      const { from, path } = message.body.value;
      const to = path[path.length - 1];
      if (from === undefined || to === undefined) continue;
      this.moves.push({
        tick,
        from: { x: from.x, y: from.y },
        to: { x: to.x, y: to.y },
        path: path.map((p) => ({ x: p.x, y: p.y })),
      });
      this.lastMoveTick = tick;
      this.lastMoveAt = performance.now();
    }
  }
}

export function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export async function until(condition: () => boolean, what: string, ms: number): Promise<void> {
  const end = Date.now() + ms;
  while (!condition()) {
    if (Date.now() > end) throw new Error(`did not see ${what}`);
    await sleep(5);
  }
}

function nodeTransport(address: string): Transport {
  const socket = new WebSocket(address);
  socket.binaryType = 'arraybuffer';
  const transport: Transport = {
    send: (data) => socket.send(data),
    close: (code, reason) => socket.close(code, reason),
    onopen: null,
    onmessage: null,
    onclose: null,
  };
  socket.on('open', () => transport.onopen?.());
  socket.on('message', (data) => transport.onmessage?.(new Uint8Array(data as ArrayBuffer)));
  socket.on('close', (code, reason) => transport.onclose?.(code, reason.toString()));
  return transport;
}

// Latency is how slow a connection is: the milliseconds that a message takes one way (half of the
// round trip), and how much that varies, as a share of it. Messages keep their order, as they do in
// a connection of TCP: a slow one holds up the ones behind it.
export interface Latency {
  oneWayMs: number;
  variation: number;
  random: () => number;
}

function slowed(inner: Transport, latency: Latency): Transport {
  // each direction is a queue: a message is delivered when its time has come, after the ones before
  // it, so the order is kept exactly; what is due at once is delivered at once
  const lane = (): ((deliver: () => void) => void) => {
    const queue: Array<{ due: number; deliver: () => void }> = [];
    let last = 0;
    let waiting = false;
    const pump = (): void => {
      waiting = false;
      while (queue.length > 0 && (queue[0] as { due: number }).due <= performance.now()) {
        (queue.shift() as { deliver: () => void }).deliver();
      }
      const next = queue[0];
      if (next !== undefined && !waiting) {
        waiting = true;
        setTimeout(pump, Math.max(0, next.due - performance.now()));
      }
    };
    return (deliver) => {
      const jitter = (latency.random() * 2 - 1) * latency.variation * latency.oneWayMs;
      last = Math.max(last, performance.now() + Math.max(0, latency.oneWayMs + jitter));
      queue.push({ due: last, deliver });
      if (!waiting) pump();
    };
  };
  const out = lane();
  const into = lane();
  const transport: Transport = {
    send: (data) => out(() => inner.send(data)),
    close: (code, reason) => inner.close(code, reason),
    onopen: null,
    onmessage: null,
    onclose: null,
  };
  inner.onopen = () => transport.onopen?.();
  inner.onmessage = (data) => into(() => transport.onmessage?.(data));
  inner.onclose = (code, reason) => transport.onclose?.(code, reason);
  return transport;
}
