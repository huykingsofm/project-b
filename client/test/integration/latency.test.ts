import { readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import { readMapFacts } from './map.js';
import { Player, sleep } from './player.js';
import { Reach } from './reach.js';
import { FAILURES, runScenario, type Outcome } from './run.js';
import { random } from '../helpers.js';
import { makeScenarios } from './scenarios.js';
import { ROOT, startServer } from './server.js';
import { ZoneReady } from '../../src/app/zoneReady.js';
import { Collision } from '../../src/world/collision.js';
import type { ZoneModel } from '../../src/world/model.js';

// The same walks as field.test.ts, but of the kind that is given while the character is on its way
// (a click before the move before it ended, and a chain of clicks), with a connection that is slow:
// for each round trip, how many of them end before the end of the way, with the way sent as the
// points of its turns alone and with a point every 64 and every 32 units. Run it with
// `npm run field-latency`; the numbers are written to the file that LATENCY_REPORT names, and every
// stop short of the end, with its cause worked out, to the same name ending in `-cases.json`.
// LATENCY_SCENARIOS is how many scenarios are made (a part of them are of the kind that is run).

const WORLD = 'test/world-test-big.json';
const PLAYERS = 24;
const TICK_MS = 5;
// the server of the test ticks ten times faster than the server of the game (50 ms), and a round
// trip is as many ticks of it as it would be of the game, so a time is scaled by this
const SCALE = TICK_MS / 50;
const ROUND_TRIPS = [0, 100, 200, 400, 800];
const SCENARIOS = Number(process.env.LATENCY_SCENARIOS ?? 2400);
// PREDICT=0 works the ways out from the last place that the server said, as the client did before it
// predicted what the player does, to compare with
const PREDICT = process.env.PREDICT !== '0';
const SPACINGS = [0, 64, 32];
const MID_MOVE = new Set(['reclick', 'chain']);

const DETAIL = (process.env.LATENCY_REPORT ?? '').replace(/\.json$/, '') + '-cases.json';

describe.skipIf(process.env.LATENCY_REPORT === undefined)('walking with a connection that is slow', () => {
  it('counts the moves that end short for each round trip and each way of sending the way', async () => {
    const config = JSON.parse(readFileSync(path.join(ROOT, WORLD), 'utf8')).config as Record<string, number>;
    const speed = config['world.join.speed'] as number;
    const facts = readMapFacts();
    const scenarios = makeScenarios(SCENARIOS, facts, 77).filter((s) => MID_MOVE.has(s.category));
    const rows: Array<Record<string, unknown>> = [];
    const cases: unknown[] = [];
    for (const rtt of ROUND_TRIPS) {
      for (const spacing of SPACINGS) {
        // a server for each run, so that the characters of the runs before it are not in the way
        const server = await startServer(WORLD, `${TICK_MS}ms`);
        // after the last word of the server a step may still be on its way: a round trip twice over
        const graceMs = rtt * SCALE * 2 + 100;
        const latency = (i: number) => ({ oneWayMs: (rtt / 2) * SCALE, variation: 0.5, random: random(1000 + i) });
        const players = await Promise.all(
          Array.from({ length: PLAYERS }, (_, i) => Player.enter(server.url, `L${rtt}S${spacing}P${i}`, latency(i))),
        );
        for (const player of players) new ZoneReady().prepare(player.world);
        await sleep(1500);
        const first = players[0] as Player;
        const reach = new Reach(new Collision(first.zone() as ZoneModel), first.entity()?.radius ?? 0, facts.size);
        const outcomes: Outcome[] = [];
        await Promise.all(
          players.map(async (player, i) => {
            for (const scenario of scenarios.filter((s) => s.id % PLAYERS === i)) {
              outcomes.push(await runScenario(player, scenario, speed, reach, spacing, graceMs, PREDICT));
            }
          }),
        );
        const count = (kinds: readonly string[]) =>
          outcomes.filter((o) => o.findings.some((f) => kinds.includes(f.kind))).length;
        const stops = outcomes.flatMap((o) =>
          o.findings.flatMap((f) => (f.stop === undefined ? [] : [{ scenario: o.scenario.id, category: o.scenario.category, player: o.player, ...f.stop }])),
        );
        const causes: Record<string, number> = {};
        for (const stop of stops) causes[stop.cause] = (causes[stop.cause] ?? 0) + 1;
        const drifts = stops.map((s) => s.drift).sort((a, b) => a - b);
        rows.push({
          roundTripMs: rtt, spacing, scenarios: outcomes.length,
          predict: PREDICT,
          startDrift: driftsOf(outcomes),
          resends: outcomes.reduce((sum, o) => sum + o.resends, 0),
          scenariosThatResent: outcomes.filter((o) => o.resends > 0).length,
          endedShort: count(['stuck', 'stale-start']), otherFailures: count(FAILURES.filter((k) => k !== 'stuck')),
          causes, medianDrift: drifts[Math.floor(drifts.length / 2)] ?? 0,
        });
        cases.push({
          roundTripMs: rtt, spacing, stops,
          others: outcomes.flatMap((o) =>
            o.findings.filter((f) => f.stop === undefined && FAILURES.includes(f.kind)).map((f) => ({ scenario: o.scenario.id, kind: f.kind, detail: f.detail })),
          ),
        });
        writeFileSync(process.env.LATENCY_REPORT as string, JSON.stringify(rows, null, 2));
        writeFileSync(DETAIL, JSON.stringify(cases, null, 2));
        for (const player of players) player.connection.close();
        await server.stop();
      }
    }
    writeFileSync(process.env.LATENCY_REPORT as string, JSON.stringify(rows, null, 2));
    expect(rows.length).toBe(ROUND_TRIPS.length * SPACINGS.length);
  }, 1_800_000);
});

// driftsOf is how far the place that a way was worked out from was from the place the server began
// it from, over the ways where that could be told: how many, and the median, the 90th and the most.
function driftsOf(outcomes: readonly Outcome[]): { ways: number; median: number; p90: number; max: number } {
  const drifts = outcomes.flatMap((o) => (o.startDrift === undefined ? [] : [o.startDrift])).sort((a, b) => a - b);
  const at = (share: number): number => Math.round((drifts[Math.min(drifts.length - 1, Math.floor(drifts.length * share))] ?? 0) * 10) / 10;
  return { ways: drifts.length, median: at(0.5), p90: at(0.9), max: at(1) };
}
