import { writeFileSync } from 'node:fs';
import { setFlagsFromString } from 'node:v8';
import { runInNewContext } from 'node:vm';
import { it } from 'vitest';
import { Player, sleep } from '../test/integration/player.js';

// What the client costs under a crowd: real clients (the logic of the client of the game, which
// decodes and keeps the model) on a server that others fill with players, walking about as the
// players of tools/loadbench do. The process holds only these clients, so its time and memory are
// theirs. The file of the result is LB_OUT.

const URL = process.env.LB_URL ?? '';
const VERSION = process.env.LB_VERSION ?? '';
const CLIENTS = Number(process.env.LB_CLIENTS ?? 10);
const WARM_MS = Number(process.env.LB_WARM_MS ?? 25_000);
const MEASURE_MS = Number(process.env.LB_MEASURE_MS ?? 25_000);
const OUT = process.env.LB_OUT ?? '';
const MAP = 6400;

setFlagsFromString('--expose-gc');
const collect = runInNewContext('gc') as () => void;

// random is a generator of numbers in [0, 1) from a seed, so that two runs walk the same way.
function random(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const clamp = (v: number): number => Math.max(100, Math.min(MAP - 100, Math.round(v)));

it('measures the clients', async () => {
  if (URL === '' || OUT === '') throw new Error('LB_URL and LB_OUT say where the server is and where the result goes');
  collect();
  const heapBefore = process.memoryUsage().heapUsed;
  const players: Player[] = [];
  for (let i = 0; i < CLIENTS; i++) players.push(await Player.enter(URL, `Client${i}`));
  const stop = { value: false };
  const walkers = players.map(async (player, i) => {
    const next = random(1000 + i);
    const home = { x: 300 + next() * (MAP - 600), y: 300 + next() * (MAP - 600) };
    player.send([{ x: clamp(home.x), y: clamp(home.y) }]);
    while (!stop.value) {
      await sleep(2000 + next() * 2000);
      player.send([{ x: clamp(home.x + next() * 800 - 400), y: clamp(home.y + next() * 800 - 400) }]);
    }
  });
  await sleep(WARM_MS);

  collect();
  const heapStart = process.memoryUsage().heapUsed;
  const cpuStart = process.cpuUsage();
  const wallStart = performance.now();
  let samples = 0;
  let entities = 0;
  let mostEntities = 0;
  while (performance.now() - wallStart < MEASURE_MS) {
    await sleep(250);
    for (const player of players) {
      const held = player.world.zoneLayerOfSelf()?.entities.size ?? 0;
      entities += held;
      mostEntities = Math.max(mostEntities, held);
      samples++;
    }
  }
  const wallSeconds = (performance.now() - wallStart) / 1000;
  const cpu = process.cpuUsage(cpuStart);
  const rss = process.memoryUsage().rss;
  collect();
  const heapEnd = process.memoryUsage().heapUsed;
  stop.value = true;
  const cpuMs = (cpu.user + cpu.system) / 1000;
  writeFileSync(OUT, JSON.stringify({
    version: VERSION, clients: CLIENTS, seconds: wallSeconds,
    cpuMsPerSecond: cpuMs / wallSeconds, cpuMsPerSecondPerClient: cpuMs / wallSeconds / CLIENTS,
    heapMBTotal: (heapEnd - heapBefore) / (1 << 20), heapMBPerClient: (heapEnd - heapBefore) / (1 << 20) / CLIENTS,
    heapMBGrowthInMeasure: (heapEnd - heapStart) / (1 << 20), rssMB: rss / (1 << 20),
    entitiesAverage: entities / Math.max(samples, 1), entitiesMost: mostEntities,
    failures: players.reduce((n, p) => n + p.failures.length, 0), closed: players.filter((p) => p.closedWith !== undefined).length,
  }, null, 2));
  void walkers;
}, 600_000);
