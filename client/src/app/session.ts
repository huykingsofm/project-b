import { chat as chatCommand, enterWorld } from '../game/commands.js';
import { Decoder } from '../game/decoder.js';
import { Connection } from '../net/connection.js';
import type { Transport } from '../net/transport.js';
import { ChatScope } from '../proto/game/v1/game_pb.js';
import { Sync, type SyncFailure } from '../sync/engineSync.js';
import { settingsOf, type Settings } from '../game/settings.js';
import { WorldModel } from '../world/model.js';

// A Session is a player that is logged in and in the world, with the model of what it is told.
// It is what the pieces of the client below the screen make together; the browser gives it a
// transport and a clock.
export interface Session {
  connection: Connection;
  world: WorldModel;
  // settings are the numbers that the server told in Welcome
  settings: Settings;
}

export interface SessionEvents {
  refused(code: number): void;
  closed(code: number): void;
  failed(failure: SyncFailure): void;
}

export async function startSession(
  transport: Transport,
  name: string,
  groupId: bigint,
  now: () => number,
  events: SessionEvents,
): Promise<Session> {
  const world = new WorldModel();
  const connection = await Connection.login(transport, { temporary: name });
  let settings: Settings;
  try {
    settings = settingsOf(connection.welcome);
  } catch (error) {
    connection.close();
    throw error;
  }
  const decoder = new Decoder(
    world, now, { failed: (_engine, failure) => events.failed(failure) }, settings.cellUnit,
    settings.speedDeltas,
  );
  const sync = new Sync(connection, decoder);
  connection.listen({
    frame: (frame) => {
      if (sync.handle(frame)) return;
      if (frame.body.case === 'refusal') events.refused(frame.body.value.code);
    },
    closed: (info) => events.closed(info.code),
  });
  connection.sendCommand(enterWorld(name, groupId));
  return { connection, world, settings };
}

// say gives the zonelayer, or the zone when the text starts with /z, a line of chat.
export function say(session: Session, text: string): void {
  const zone = /^\/z\s+/.exec(text);
  const scope = zone === null ? ChatScope.ZONELAYER : ChatScope.ZONE;
  session.connection.sendCommand(chatCommand(scope, zone === null ? text : text.slice(zone[0].length)));
}
