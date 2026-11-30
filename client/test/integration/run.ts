import { Walking } from '../../src/app/walking.js';
import { Clock } from '../../src/predict/clock.js';
import { MoveRule } from '../../src/predict/moveRule.js';
import { Predictor } from '../../src/predict/predictor.js';
import type { Rule } from '../../src/predict/rule.js';
import { smoothingFor } from '../../src/predict/smoother.js';
import { StandRule } from '../../src/predict/standRule.js';
import { findPath } from '../../src/game/pathfinding.js';
import { Collision } from '../../src/world/collision.js';
import { sleep, until, type Player } from './player.js';
import type { Point } from '../../src/world/geometry.js';
import type { Scenario } from './scenarios.js';
import type { Reach } from './reach.js';
import { explainStop, whereTheServerBegan, type StopReport } from './explain.js';
import { simulate } from './simulate.js';

// What a scenario found. The first five are a mismatch between the client and the server, or a
// character that is stuck; the others are only told: `stale-start` is a stop of a move that was given while
// the character was on its way, from a place a few steps from where the client read it, which no
// rule that the client works out can foresee.
export type FindingKind =
  | 'stuck' | 'divergence' | 'no-motion' | 'refused' | 'planner-failed' | 'stale-start' | 'detour'
  | 'no-plan';

export const FAILURES: readonly FindingKind[] = [
  'stuck', 'divergence', 'no-motion', 'refused', 'planner-failed',
];

export interface Finding {
  kind: FindingKind;
  detail: string;
  // stop is told for a stop short of the end, with the cause worked out again
  stop?: StopReport;
}

export interface Outcome {
  scenario: Scenario;
  player: string;
  findings: Finding[];
  // length is how far the character was asked to go, in units, over all the steps
  length: number;
  // resends is how many times the client sent the character again to its destination because it
  // had stopped on the way (app/walking.ts), as it does in the game
  resends: number;
  // startDrift is how far, in units, the place that the last way was worked out from is from the
  // place the server began it from, when that can be told
  startDrift?: number;
}

// walkings is the Walking of each player: it keeps what it learned of the connection from one
// scenario to the next, as the one of the game does.
const walkings = new WeakMap<Player, Walking>();

// predictors is the prediction of what each player did, as the game has it.
const predictors = new WeakMap<Player, Predictor>();

function predictorOf(player: Player, speed: number): Predictor {
  let predictor = predictors.get(player);
  if (predictor === undefined) {
    const clock = new Clock(player.tickMs, () => player.connection.roundTripMs);
    const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule], [StandRule.kind, StandRule]]);
    // BIAS=0 leaves out the average of how late the server took the last commands, to compare with
    const biasKept = process.env.BIAS === '0' ? 0 : undefined;
    predictor = new Predictor(player.world, clock, rules, () => speed, player.tickMs, {
      smoothing: smoothingFor(player.settings.cellUnit),
      ...(biasKept === undefined ? {} : { biasKept }),
    });
    predictors.set(player, predictor);
  }
  return predictor;
}

const DETOUR_RATIO = 1.1;

// runScenario plays the clicks of a scenario with a player: the client works out the way as it
// does in the game, sends it, and the outcome is compared with what the server did.
export async function runScenario(
  player: Player,
  scenario: Scenario,
  speed: number,
  reach: Reach,
  spacing = 0,
  // graceMs is how long to go on looking after the character has stopped and the client has no more
  // to send it, for a step that was on its way to the client (a slow connection)
  graceMs = 0,
  // predict says whether the way is worked out from where the character will be when the command
  // arrives (the prediction of the game), or from the last place that the server said
  predict = true,
): Promise<Outcome> {
  const zone = player.zone();
  const entity = player.entity();
  if (zone === undefined || entity === undefined) throw new Error('the player is not in a zone');
  const collision = new Collision(zone);
  const radius = entity.radius;
  const findings: Finding[] = [];
  const at = (p: Point): string => `(${p.x},${p.y})`;
  let length = 0;
  let plan: Point[] = [];
  let mark = 0;
  let from: Point = player.position();
  let fromRest = false;
  const refusalsBefore = player.refusals.length;
  const sendsBefore = player.sends.length;
  const movesBefore = player.moves.length;
  let walking = walkings.get(player);
  if (walking === undefined) {
    walking = new Walking(player.tickMs);
    walkings.set(player, walking);
  }
  let resends = 0;
  const predictor = predict ? predictorOf(player, speed) : undefined;
  const startOfNext = (): Point => {
    predictor?.update(performance.now());
    return predictor?.startOfNext(performance.now()) ?? player.position();
  };
  const send = (points: Point[], planMs: number): void => {
    const seq = player.send(points, planMs);
    predictor?.sent('moveTo', { points }, seq, performance.now());
  };
  // settle waits until the character has stopped and the client has no more to send it: a character
  // that is not at its destination is sent there again, as the game does
  const settle = async (): Promise<void> => {
    const deadline = Date.now() + 60_000;
    for (;;) {
      await player.waitStopped(60_000);
      const self = player.entity();
      const destination = self === undefined ? undefined : (walking as Walking).update(self, performance.now());
      if (destination !== undefined) {
        const started = performance.now();
        const again = findPath(zone, startOfNext(), destination, radius, speed, {
          maxPoints: player.settings.maxMovePoints, spacing,
        });
        if (again.length > 0) {
          resends++;
          send(again, performance.now() - started);
        }
      } else if (!(walking as Walking).active || Date.now() > deadline) {
        const told = player.moves.length;
        await sleep(graceMs);
        if (player.moves.length === told || Date.now() > deadline) return;
      }
      await sleep(player.tickMs);
    }
  };

  for (const [index, step] of scenario.steps.entries()) {
    if (step.afterTicks === undefined) await settle();
    else await sleep(step.afterTicks * player.tickMs);
    from = startOfNext();
    const target = step.target(player);
    const planStart = performance.now();
    const planned = findPath(zone, from, target, radius, speed, { maxPoints: player.settings.maxMovePoints, spacing });
    const planMs = performance.now() - planStart;
    // a point where the body fits, in the same piece of the map as the character, must be reached
    const last = planned[planned.length - 1];
    if (collision.freeForBody(target, radius) && reach.connected(from, target) &&
        (last === undefined ? Math.hypot(target.x - from.x, target.y - from.y) > 1 : last.x !== target.x || last.y !== target.y)) {
      findings.push({
        kind: 'planner-failed',
        detail: `step ${index}: from ${at(from)} to ${at(target)}, which can be reached, the client's way ${last === undefined ? 'is empty' : `ends at ${at(last)}`}`,
      });
    }
    if (planned.length === 0) {
      findings.push({ kind: 'no-plan', detail: `step ${index}: from ${at(from)} to ${at(target)}` });
      continue;
    }
    plan = planned;
    fromRest = step.afterTicks === undefined;
    mark = player.moves.length;
    let previous = from;
    for (const point of plan) {
      length += Math.hypot(point.x - previous.x, point.y - previous.y);
      previous = point;
    }
    send(plan, planMs);
    walking.begin(plan[plan.length - 1] as Point, performance.now());
    try {
      await until(() => player.moves.length > mark, 'the first step', 3_000);
    } catch {
      const end = plan[plan.length - 1] as Point;
      // a way that ends where the character is, or is blocked at once, makes no step
      const blocked = !collision.go(from, plan[0] as Point, radius).moved;
      if (!blocked && (end.x !== from.x || end.y !== from.y)) {
        findings.push({ kind: 'no-motion', detail: `step ${index}: from ${at(from)}, way ${JSON.stringify(plan)}` });
      }
    }
  }
  if (plan.length === 0) return { scenario, player: nameOf(player), findings, length, resends };

  await settle();
  const began = whereTheServerBegan(collision, radius, speed, player.moves.slice(mark), plan);
  const startDrift = began === undefined ? undefined : Math.hypot(began.x - from.x, began.y - from.y);
  const end = plan[plan.length - 1] as Point;
  const final = player.position();
  // a click while the character is on its way is worked out from where the client read it, a few
  // steps behind where the character is when the command reaches the server
  const midMove = scenario.steps[scenario.steps.length - 1]?.afterTicks !== undefined;
  if (final.x !== end.x || final.y !== end.y) {
    const stop = explainStop(collision, radius, speed, {
      step: scenario.steps.length - 1,
      steps: scenario.steps.length,
      clientStart: from,
      seen: player.moves.slice(mark),
      sends: player.sends.slice(sendsBefore),
      told: player.moves.slice(Math.max(0, movesBefore - 2)),
      stop: final,
      way: plan,
    });
    findings.push({
      stop,
      kind: midMove ? 'stale-start' : 'stuck',
      detail: `${trace(player, mark)} stopped at ${at(final)}, the way ended at ${at(end)} (${Math.hypot(end.x - final.x, end.y - final.y).toFixed(1)} short): from ${at(from)}, way ${JSON.stringify(plan)}`,
    });
  }
  // a way that was sent again is not the one that its first step started: it is not compared
  const single = scenario.steps.length === 1 && fromRest && resends === 0;
  if (single && player.moves.length > mark) {
    const start = (player.moves[mark] as { from: Point }).from;
    const expected = simulate(collision, start, plan, speed, radius);
    // the steps by their ticks: a client that is given a state in the middle of a walk (what it
    // subscribes to moved) is not given the steps that the state holds
    const told = player.moves.slice(mark);
    const base = (told[0] as { tick: bigint }).tick;
    const seen: Array<Point | undefined> = [];
    for (const m of told) seen[Number(m.tick - base)] = m.to;
    const first = firstDifference(expected, seen, Number(player.lastStateTick - base));
    if (first !== undefined) {
      findings.push({
        kind: 'divergence',
        detail: `step ${first} of ${seen.length} (client works out ${expected.length}): the client says ${expected[first] ? at(expected[first]) : 'a stop'}, the server went to ${seen[first] ? at(seen[first] as Point) : 'a stop'}; started at ${at(start)}, way ${JSON.stringify(plan)}`,
      });
    }
  }
  if (single && collision.sees(from, end, radius) && plan.length > 1) {
    const straight = Math.hypot(end.x - from.x, end.y - from.y);
    if (length / Math.max(straight, 1) > DETOUR_RATIO) {
      findings.push({
        kind: 'detour',
        detail: `a straight line from ${at(from)} to ${at(end)} is clear, the way is ${(length / straight).toFixed(2)} times as long (${plan.length} points)`,
      });
    }
  }
  const refused = player.refusals.length - refusalsBefore;
  if (refused > 0) findings.push({ kind: 'refused', detail: `${refused} refusals, codes ${player.refusals.slice(refusalsBefore)}` });
  return { scenario, player: nameOf(player), findings, length, resends, ...(startDrift === undefined ? {} : { startDrift }) };
}

// trace is a few of the steps that the server told, as ticks and places: the last before the way was
// sent, the first after, and the last.
function trace(player: Player, mark: number): string {
  const show = (m: { tick: bigint; to: Point }): string => `${m.tick}:(${m.to.x},${m.to.y})`;
  const moves = player.moves;
  return `[before ${moves.slice(Math.max(0, mark - 2), mark).map(show).join(' ')} | after ${moves.slice(mark, mark + 5).map(show).join(' ')} | last ${moves.slice(-2).map(show).join(' ')}]`;
}

// firstDifference is the first step at which the two ways differ: a step that the second does not
// know, inside it, is a step that the client was not told, and is not compared.
function firstDifference(
  a: readonly Point[], b: ReadonlyArray<Point | undefined>, unknownUntil: number,
): number | undefined {
  const n = Math.max(a.length, b.length);
  for (let i = 0; i < n; i++) {
    const x = a[i];
    const y = b[i];
    // the steps up to the tick of the last state are in the state, and were not given one by one
    if (i <= unknownUntil || (i < b.length && y === undefined && x !== undefined)) continue;
    if (x === undefined || y === undefined || x.x !== y.x || x.y !== y.y) return i;
  }
  return undefined;
}

function nameOf(player: Player): string {
  return player.entity()?.character?.name ?? '?';
}
