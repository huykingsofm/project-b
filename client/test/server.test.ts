import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import WebSocket from 'ws';
import { Entering } from '../src/app/entering.js';
import { castSkill, chat, moveTo } from '../src/game/commands.js';
import { Decoder } from '../src/game/decoder.js';
import { settingsOf } from '../src/game/settings.js';
import { Connection } from '../src/net/connection.js';
import { CloseCode, type Transport } from '../src/net/transport.js';
import { ChatScope } from '../src/proto/game/v1/game_pb.js';
import { Sync } from '../src/sync/engineSync.js';
import { NORMAL_ATTACK_SKILL_ID, WorldModel } from '../src/world/model.js';
import { roundedPerTick } from '../src/world/collision.js';

// These tests run the real server (the program of server/cmd/game) and a client made of net, sync,
// game and world against it, as a process.

const root = path.resolve(import.meta.dirname, '../..');
let directory: string;
let server: ChildProcess;
let url: string;

beforeAll(async () => {
  directory = mkdtempSync(path.join(tmpdir(), 'game-client-test-'));
  const binary = path.join(directory, 'game');
  execFileSync('go', ['build', '-o', binary, './server/cmd/game'], { cwd: root });
  server = spawn(
    binary,
    ['-dir', path.join(directory, 'data'), '-world', path.join(root, 'test', 'world-test-small.json'), '-addr', '127.0.0.1:0',
      '-environment', 'development'],
    { stdio: ['ignore', 'pipe', 'inherit'] },
  );
  url = await new Promise<string>((resolve, reject) => {
    server.on('exit', (code) => reject(new Error(`the server ended with ${code}`)));
    server.stdout?.setEncoding('utf8');
    server.stdout?.on('data', (text: string) => {
      const found = /listening (\S+)/.exec(text);
      if (found?.[1] !== undefined) resolve(`ws://${found[1]}/ws`);
    });
  });
}, 120_000);

afterAll(async () => {
  if (server.exitCode === null) {
    server.kill('SIGTERM');
    await new Promise((resolve) => server.once('exit', resolve));
  }
  rmSync(directory, { recursive: true, force: true });
});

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

// A Player is a client logged in to the server, with the model of what it is told.
interface Player {
  connection: Connection;
  world: WorldModel;
  // entering brings the character in, with the name that the player logged in with
  entering: Entering;
  closed: number | undefined;
  failures: string[];
  refusals: Array<{ seq: number; code: number }>;
}

async function login(name: string): Promise<Player> {
  const world = new WorldModel();
  const player = { world, closed: undefined, failures: [], refusals: [] } as unknown as Player;
  player.connection = await Connection.login(nodeTransport(url), { temporary: name });
  const settings = settingsOf(player.connection.welcome);
  const decoder = new Decoder(
    world, () => performance.now(), { failed: (_e, f) => player.failures.push(f) }, settings.cellUnit,
    settings.speedDeltas,
  );
  const sync = new Sync(player.connection, decoder);
  player.entering = new Entering(
    { send: (message) => player.connection.sendCommand(message) }, world,
    () => Promise.resolve({ name, groupId: 0n, lookId: 1, startZone: 1 }), { entered: () => {} },
  );
  player.connection.listen({
    frame: (frame) => {
      if (sync.handle(frame)) player.entering.check();
      if (frame.body.case === 'refusal') {
        const { clientSeq, code } = frame.body.value;
        if (!player.entering.refused(clientSeq, code)) player.refusals.push({ seq: clientSeq, code });
      }
    },
    closed: (info) => {
      player.closed = info.code;
    },
  });
  return player;
}

async function until(what: string, condition: () => boolean, ms = 10_000): Promise<void> {
  const end = Date.now() + ms;
  while (!condition()) {
    if (Date.now() > end) throw new Error(`did not see ${what}`);
    await new Promise((resolve) => setTimeout(resolve, 20));
  }
}

function myEntity(player: Player) {
  return player.world.selfEntity();
}

describe('the client against the real server', () => {
  it('logs in, enters the world, walks, attacks, chats, and is told when the server stops', async () => {
    const an = await login('An');
    expect(an.connection.welcome.limits?.maxCommandsPerTick).toBeGreaterThan(0);
    expect(settingsOf(an.connection.welcome)).toMatchObject({
      cellUnit: 16,
      speedDeltas: new Map([[1, 20]]),
      pickupRadius: 64,
      maxMovePoints: 512, maxTextBytes: 200,
    });
    expect(settingsOf(an.connection.welcome).configNumbers.get('skills.normal_attack.min_range_units')).toBe(48);
    an.entering.start(an.connection.welcome.hasCharacter);
    await until('the character of An', () => myEntity(an) !== undefined);
    expect(myEntity(an)?.character?.name).toBe('An');
    // the speed of the character is told with it, which is the speed that the world gives at joining,
    // and it goes 10 units in a tick of the zone
    expect(
      roundedPerTick(myEntity(an)?.character?.stats.walkSpeedPerSecond ?? 0, an.world.zoneOfSelf()?.tickMs ?? 0),
    ).toBe(10);
    expect(an.world.zoneOfSelf()?.widthCells).toBe(40);

    const binh = await login('Binh');
    binh.entering.start(binh.connection.welcome.hasCharacter);
    await until('the character of Binh', () => myEntity(binh) !== undefined);
    await until('Binh in the model of An', () => an.world.zoneLayerOfSelf()?.entities.size === 2);

    const before = myEntity(an)?.x ?? 0;
    an.connection.sendCommand(moveTo([{ x: 300, y: 160 }]));
    await until('An walking east', () => (myEntity(an)?.x ?? 0) > before);
    await until('An walking east, as Binh sees it', () => {
      const layer = binh.world.zoneLayerOfSelf();
      return [...(layer?.entities.values() ?? [])].some((e) => e.character?.name === 'An' && e.x > before);
    });

    const target = myEntity(binh)?.character?.id ?? 0n;
    an.connection.sendCommand(castSkill(NORMAL_ATTACK_SKILL_ID, { characterId: target }));
    await until('An swinging, as Binh sees it', () => {
      const layer = binh.world.zoneLayerOfSelf();
      return [...(layer?.entities.values() ?? [])].some((e) => e.character?.name === 'An' && e.swing !== undefined);
    });
    await until('the health of Binh going down', () => {
      const layer = an.world.zoneLayerOfSelf();
      const hurt = [...(layer?.entities.values() ?? [])].find((e) => e.character?.id === target);
      return hurt?.character !== undefined && hurt.character.health < hurt.character.stats.maxHealth;
    });

    an.connection.sendCommand(chat(ChatScope.ZONELAYER, 'hello'));
    await until('the chat reaches Binh', () => binh.world.chat.some((l) => l.text === 'hello' && l.fromName === 'An'));

    an.connection.sendCommand(chat(ChatScope.ZONELAYER, ''));
    await until('a refusal', () => an.refusals.length > 0);
    expect(an.failures).toEqual([]);
    expect(binh.failures).toEqual([]);

    server.kill('SIGTERM');
    await until('the close of the connection', () => an.closed !== undefined);
    expect([CloseCode.Stopping, 1006]).toContain(an.closed);
  });
});
