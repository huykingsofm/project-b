import { readFileSync } from 'node:fs';
import path from 'node:path';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { ZoneReady } from '../../src/app/zoneReady.js';
import { chat } from '../../src/game/commands.js';
import { WAYPOINT_SPACING, findPath } from '../../src/game/pathfinding.js';
import { ChatScope } from '../../src/proto/game/v1/game_pb.js';
import type { Point } from '../../src/world/geometry.js';
import { random } from '../helpers.js';
import { readMapFacts } from './map.js';
import { Player, sleep, until } from './player.js';
import { ROOT, startServer, type RunningServer } from './server.js';

// What each client holds of the big map of the tests, world 1, when the server tells it only of what
// its sight reaches: against the real server, with players who walk the way they do in the game. At
// the end of every walk, each player is compared with what its sight reaches, worked out from where
// every player says it is.

const WORLD = 'test/world-test-big.json';
const CELL = 256;
let server: RunningServer;

beforeAll(async () => {
  server = await startServer(WORLD, '5ms');
}, 180_000);

afterAll(async () => {
  await server.stop();
});

const places = readMapFacts().places;
const spawn = { x: 3224, y: 3144 };

// walkTo takes a player to a place, with a way that it works out as it does in the game.
async function walkTo(player: Player, target: Point): Promise<void> {
  const zone = player.zone();
  const body = player.entity();
  if (zone === undefined || body === undefined) throw new Error('the player is not in the world');
  const way = findPath(zone, player.position(), target, body.radius, body.character?.speed ?? 0, {
    maxPoints: player.settings.maxMovePoints, spacing: WAYPOINT_SPACING,
  });
  if (way.length === 0) return;
  const moves = player.moves.length;
  player.send(way);
  await until(() => player.moves.length > moves, 'the first step of the walk', 10_000);
  await player.waitStopped(60_000);
}

async function walkAll(moves: Array<[Player, Point]>): Promise<void> {
  await Promise.all(moves.map(([player, target]) => walkTo(player, target)));
  // what the server told last reaches every client
  await sleep(300);
}

async function enter(count: number): Promise<Player[]> {
  const players = await Promise.all(
    Array.from({ length: count }, (_, i) => Player.enter(server.url, `Sight${i}`)),
  );
  for (const player of players) new ZoneReady().prepare(player.world);
  await sleep(500);
  return players;
}

const layerOf = (player: Player) => player.world.zoneLayerOfSelf();
const heldCharacters = (player: Player): Set<bigint> => new Set(
  [...(layerOf(player)?.entities.values() ?? [])].filter((e) => e.character !== undefined).map((e) => e.id),
);
const reachOf = (sight: number): number => (Math.ceil(sight / CELL) + 1 + 2) * CELL;

// check fails when a player holds a character that is farther than its cells reach, or does not hold
// one that is within its sight; it says which, and where everyone was.
function check(players: Player[], when: string): void {
  const ids = players.map((p) => p.entity()?.id);
  for (const [i, player] of players.entries()) {
    const layer = layerOf(player);
    const sight = layer?.sight ?? 0;
    expect(sight, `${when}: the sight that the server told`).toBeGreaterThan(0);
    const held = heldCharacters(player);
    const me = player.position();
    for (const [j, other] of players.entries()) {
      if (i === j) continue;
      const id = ids[j];
      const at = other.position();
      const radius = other.entity()?.radius ?? 0;
      const distance = Math.max(Math.abs(at.x - me.x), Math.abs(at.y - me.y));
      const where = `${when}: player ${i} at ${me.x},${me.y} and player ${j} at ${at.x},${at.y}`;
      if (distance <= sight + radius) {
        expect(held.has(id as bigint), `${where}: it is within the sight and must be held`).toBe(true);
        const entity = layer?.entities.get(id as bigint);
        expect({ x: entity?.x, y: entity?.y }, `${where}: where it is held`).toEqual(at);
      } else if (distance > reachOf(sight) + radius) {
        expect(held.has(id as bigint), `${where}: it is out of reach and must not be held`).toBe(false);
      }
    }
  }
}

describe('what the client holds when it is told only of what its sight reaches', () => {
  it('holds every static entity of the map, near or far', async () => {
    const [near, far] = await enter(2);
    const map = JSON.parse(readFileSync(path.join(ROOT, 'test/configs/maps/big.json'), 'utf8')) as {
      placements: unknown[];
    };
    const statics = (p: Player) =>
      [...(layerOf(p)?.entities.values() ?? [])].filter((e) => e.static !== undefined).length;
    expect(statics(near!)).toBe(map.placements.length);
    expect(statics(far!)).toBe(map.placements.length);

    await walkAll([[far!, places.bandits as Point]]);
    expect(statics(far!)).toBe(map.placements.length);
    expect(statics(near!)).toBe(map.placements.length);
  });

  it('is told of another player only while it is near, and is told nothing of what happens far away', async () => {
    const [stay, goer, mate] = await enter(3);
    const stayer = stay as Player;
    const goerBody = (goer as Player).entity()?.id as bigint;
    check([stayer, goer as Player, mate as Player], 'at the spawn');
    expect(heldCharacters(stayer).has(goerBody)).toBe(true);

    const layer = layerOf(stayer);
    const layerId = [...stayer.world.zoneLayers.keys()][0] as bigint;
    const generations = stayer.subscriptions.get(layerId) ?? 0;
    await walkAll([[goer as Player, places.boarWoods as Point]]);
    check([stayer, goer as Player, mate as Player], 'when the goer is in the woods');
    expect(heldCharacters(stayer).has(goerBody)).toBe(false);

    // what the goer does there is not told to the one that stayed
    const told = layer?.tick ?? 0;
    await walkAll([[goer as Player, { x: (places.boarWoods as Point).x + 300, y: (places.boarWoods as Point).y + 200 }]]);
    check([stayer, goer as Player, mate as Player], 'when the goer walks about in the woods');
    expect(layerOf(stayer)?.entities.get(goerBody)).toBeUndefined();
    expect(layerOf(stayer)?.tick ?? 0).toBeGreaterThanOrEqual(told);
    // the one that stayed was never given another state
    expect(stayer.subscriptions.get(layerId) ?? 0).toBe(generations);

    // the mate joins the goer, and comes into its sight; the goer comes back, and into the sight of the stayer
    await walkAll([[mate as Player, { x: (places.boarWoods as Point).x + 100, y: (places.boarWoods as Point).y + 100 }]]);
    check([stayer, goer as Player, mate as Player], 'when the mate joins the goer');
    expect(heldCharacters(goer as Player).has((mate as Player).entity()?.id as bigint)).toBe(true);
    await walkAll([[goer as Player, spawn]]);
    check([stayer, goer as Player, mate as Player], 'when the goer is back');
    expect(heldCharacters(stayer).has(goerBody)).toBe(true);
  });

  it('is given a state when what it subscribes to moves, and not for every step', async () => {
    const [walker] = await enter(1);
    const player = walker as Player;
    const layerId = [...player.world.zoneLayers.keys()][0] as bigint;
    const before = player.subscriptions.get(layerId) ?? 0;
    const moves = player.moves.length;
    await walkAll([[player, places.roadNorth as Point]]);
    await walkAll([[player, places.bandits as Point]]);
    const used = (player.subscriptions.get(layerId) ?? 0) - before;
    // how far the character went, by the steps that the server told
    let length = 0;
    for (const move of player.moves.slice(moves)) {
      let from = move.from;
      for (const to of move.path) {
        length += Math.hypot(to.x - from.x, to.y - from.y);
        from = to;
      }
    }
    expect(length).toBeGreaterThan(6000);
    // the subscription moves when the player is two cells (512 units) from its middle: never for less
    // than 512 units of the way, and at least once in a few cells
    expect(used).toBeLessThanOrEqual(Math.floor(length / (2 * CELL)) + 2);
    expect(used).toBeGreaterThanOrEqual(Math.floor(length / (6 * CELL)));
  });

  it('is told what is said in the zonelayer wherever the player is', async () => {
    const [speaker, listener] = await enter(2);
    await walkAll([[listener as Player, places.roadNorth as Point]]);
    (speaker as Player).connection.sendCommand(chat(ChatScope.ZONELAYER, 'hello from afar'));
    await sleep(500);
    const lines = (listener as Player).world.chat.map((l) => l.text);
    expect(lines).toContain('hello from afar');
  });

  it('keeps every player equal to what its sight reaches while a crowd walks about', async () => {
    const players = await enter(10);
    const next = random(77);
    const spots = Object.values(places);
    for (let round = 0; round < 4; round++) {
      await walkAll(players.map((p): [Player, Point] => {
        const spot = spots[Math.floor(next() * spots.length)] as Point;
        return [p, { x: spot.x + Math.floor(next() * 300), y: spot.y + Math.floor(next() * 300) }];
      }));
      check(players, `round ${round}`);
    }
    const logged = server.lines.filter((line) => /level=(warn|error)/.test(line));
    expect(logged.slice(0, 5)).toEqual([]);
    for (const p of players) expect(p.failures).toEqual([]);
  }, 300_000);
});
