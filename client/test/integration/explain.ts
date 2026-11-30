import { type Collision } from '../../src/world/collision.js';
import type { MoveRecord, SendRecord } from './player.js';
import type { Point } from '../../src/world/geometry.js';
import { simulate } from './simulate.js';

// Why a move that was given while the character was on its way stopped short of its end. The
// client planned the way from `clientStart`, the place it had read; the server began it from
// `serverStart`, where the character was when the command came. Both ways are worked out again
// with the rules of the server, so that the cause is told by what they do and not guessed.
export type Cause =
  // from the place of the server the way is blocked, from the place of the client it is not
  | 'stale-start'
  // the way is blocked from both places: the plan was not good even from where the client read
  | 'blocked-from-both'
  // steps of the way were told and they differ from what the rules of the client give: the rules are wrong
  | 'model-mismatch'
  // the client and the server began at the same place and the way is blocked
  | 'same-start-blocked'
  // no step that the server told is a step of the way: it made none, or has not told them yet
  | 'no-step';

export interface StopReport {
  cause: Cause;
  step: number;
  steps: number;
  clientStart: Point;
  serverStart: Point | undefined;
  // drift is how far the server's start is from the client's, in units and in ticks of walking
  drift: number;
  driftTicks: number;
  stop: Point;
  end: Point;
  shortfall: number;
  // segment is the part of the way (from 0 of `segments`) that the stop is on
  segment: number;
  segments: number;
  // wallClearance is the least margin, in units, added to the body that no longer fits at the stop
  wallClearance: number;
  fromServer: { stop: Point; reached: boolean };
  fromClient: { stop: Point; reached: boolean };
  way: Point[];
  // startIndex is which of the steps told after the last command is where the server began it, of `told`
  startIndex: number;
  // sends are the commands of the scenario: the tick last heard of when it was sent, the milliseconds
  // since the first, how many steps had been told, the first point and how many points
  sends: string[];
  // timeline is the last steps told, as tick:from>to, with a mark where two steps are in one tick
  timeline: string[];
  // agreement is how many of the steps that the server told are the ones the client works out, and the
  // first that is not (told by the server, worked out by the client)
  agreement: { matched: number; told: Point | undefined; expected: Point | undefined };
}

export function explainStop(
  collision: Collision,
  radius: number,
  speed: number,
  input: {
    step: number;
    steps: number;
    clientStart: Point;
    // seen is every step that the server told after the command was sent
    seen: readonly MoveRecord[];
    // every command of the scenario, and every step told since the first, to lay out what happened
    sends: readonly SendRecord[];
    told: readonly MoveRecord[];
    stop: Point;
    way: Point[];
  },
): StopReport {
  const { clientStart, seen, stop, way } = input;
  const found = startOfWay(collision, radius, speed, seen, way);
  const serverStart = seen.length === 0 ? 'none' : found.at === undefined ? 'unmatched' : found.at;
  const end = way[way.length - 1] as Point;
  const run = (start: Point) => {
    const steps = simulate(collision, start, way, speed, radius);
    const at = steps[steps.length - 1] ?? start;
    return { stop: at, reached: at.x === end.x && at.y === end.y };
  };
  const fromClient = run(clientStart);
  const start = typeof serverStart === 'object' ? serverStart : clientStart;
  const fromServer = run(start);
  const drift = typeof serverStart !== 'object' ? 0 : Math.hypot(serverStart.x - clientStart.x, serverStart.y - clientStart.y);
  let cause: Cause;
  if (serverStart === 'none' || serverStart === 'unmatched') cause = 'no-step';
  else if (!found.complete) cause = 'model-mismatch';
  else if (drift === 0) cause = 'same-start-blocked';
  else if (fromClient.reached) cause = 'stale-start';
  else cause = 'blocked-from-both';
  return {
    cause,
    step: input.step,
    steps: input.steps,
    clientStart,
    serverStart: typeof serverStart === 'object' ? serverStart : undefined,
    drift: Math.round(drift * 10) / 10,
    driftTicks: Math.round((drift / speed) * 10) / 10,
    stop,
    end,
    shortfall: Math.round(Math.hypot(end.x - stop.x, end.y - stop.y) * 10) / 10,
    segment: segmentOf(start, way, stop),
    segments: way.length,
    wallClearance: clearance(collision, stop, radius),
    fromServer,
    fromClient,
    way,
    startIndex: found.index,
    sends: input.sends.map((c, i) => {
      const first = input.sends[0] as SendRecord;
      return `#${i} heard-tick ${c.tick} +${Math.round(c.ms - first.ms)}ms plan ${c.planMs.toFixed(1)}ms told-before ${c.movesBefore} first (${c.points[0]?.x},${c.points[0]?.y}) of ${c.points.length}`;
    }),
    timeline: input.told.slice(-80).map((m, i, all) => {
      const prev = all[i - 1];
      const twice = prev !== undefined && prev.tick === m.tick ? ' DOUBLE' : '';
      const gap = prev !== undefined && m.tick - prev.tick > 1n ? ` GAP${m.tick - prev.tick}` : '';
      return `t${m.tick}:(${m.from.x},${m.from.y})>(${m.to.x},${m.to.y})${twice}${gap}`;
    }),
    agreement: { matched: found.matched, told: found.told, expected: found.expected },
  };
}

// Start is where the server began the way, found as the told step from which the rules of the client
// follow the most of the steps told after it (the steps right after the command was sent can still
// be of the move before it, which was on its way, so the first of them is not the start).
// `matched` is how many steps agree, `told` and `expected` the first steps that do not.
interface Start {
  index: number;
  at: Point | undefined;
  matched: number;
  complete: boolean;
  told: Point | undefined;
  expected: Point | undefined;
}

// whereTheServerBegan is the place the server began a way from, when the steps it told after the
// command are the ones that the rules of the client give from some place, and nothing otherwise.
export function whereTheServerBegan(
  collision: Collision,
  radius: number,
  speed: number,
  seen: readonly MoveRecord[],
  way: readonly Point[],
): Point | undefined {
  const found = startOfWay(collision, radius, speed, seen, way);
  return found.complete ? found.at : undefined;
}

function startOfWay(
  collision: Collision,
  radius: number,
  speed: number,
  seen: readonly MoveRecord[],
  way: readonly Point[],
): Start {
  let best: Start = { index: -1, at: undefined, matched: 0, complete: false, told: undefined, expected: undefined };
  for (let k = 0; k < seen.length; k++) {
    const start = (seen[k] as MoveRecord).from;
    const expected = simulate(collision, start, way as Point[], speed, radius);
    const told = seen.slice(k);
    let matched = 0;
    while (
      matched < told.length && matched < expected.length &&
      (told[matched] as MoveRecord).to.x === (expected[matched] as Point).x &&
      (told[matched] as MoveRecord).to.y === (expected[matched] as Point).y
    ) matched++;
    const complete = matched === told.length && matched === expected.length;
    if (matched > best.matched || (complete && !best.complete)) {
      best = { index: k, at: start, matched, complete, told: told[matched]?.to, expected: expected[matched] };
    }
    if (complete) break;
  }
  return best;
}

function clearance(collision: Collision, at: Point, radius: number): number {
  for (let margin = 1; margin <= 64; margin++) {
    if (!collision.freeForBody(at, radius + margin)) return margin;
  }
  return 64;
}

function segmentOf(start: Point, way: readonly Point[], at: Point): number {
  let best = 0;
  let bestDistance = Infinity;
  let from = start;
  for (const [i, to] of way.entries()) {
    const dx = to.x - from.x;
    const dy = to.y - from.y;
    const length2 = dx * dx + dy * dy;
    const t = length2 === 0 ? 0 : Math.max(0, Math.min(1, ((at.x - from.x) * dx + (at.y - from.y) * dy) / length2));
    const d = Math.hypot(from.x + t * dx - at.x, from.y + t * dy - at.y);
    if (d < bestDistance - 1e-9) {
      best = i;
      bestDistance = d;
    }
    from = to;
  }
  return best;
}
