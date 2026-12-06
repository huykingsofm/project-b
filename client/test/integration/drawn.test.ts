import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { Player, sleep } from './player.js';
import { startServer, type RunningServer } from './server.js';
import { ZoneReady } from '../../src/app/zoneReady.js';
import { facingOfMove, steadyFacing } from '../../src/game/facing.js';
import { findPath } from '../../src/game/pathfinding.js';
import { Clock } from '../../src/predict/clock.js';
import { MoveRule } from '../../src/predict/moveRule.js';
import { Predictor } from '../../src/predict/predictor.js';
import type { Rule } from '../../src/predict/rule.js';
import { smoothingFor } from '../../src/predict/smoother.js';
import { StandRule } from '../../src/predict/standRule.js';
import type { Point } from '../../src/world/geometry.js';
import { roundedPerTick } from '../../src/world/collision.js';

// What the player sees: the character as it is drawn, frame by frame (one every 16 ms, as at 60 frames
// a second), on walks that the real server makes in real time (a tick of 50 ms) on the village, with its
// houses and trees in the way. A walk that comes to its end must not slow down on the way (it goes at
// its speed to the end and stops), and the character must not turn back and forth.

const WORLD = 'test/world-test-big.json';
const FRAME_MS = 16;

let server: RunningServer;

beforeAll(async () => {
  server = await startServer(WORLD, '50ms');
}, 180_000);

afterAll(async () => {
  await server.stop();
});

interface Frame {
  at: number;
  x: number;
  y: number;
  heading?: Point;
}

describe('the character as it is drawn on walks of the real server', () => {
  it('goes at its speed to the end of each walk and stops, and does not turn back and forth', async () => {
    const player = await Player.enter(server.url, 'Seen');
    new ZoneReady().prepare(player.world);
    await sleep(1500);
    const zone = player.zone();
    const self = player.entity();
    if (zone === undefined || self === undefined) throw new Error('the player is not in a zone');
    const speedPerSecond = self.character?.stats.walkSpeedPerSecond ?? 0;
    const full = roundedPerTick(speedPerSecond, player.tickMs) / player.tickMs; // units a millisecond
    const clock = new Clock(player.tickMs, () => player.connection.roundTripMs);
    const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule], [StandRule.kind, StandRule]]);
    const predictor = new Predictor(player.world, clock, rules, () => speedPerSecond, player.tickMs, {
      smoothing: smoothingFor(player.settings.cellUnit),
    });

    // the clicks: round the square, a long way and a short one, in the open and by the houses
    const clicks: Point[] = [
      { x: 400, y: 0 }, { x: 300, y: 300 }, { x: -500, y: 250 }, { x: 0, y: -600 }, { x: 250, y: 120 },
      { x: -300, y: -350 }, { x: 650, y: -200 }, { x: -150, y: 500 }, { x: 80, y: 40 }, { x: -700, y: 0 },
    ];
    const walked: string[] = [];
    for (const [index, click] of clicks.entries()) {
      const from = player.position();
      const target = { x: Math.round(from.x + click.x), y: Math.round(from.y + click.y) };
      predictor.update(performance.now());
      const start = predictor.startOfNext(performance.now()) ?? from;
      const points = findPath(zone, start, target, self.radius, speedPerSecond, {
        maxPoints: player.settings.maxMovePoints,
      });
      if (points.length === 0) continue;
      const frames: Frame[] = [];
      const timer = setInterval(() => {
        const now = performance.now();
        predictor.update(now);
        const shown = predictor.presented();
        if (shown !== undefined) {
          frames.push({ at: now, x: shown.x, y: shown.y, ...(shown.heading === undefined ? {} : { heading: shown.heading }) });
        }
      }, FRAME_MS);
      const seq = player.send(points, 0);
      predictor.sent('moveTo', { points }, seq, performance.now());
      await sleep(300);
      await player.waitStopped(60_000);
      await sleep(500);
      clearInterval(timer);

      // the speed of each frame, in units a millisecond: the time between frames is what the timer made
      const speeds = frames.slice(1).map((frame, i) => {
        const before = frames[i] as Frame;
        return { at: frame.at, speed: Math.hypot(frame.x - before.x, frame.y - before.y) / (frame.at - before.at) };
      });
      const firstGo = speeds.findIndex((s) => s.speed > 0.05 * full);
      let lastGo = speeds.length - 1;
      while (lastGo > 0 && (speeds[lastGo]?.speed ?? 0) <= 0.05 * full) lastGo--;
      const label = `walk ${index} by ${points.length} points`;
      expect(firstGo, `${label}: the character never moved`).toBeGreaterThanOrEqual(0);

      // it does not slow down as it comes to the end: of the frames before the last two, in the last
      // 400 ms of the walk, at most one is under 40% of its speed (a frame that came late, or a turn)
      const lastMs = (speeds[lastGo] as { at: number }).at;
      const approach = speeds.slice(firstGo, lastGo - 1).filter((s) => lastMs - s.at <= 400);
      const slow = approach.filter((s) => s.speed < 0.4 * full);
      expect(slow.length, `${label}: ${approach.map((s) => (s.speed / full).toFixed(2)).join(' ')} of its speed`).toBeLessThanOrEqual(1);
      // and it stops: the frame after the last one that goes may take the rest of the way, any share
      // of a frame at its speed, and no frame after it moves (no crawl of small steps)
      const crawl = speeds.slice(lastGo + 2).filter((s) => s.speed > 0.005);
      expect(crawl.length, `${label}: it creeps after it has stopped`).toBe(0);

      // the way it looks: no turn that goes back within 200 ms, and no more turns than the way needs
      const first = frames.find((frame) => frame.heading !== undefined)?.heading;
      let facing = first === undefined ? 0 : (facingOfMove(first.x, first.y) ?? 0);
      const turns: Array<{ at: number; from: number }> = [];
      let back = 0;
      for (const frame of frames) {
        const now = frame.heading === undefined ? facing : steadyFacing(facing, frame.heading.x, frame.heading.y);
        if (now !== facing) {
          const last = turns[turns.length - 1];
          if (last !== undefined && now === last.from && frame.at - last.at <= 200) back++;
          turns.push({ at: frame.at, from: facing });
          facing = now;
        }
      }
      expect(back, `${label}: it turns back within 200 ms`).toBe(0);
      expect(turns.length, `${label}: it turns ${turns.length} times`).toBeLessThanOrEqual(points.length * 3 + 4);
      walked.push(`${label}: ${turns.length} turns`);
    }
    expect(walked.length, 'the walks that were made').toBeGreaterThanOrEqual(7);
  }, 240_000);
});
