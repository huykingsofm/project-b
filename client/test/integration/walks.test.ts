import { readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { readMapFacts } from './map.js';
import { Player, sleep } from './player.js';
import { Reach } from './reach.js';
import { FAILURES, runScenario, type Outcome } from './run.js';
import { makeScenarios } from './scenarios.js';
import { ZoneReady } from '../../src/app/zoneReady.js';
import { WAYPOINT_SPACING } from '../../src/game/pathfinding.js';
import { Collision } from '../../src/world/collision.js';
import type { ZoneModel } from '../../src/world/model.js';
import { ROOT, startServer, type RunningServer } from './server.js';

// Hundreds of walks on the real map of Thanh Khe, against the real server: each scenario is a few
// clicks of a player, the client works out the way as it does in the game, and what the server did
// is compared with what the client works out. A character that stops before the end of its way, a
// step where the two differ, a move that does nothing, a refusal, and a warning in the log of the
// server are failures; a way round where a straight line is clear is only counted.

const WORLD = 'test/world-test-big.json';
const PLAYERS = 24;
const SCENARIOS = 480;
const SEED = 20261129;

let server: RunningServer;

beforeAll(async () => {
  server = await startServer(WORLD, '5ms');
}, 180_000);

afterAll(async () => {
  await server.stop();
});

describe('walking on the map of Thanh Khe against the real server', () => {
  it('has every walk end where the way of the client ends, step by step as the client works out', async () => {
    const config = JSON.parse(readFileSync(path.join(ROOT, WORLD), 'utf8')).config as Record<string, number>;
    const speed = config['world.join.speed'] as number;
    const facts = readMapFacts();
    const players = await Promise.all(
      Array.from({ length: PLAYERS }, (_, i) => Player.enter(server.url, `Walker${i}`)),
    );
    const first = players[0] as Player;
    const reach = new Reach(new Collision(first.zone() as ZoneModel), first.entity()?.radius ?? 0, facts.size);
    // the server is given a moment after the characters come in
    for (const player of players) new ZoneReady().prepare(player.world);
    await sleep(2000);
    const scenarios = makeScenarios(SCENARIOS, facts, SEED);
    const outcomes: Outcome[] = [];
    await Promise.all(
      players.map(async (player, i) => {
        for (const scenario of scenarios.filter((s) => s.id % PLAYERS === i)) {
          outcomes.push(await runScenario(player, scenario, speed, reach, WAYPOINT_SPACING));
        }
      }),
    );

    const failures = outcomes.flatMap((o) =>
      o.findings.filter((f) => FAILURES.includes(f.kind)).map((f) => `[${o.scenario.category} #${o.scenario.id} ${o.player}] ${f.kind}: ${f.detail}`),
    );
    const logged = server.lines.filter((line) => /level=(warn|error)/.test(line));
    const decoded = players.flatMap((p) => p.failures);
    const counts: Record<string, Record<string, number>> = {};
    for (const o of outcomes) {
      const row = (counts[o.scenario.category] ??= { scenarios: 0 });
      row.scenarios = (row.scenarios ?? 0) + 1;
      for (const f of o.findings) row[f.kind] = (row[f.kind] ?? 0) + 1;
    }
    const report = { scenarios: outcomes.length, counts, failures, logged, decoded };
    if (process.env.FIELD_REPORT !== undefined) {
      const detours = outcomes.flatMap((o) => o.findings.filter((f) => f.kind === 'detour' || f.kind === 'no-plan').map((f) => `[${o.scenario.category} #${o.scenario.id}] ${f.kind}: ${f.detail}`));
      writeFileSync(process.env.FIELD_REPORT, JSON.stringify({ ...report, told: detours }, null, 2));
    }

    expect(outcomes.length).toBe(SCENARIOS);
    expect({ counts, failures: failures.slice(0, 12), logged: logged.slice(0, 8), decoded }).toEqual({
      counts: report.counts, failures: [], logged: [], decoded: [],
    });
  }, 600_000);
});
