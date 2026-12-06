import { create, fromBinary, toBinary, type MessageInitShape } from '@bufbuild/protobuf';
import type { ClientMessage } from '../proto/game/v1/game_pb.js';
import { ClientMessageSchema } from '../proto/game/v1/game_pb.js';
import type { ServerFrame, Welcome } from '../proto/transport/v1/transport_pb.js';
import {
  ClientFrameSchema,
  GameCommandSchema,
  GuestSchema,
  HelloSchema,
  PingSchema,
  ServerFrameSchema,
  StateRequestSchema,
  TemporarySchema,
} from '../proto/transport/v1/transport_pb.js';
import { CloseCode, type Transport } from './transport.js';

export const PROTOCOL_VERSION = 1;

type ClientBody = NonNullable<MessageInitShape<typeof ClientFrameSchema>['body']>;

// Credentials are who the client says it is: a temporary account with a name (only a server of
// development makes one), or a guest with the token that the browser made and keeps.
export type Credentials = { temporary: string } | { guest: string };

export interface CloseInfo {
  code: number;
  reason: string;
}

export interface ConnectionEvents {
  // frame is each frame that the server sends after Welcome, in order
  frame(frame: ServerFrame): void;
  closed(info: CloseInfo): void;
}

export interface ConnectionOptions {
  // heartbeatMs is how often the client says something, so that a quiet player is not closed as
  // silent (the server closes one that is silent for two periods of 10 seconds); 0 sends none
  heartbeatMs?: number;
}

const DEFAULT_HEARTBEAT_MS = 5000;

// How often a Ping is sent, at most, in milliseconds, and how many round trips are kept to take the
// shortest of.
const ROUND_TRIP_ASK_MS = 1000;
const ROUND_TRIPS_KEPT = 8;

// Connection is a client that is logged in. It sends commands with a `seq` that it counts up, asks
// for states, says Ping at a steady pace, and gives each frame of the server as a typed value.
//
// The server sends frames right after Welcome, before the caller has built what takes them, so the
// frames wait until listen is called, and are given in the order they came.
export class Connection {
  private seq = 0;
  private timer: ReturnType<typeof setInterval> | undefined;
  private closedAlready = false;
  private events: ConnectionEvents | undefined;
  private waitingFrames: ServerFrame[] = [];
  private waitingClose: CloseInfo | undefined;
  private readonly samples: number[] = [];

  private constructor(
    private readonly transport: Transport,
    readonly welcome: Welcome,
    heartbeatMs: number,
  ) {
    transport.onmessage = (data) => this.take(data);
    transport.onclose = (code, reason) => this.finish({ code, reason });
    if (heartbeatMs > 0) {
      // the Pong measures the round trip, which the clock of the client needs, so it is asked for at
      // once and about every second, which is also more than the server wants
      this.timer = setInterval(() => this.ping(), Math.min(heartbeatMs, ROUND_TRIP_ASK_MS));
      this.ping();
    }
  }

  // login says Hello on the transport and waits for Welcome, and rejects when the connection is
  // closed before it.
  static login(
    transport: Transport,
    credentials: Credentials,
    options: ConnectionOptions = {},
  ): Promise<Connection> {
    return new Promise((resolve, reject) => {
      const sayHello = () => {
        const hello = create(HelloSchema, {
          protocolVersion: PROTOCOL_VERSION,
          client: 'project-b-client',
          credentials:
            'temporary' in credentials
              ? { case: 'temporary', value: create(TemporarySchema, { name: credentials.temporary }) }
              : { case: 'guest', value: create(GuestSchema, { token: credentials.guest }) },
        });
        transport.send(toBinary(ClientFrameSchema, create(ClientFrameSchema, { body: { case: 'hello', value: hello } })));
      };
      transport.onopen = sayHello;
      transport.onclose = (code, reason) => reject(new LoginError({ code, reason }));
      transport.onmessage = (data) => {
        const frame = fromBinary(ServerFrameSchema, data);
        if (frame.body.case !== 'welcome') {
          transport.close(CloseCode.InvalidFrame, 'Welcome comes first');
          return;
        }
        resolve(new Connection(transport, frame.body.value, options.heartbeatMs ?? DEFAULT_HEARTBEAT_MS));
      };
    });
  }

  // listen gives the events what the server has said since Welcome, and then what it says.
  listen(events: ConnectionEvents): void {
    this.events = events;
    const frames = this.waitingFrames;
    this.waitingFrames = [];
    for (const frame of frames) events.frame(frame);
    if (this.waitingClose !== undefined) events.closed(this.waitingClose);
  }

  // roundTripMs is how long a message takes there and back, as the shortest of the last Ping and Pong
  // (a longer one has waited behind something); 0 until the first Pong.
  get roundTripMs(): number {
    return this.samples.length === 0 ? 0 : Math.min(...this.samples);
  }

  // sendCommand gives the server a command of the game, and returns its `seq`.
  sendCommand(message: ClientMessage): number {
    this.seq += 1;
    const command = create(GameCommandSchema, {
      seq: this.seq,
      message: toBinary(ClientMessageSchema, message),
    });
    this.send({ case: 'game', value: command });
    return this.seq;
  }

  // requestState asks for the state of an engine, as it was at the tick minTick or later.
  requestState(engine: bigint, generation: bigint, minTick: bigint): void {
    this.send({
      case: 'stateRequest',
      value: create(StateRequestSchema, { engineId: engine, generation, minTick }),
    });
  }

  private ping(): void {
    this.send({ case: 'ping', value: create(PingSchema, { clientTimeMs: BigInt(Date.now()) }) });
  }

  close(): void {
    this.transport.close(CloseCode.Normal, 'the client left');
    this.finish({ code: CloseCode.Normal, reason: 'the client left' });
  }

  private send(body: ClientBody): void {
    if (this.closedAlready) return;
    this.transport.send(toBinary(ClientFrameSchema, create(ClientFrameSchema, { body })));
  }

  private take(data: Uint8Array): void {
    let frame: ServerFrame;
    try {
      frame = fromBinary(ServerFrameSchema, data);
    } catch {
      this.transport.close(CloseCode.InvalidFrame, 'a frame that is not a frame');
      this.finish({ code: CloseCode.InvalidFrame, reason: 'a frame that is not a frame' });
      return;
    }
    if (frame.body.case === 'pong') this.noteRoundTrip(Date.now() - Number(frame.body.value.clientTimeMs));
    if (this.events === undefined) this.waitingFrames.push(frame);
    else this.events.frame(frame);
  }

  private noteRoundTrip(ms: number): void {
    this.samples.push(Math.max(0, ms));
    if (this.samples.length > ROUND_TRIPS_KEPT) this.samples.shift();
  }

  private finish(info: CloseInfo): void {
    if (this.closedAlready) return;
    this.closedAlready = true;
    if (this.timer !== undefined) clearInterval(this.timer);
    if (this.events === undefined) this.waitingClose = info;
    else this.events.closed(info);
  }
}

// LoginError is why a login did not end in a Welcome: the server closed the connection.
export class LoginError extends Error {
  constructor(readonly info: CloseInfo) {
    super(`the login was closed with ${info.code}: ${info.reason}`);
  }
}
