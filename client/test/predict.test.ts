import { describe, expect, it } from 'vitest';
import { Clock } from '../src/predict/clock.js';
import { MoveRule } from '../src/predict/moveRule.js';
import { Predictor } from '../src/predict/predictor.js';
import type { Rule } from '../src/predict/rule.js';
import { smoothingFor } from '../src/predict/smoother.js';
import { steadyFacing } from '../src/game/facing.js';
import { Collision } from '../src/world/collision.js';
import { newWalk, stepWalk, walkDone } from '../src/world/walk.js';
import { StandRule } from '../src/predict/standRule.js';
import { WorldModel, ZoneLayerModel, type Entity } from '../src/world/model.js';
import { CELL, zoneOf } from './helpers.js';

const SMOOTHING = smoothingFor(CELL);

const TICK = 50;
const SPEED = 10;
const ROUND_TRIP = 100;
const ZONE_ID = 7n;

// A world with an open zone of 40 by 40 tiles and the player's character at (1000, 1000), and the
// server at tick 100 as of the time 1000 on the clock of the client, with a round trip of 100 ms: the
// server is at tick 101 as the client reads it, and a command sent at 1000 takes effect in tick 103.
function started() {
  const world = new WorldModel();
  world.zones.set(ZONE_ID, zoneOf(40, 40, []));
  const layer = new ZoneLayerModel();
  layer.zoneId = ZONE_ID;
  layer.viewerCharacterId = 101n;
  layer.viewerEntityId = 1n;
  const self: Entity = { id: 1n, x: 1000, y: 1000, radius: 12, facing: 0, dead: false };
  layer.entities.set(1n, self);
  layer.tick = 100;
  layer.tickAt = 1000;
  world.zoneLayers.set(1n, layer);
  const clock = new Clock(TICK, () => ROUND_TRIP);
  const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule], [StandRule.kind, StandRule]]);
  const predictor = new Predictor(world, clock, rules, () => SPEED, TICK, { smoothing: SMOOTHING });
  predictor.update(1000);
  return { world, layer, self, predictor, clock };
}

// drawn is where the character is drawn at a time, after the frames from `since` to then, one every
// 10 ms: the Smoother follows the prediction frame by frame, as it does in the game
function drawn(predictor: Predictor, now: number, since = now) {
  for (let at = since; at < now; at += 10) predictor.update(at);
  predictor.update(now);
  return predictor.presented();
}

const east = (to: number) => ({ points: [{ x: to, y: 1000 }] });

// the server tells a step of the player's character in a tick
function told(layer: ZoneLayerModel, self: Entity, tick: number, x: number, y = 1000): void {
  layer.trail.push({ tick, x, y, fromX: self.x, fromY: self.y });
  self.x = x;
  self.y = y;
  if (tick > layer.tick) layer.tick = tick;
}

describe('Clock', () => {
  it('knows the tick that the server is at, a one-way delay after the frame, and when a command arrives', () => {
    const clock = new Clock(TICK, () => ROUND_TRIP);
    expect(clock.known).toBe(false);

    clock.note(100, 1000);

    expect(clock.known).toBe(true);
    expect(clock.tickAt(1000)).toBe(101);
    expect(clock.tickAt(1100)).toBe(103);
    expect(clock.arrivalTick(1000)).toBe(103);
  });

  it('forgets the tick when it is reset, and takes the next frame whatever its tick', () => {
    const clock = new Clock(TICK, () => 0);
    clock.note(100, 1000);
    clock.reset();
    expect(clock.known).toBe(false);
    clock.note(5, 2000);

    expect(clock.tickAt(2000)).toBe(5);
  });

  it('takes the latest frame and ignores an older one', () => {
    const clock = new Clock(TICK, () => 0);
    clock.note(100, 1000);
    clock.note(90, 1200);

    expect(clock.tickAt(1000)).toBe(100);
  });
});

describe('Predictor', () => {
  it('draws the character along a move at once, before the server has said a thing', () => {
    const { predictor } = started();
    drawn(predictor, 1000);

    expect(predictor.sent('moveTo', east(1500), 1, 1000)).toBe(true);

    // the command takes effect in tick 103, which is at 1100 on the clock of the client
    expect(drawn(predictor, 1040, 1000)).toMatchObject({ x: 1000, y: 1000, moving: false });
    expect(drawn(predictor, 1200, 1090)?.x).toBeCloseTo(1030, -1);
    expect(drawn(predictor, 1500, 1200)?.x).toBeCloseTo(1090, -1);
  });

  it('tells the pace of the prediction, even from tick to tick, while it goes, and none when it stands', () => {
    const { predictor } = started();
    drawn(predictor, 1000);
    expect(predictor.presented()?.pace).toBeUndefined();
    predictor.sent('moveTo', east(1500), 1, 1000);
    drawn(predictor, 1150, 1000);
    for (let now = 1160; now < 1400; now += 13) {
      expect(drawn(predictor, now)?.pace).toBeCloseTo(SPEED / TICK, 9);
    }
  });

  it('says where the character will be when the next command arrives, to plan the way from', () => {
    const { predictor } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);

    // a command sent at 1200 arrives in tick 107: the character has gone 4 ticks, from tick 103
    expect(predictor.startOfNext(1200)).toEqual({ x: 1040, y: 1000 });
    // with no move, it is where it stands
    expect(started().predictor.startOfNext(1200)).toEqual({ x: 1000, y: 1000 });
  });

  it('keeps a stand that the server worked out after the step of its tick, and stays where the server put the character', () => {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1500), 1, 1000);
    predictor.sent('stand', {}, 2, 1200);
    for (let tick = 103; tick <= 107; tick++) told(layer, self, tick, 1000 + (tick - 102) * SPEED);
    layer.resolved.push({ seq: 1, tick: 103, entityIds: [], refusedByActivityKind: 0 });
    layer.resolved.push({ seq: 2, tick: 107, entityIds: [], refusedByActivityKind: 0 });
    layer.resolvedCount = 2;
    layer.tickAt = 1250;

    // the server made the step of tick 107 and then stopped: the character stays at 1050
    const end = drawn(predictor, 3000, 1300);
    expect(end?.x).toBeCloseTo(1050, 0);
    expect(end?.moving).toBe(false);
  });

  it('keeps the move when the server says that it took effect in the tick that was predicted', () => {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1500), 1, 1000);
    const before = drawn(predictor, 1250, 1000);

    told(layer, self, 103, 1010);
    told(layer, self, 104, 1020);
    layer.resolved.push({ seq: 1, tick: 103, entityIds: [], refusedByActivityKind: 0 });
    layer.resolvedCount = 1;
    layer.tickAt = 1200;
    const after = drawn(predictor, 1260, 1250);

    // it went on at about its speed: 10 ms is 2 units
    expect((after?.x ?? 0) - (before?.x ?? 0)).toBeCloseTo(2, 0);
  });

  it('takes the difference away by walking, with no jump and never going back, when the move was late', () => {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1500), 1, 1000);
    const was = drawn(predictor, 1250, 1000)?.x ?? 0;

    // the server took it a tick later than predicted: the move is 10 units behind
    told(layer, self, 104, 1010);
    layer.resolved.push({ seq: 1, tick: 104, entityIds: [], refusedByActivityKind: 0 });
    layer.resolvedCount = 1;
    layer.tickAt = 1200;
    const atAck = drawn(predictor, 1250)?.x ?? 0; // the frame in which the ack is taken
    let last = atAck;
    let furthestBack = 0;
    for (let now = 1260; now <= 1700; now += 10) {
      const x = drawn(predictor, now)?.x ?? 0;
      furthestBack = Math.min(furthestBack, x - last);
      last = x;
    }

    expect(Math.abs(atAck - was)).toBeLessThan(1); // no jump at the ack
    expect(furthestBack).toBeGreaterThanOrEqual(0); // never a step back while it walks
    // after a while it is where the move says: tick 104 is 1010, and the move goes a step a tick
    const expected = 1000 + 10 * (predictorTickAt(1700) - 104 + 1);
    expect(last).toBeCloseTo(expected, -1); // a few units behind: what is left of the difference
  });

  it('draws the character where the truth puts it at once when the prediction was far off', () => {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(2000), 1, 1000);
    // the character is drawn 18 steps along, and the server says that it took effect in tick 120,
    // so its first step is the only one that it has made
    expect(drawn(predictor, 1950, 1000)?.x).toBeGreaterThan(1150);
    told(layer, self, 120, 1010);
    layer.resolved.push({ seq: 1, tick: 120, entityIds: [], refusedByActivityKind: 0 });
    layer.resolvedCount = 1;
    layer.tickAt = 1900;

    // that is farther than two tiles, so it is not walked: in the next frame the character is where
    // the move says, which is two steps and a bit after the first (the server is at tick 122)
    expect(drawn(predictor, 1960, 1950)?.x).toBeCloseTo(1032, -1);
  });

  it('forgets a move that the server never said took effect, and goes back to the truth', () => {
    const { predictor } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1500), 1, 1000);
    expect(drawn(predictor, 1300, 1000)?.x).toBeGreaterThan(1000);

    // nothing came: the move is dropped, and the character is walked back to where it stood
    const end = drawn(predictor, 12_000, 1300);

    expect(end).toMatchObject({ x: 1000, y: 1000, moving: false });
  });

  it('forgets a move whose end the truth has gone past', () => {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1020), 1, 1000);
    told(layer, self, 103, 1010);
    told(layer, self, 104, 1020);
    layer.resolved.push({ seq: 1, tick: 103, entityIds: [], refusedByActivityKind: 0 });
    layer.resolvedCount = 1;

    // nothing is left to predict: the character stands where the server put it
    const end = drawn(predictor, 1600, 1000);
    expect(end?.x).toBeCloseTo(1020, 0);
    expect(end?.moving).toBe(false);
  });

  it('takes a move that the truth contradicts for wrong, and draws what the server said', () => {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1500), 1, 1000);
    // the server stopped the character at once: a step was blocked
    told(layer, self, 103, 1004);
    layer.resolved.push({ seq: 1, tick: 103, entityIds: [], refusedByActivityKind: 0 });
    layer.resolvedCount = 1;

    expect(drawn(predictor, 3000, 1300)?.x).toBeCloseTo(1004, 0);
  });

  it('predicts a stand as an order that stops a move', () => {
    const { predictor } = started();
    drawn(predictor, 1000);
    predictor.sent('moveTo', east(1500), 1, 1000);
    // it takes effect in tick 107, after the step that the character makes in that tick: it stops at 1050
    predictor.sent('stand', {}, 2, 1200);

    const end = drawn(predictor, 2400, 1000);
    expect(end?.x).toBeCloseTo(1050, 0);
    expect(end?.moving).toBe(false);
  });

  it('does not predict a kind that has no rule, nor before the server has been heard', () => {
    const { predictor, clock } = started();
    expect(predictor.sent('somethingNew', {}, 1, 1000)).toBe(false);

    const silent = started();
    silent.layer.tick = 0; // nothing of the zonelayer has been told yet
    const unheard = new Predictor(silent.world, new Clock(TICK, () => 0), new Map(), () => SPEED, TICK, { smoothing: SMOOTHING });
    expect(unheard.sent('moveTo', east(1500), 1, 1000)).toBe(false);
    expect(drawn(unheard, 1000)).toBeUndefined();
    expect(clock.known).toBe(true);
  });

  it('follows a speed that changes: the move is worked out with the speed at the time', () => {
    const { world, clock } = started();
    let speed = 10;
    const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule]]);
    const predictor = new Predictor(world, clock, rules, () => speed, TICK, { smoothing: SMOOTHING });
    drawn(predictor, 1000);

    speed = 14;
    predictor.sent('moveTo', east(1500), 1, 1000);

    // the move is 14 units a tick: tick 103 is at 1014
    expect(predictor.stateAt(103)).toEqual({ x: 1014, y: 1000 });
  });
});

describe('Predictor when the player goes to another zonelayer', () => {
  it('forgets the clock and the moves of the one it left, and draws the character where the new one puts it', () => {
    const { world, layer, predictor, clock } = started();
    predictor.sent(MoveRule.kind, east(1500), 1, 1000);
    expect(drawn(predictor, 1200, 1000)?.moving).toBe(true);

    // another zonelayer, whose ticks are far behind those of the one that was left
    world.zoneLayers.delete(1n);
    layer.viewerCharacterId = 0n;
    const next = new ZoneLayerModel();
    next.zoneId = ZONE_ID;
    next.viewerCharacterId = 101n;
    next.viewerEntityId = 2n;
    next.entities.set(2n, { id: 2n, x: 500, y: 500, radius: 12, facing: 0, dead: false });
    next.tick = 5;
    next.tickAt = 1300;
    world.zoneLayers.set(2n, next);
    const at = drawn(predictor, 1310, 1300);

    expect(clock.tickAt(1300)).toBe(6);
    expect(at?.x).toBe(500);
    expect(at?.y).toBe(500);
    expect(at?.moving).toBe(false);
  });
});

describe('Predictor and the arrival of a command', () => {
  // each command is taken `late` ticks after it was worked out to arrive
  function commands(late: number, count: number) {
    const { predictor, layer, self } = started();
    drawn(predictor, 1000);
    const starts: number[] = [];
    for (let i = 1; i <= count; i++) {
      const now = 1000 + i * 1000;
      layer.tick = 100 + i * 20;
      layer.tickAt = now - 50;
      predictor.update(now - 10);
      predictor.sent('moveTo', east(1000 + i), i, now);
      const start = predictor.startOfNext(now) ?? { x: 0, y: 0 };
      starts.push(start.x);
      // the server took it `late` ticks after the tick that was worked out without the bias
      const arrival = new Clock(TICK, () => ROUND_TRIP);
      arrival.note(layer.tick, layer.tickAt);
      layer.resolved.push({ seq: i, tick: arrival.arrivalTick(now) + late, entityIds: [], refusedByActivityKind: 0 });
      layer.resolvedCount = i;
      told(layer, self, arrival.arrivalTick(now) + late, 1000 + i);
      predictor.update(now + 10);
    }
    return predictor;
  }

  it('learns that the server takes a command later than worked out, from the last commands', () => {
    expect(commands(1, 8).arrivalBiasTicks).toBeCloseTo(1, 5);
    expect(commands(-1, 8).arrivalBiasTicks).toBeCloseTo(-1, 5);
    expect(commands(0, 8).arrivalBiasTicks).toBeCloseTo(0, 5);
  });

  it('knows nothing before a command was told of, and forgets what is older than the last few', () => {
    expect(started().predictor.arrivalBiasTicks).toBe(0);

    const { world, clock, layer, self } = started();
    const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule]]);
    const predictor = new Predictor(world, clock, rules, () => SPEED, TICK, { smoothing: SMOOTHING, biasKept: 2 });
    predictor.update(1000);
    for (const [i, late] of [3, 3, 0, 0].entries()) {
      const now = 1000 + (i + 1) * 1000;
      layer.tick = 100 + (i + 1) * 20;
      layer.tickAt = now - 50;
      predictor.update(now - 10);
      predictor.sent('moveTo', east(1000), i + 1, now);
      const arrival = new Clock(TICK, () => ROUND_TRIP);
      arrival.note(layer.tick, layer.tickAt);
      layer.resolved.push({ seq: i + 1, tick: arrival.arrivalTick(now) + late, entityIds: [], refusedByActivityKind: 0 });
      layer.resolvedCount = i + 1;
      told(layer, self, arrival.arrivalTick(now) + late, 1000);
      predictor.update(now + 10);
    }

    // only the last two commands count: both were on time
    expect(predictor.arrivalBiasTicks).toBeCloseTo(0, 5);
  });
});

// predictorTickAt is the tick that the clock of these tests gives for a time: the server is at tick
// 100 at 1000, and a one-way delay of 50 ms ahead of that.
function predictorTickAt(now: number): number {
  return 100 + (now - 1000 + ROUND_TRIP / 2) / TICK;
}

describe('Predictor at the end of a walk', () => {
  it('does not slow down as it comes to the end of its way: the last short step goes at full speed and stands', () => {
    for (const rest of [10, 7, 4, 1]) {
      const { predictor, layer, self } = started();
      predictor.update(1000);
      const end = 1000 + 200 - (10 - rest); // 19 whole steps and a short one of `rest` units
      predictor.sent('moveTo', east(end), 1, 1000);
      // the server does as predicted: the move took effect in tick 103, and it tells a step of 10 units
      // for each tick as the time of the tick comes
      layer.resolved.push({ seq: 1, tick: 103, entityIds: [], refusedByActivityKind: 0 });
      layer.resolvedCount = 1;
      let x = 1000;
      let tick = 103;
      const speeds: number[] = [];
      let last = 1000;
      for (let now = 1000; now <= 2500; now += 16) {
        while (tick <= 100 + (now - 1000) / TICK - 1 && x < end) {
          const next = Math.min(end, x + SPEED);
          told(layer, self, tick, next);
          layer.tickAt = now;
          x = next;
          tick++;
        }
        predictor.update(now);
        const at = predictor.presented()?.x ?? last;
        speeds.push(at - last);
        last = at;
      }
      let stop = speeds.length - 1;
      while (stop > 0 && (speeds[stop] ?? 0) <= 1e-6) stop--;
      // the 15 frames before the last two of the walk are frames of full speed (3.2 units in 16 ms): it
      // goes at its speed to the end and stops, it does not creep
      const full = (SPEED / TICK) * 16;
      for (const step of speeds.slice(stop - 16, stop - 1)) {
        expect(step, `rest ${rest}: ${speeds.slice(stop - 16, stop + 2)}`).toBeGreaterThan(full * 0.45);
      }
      expect(speeds.slice(stop + 1).every((step) => step === 0)).toBe(true);
      expect(last).toBeCloseTo(end, 5);
      // the whole of the last short step is done within one tick and a frame of the end of the walk
      expect(speeds.slice(stop - 5, stop + 1).reduce((sum, step) => sum + step, 0)).toBeGreaterThan(rest - 0.01);
    }
  });

  it('tells the way of the walk, whole and steady, and no way when the prediction stands', () => {
    const { predictor } = started();
    drawn(predictor, 1000);
    expect(predictor.presented()?.heading).toBeUndefined();
    predictor.sent('moveTo', { points: [{ x: 1000, y: 1400 }] }, 1, 1000);
    const going = drawn(predictor, 1300, 1000);

    expect(going?.heading?.x).toBe(0);
    expect(going?.heading?.y).toBeGreaterThan(0);
    const done = drawn(predictor, 3000, 1300);
    expect(done?.heading).toBeUndefined();
  });
});

describe('Predictor when the server mends the prediction on a slant walk', () => {
  it('goes on with no jump, never back, and does not turn back and forth while the difference is taken away', () => {
    for (const late of [0, 1, 2, -1]) {
      const { predictor, layer, self } = started();
      predictor.update(1000);
      const to = { x: 1400, y: 1200 };
      predictor.sent('moveTo', { points: [to] }, 1, 1000);
      // the server took the move `late` ticks after the tick that was predicted (103), and tells a step
      // of 10 units along the line, a whole position, for each tick as the time of the tick comes
      const first = 103 + late;
      layer.resolved.push({ seq: 1, tick: first, entityIds: [], refusedByActivityKind: 0 });
      layer.resolvedCount = 1;
      const length = Math.hypot(to.x - 1000, to.y - 1000);
      // the positions that the walk of the server makes, one for each tick
      const collision = new Collision(zoneOf(40, 40, []));
      const way = [{ x: 1000, y: 1000 }];
      for (let state = newWalk([to]), here = way[0] as { x: number; y: number }; !walkDone(state); ) {
        const step = stepWalk(collision, state, here, SPEED, 12);
        state = step.walk;
        const end = step.path[step.path.length - 1];
        if (end === undefined) break;
        here = end;
        way.push(end);
      }
      const at = (k: number) => way[Math.min(k, way.length - 1)] as { x: number; y: number };
      let k = 1;
      let tick = first;
      const frames: Array<{ x: number; y: number; heading?: { x: number; y: number } }> = [];
      for (let now = 1000; now <= 1600; now += 16) {
        while (tick <= 100 + (now - 1000) / TICK - 1 && k < way.length) {
          const p = at(k);
          told(layer, self, tick, p.x, p.y);
          layer.tickAt = now;
          k++;
          tick++;
        }
        predictor.update(now);
        const shown = predictor.presented();
        if (shown !== undefined) frames.push({ x: shown.x, y: shown.y, ...(shown.heading === undefined ? {} : { heading: shown.heading }) });
      }
      const label = `the move took effect ${late} ticks after the predicted tick`;
      const dir = { x: (to.x - 1000) / length, y: (to.y - 1000) / length };
      let previous: number | undefined;
      let facing = 0;
      let changes = 0;
      for (let i = 1; i < frames.length; i++) {
        const a = frames[i - 1] as { x: number; y: number };
        const b = frames[i] as { x: number; y: number; heading?: { x: number; y: number } };
        const step = (b.x - a.x) * dir.x + (b.y - a.y) * dir.y;
        expect(step, `${label}: frame ${i} goes back`).toBeGreaterThanOrEqual(-1e-9);
        // the speed does not jump from one frame to the next by more than half of the full one
        if (previous !== undefined && step > 0.01 && previous > 0.01) {
          expect(Math.abs(step - previous), `${label}: frame ${i} jumps in speed (${previous} to ${step})`).toBeLessThan(1.6);
        }
        previous = step;
        const looks = b.heading === undefined ? facing : steadyFacing(facing, b.heading.x, b.heading.y);
        if (looks !== facing) changes++;
        facing = looks;
      }
      expect(changes, `${label}: the character turns ${changes} times on a straight way`).toBeLessThanOrEqual(1);
    }
  });
});

describe('Predictor when the gait changes in the middle of a walk', () => {
  // a world where the speed is the one of the gait, a server that goes at it from the tick that the
  // gait command took effect in, and frames that tell the steps of the server
  function walkWithGait(from: number, to: number, runGait: boolean) {
    const world = new WorldModel();
    world.zones.set(ZONE_ID, zoneOf(40, 40, []));
    const layer = new ZoneLayerModel();
    layer.zoneId = ZONE_ID;
    layer.viewerCharacterId = 101n;
    layer.viewerEntityId = 1n;
    const self: Entity = { id: 1n, x: 1000, y: 1000, radius: 12, facing: 0, dead: false };
    layer.entities.set(1n, self);
    layer.tick = 100;
    layer.tickAt = 1000;
    world.zoneLayers.set(1n, layer);
    let flag = !runGait;
    const speedOf = (running?: boolean) => ((running ?? flag) ? to : from) === 0 ? 0 : (running ?? flag) ? to : from;
    const clock = new Clock(TICK, () => ROUND_TRIP);
    const rules = new Map<string, Rule<never>>([[MoveRule.kind, MoveRule], [StandRule.kind, StandRule]]);
    const predictor = new Predictor(world, clock, rules, speedOf, TICK, { smoothing: SMOOTHING });
    predictor.update(1000);
    predictor.sent('moveTo', east(6000), 1, 1000);
    // the key is pressed at 1400: it takes effect in the tick that begins after it reaches the server
    const pressAt = 1400;
    const switchTick = clock.arrivalTick(pressAt);
    predictor.update(1390);
    return { world, layer, self, predictor, switchTick, pressAt, setFlag: (value: boolean) => { flag = value; } };
  }

  for (const [label, from, to, runGait] of [['to the run', 6, 12, true], ['to the walk', 12, 6, false]] as const) {
    it(`goes on at an even pace, with no stop and no step back, when the player changes ${label}`, () => {
      const { layer, self, predictor, switchTick, pressAt, setFlag } = walkWithGait(from, to, runGait);
      let pressed = false;
      let serverX = 1000;
      let sentTick = 100;
      let last = 0;
      const steps: number[] = [];
      for (let now = 1000; now <= 2600; now += 10) {
        while (1000 + (sentTick + 1 - 100) * TICK <= now) {
          sentTick++;
          if (sentTick >= 103) {
            serverX += sentTick >= switchTick ? to : from;
            told(layer, self, sentTick, serverX);
            if (sentTick === 103) {
              layer.resolved.push({ seq: 1, tick: 103, entityIds: [], refusedByActivityKind: 0 });
              layer.resolvedCount++;
            }
            if (sentTick === switchTick) {
              layer.resolved.push({ seq: 2, tick: switchTick, entityIds: [], refusedByActivityKind: 0 });
              layer.resolvedCount++;
              setFlag(runGait);
            }
          }
          layer.tickAt = 1000 + (sentTick - 100) * TICK;
        }
        if (!pressed && now >= pressAt) {
          pressed = true;
          predictor.sentGait(runGait, 2, now);
        }
        predictor.update(now);
        const at = predictor.presented()?.x ?? 0;
        if (now > 1200 && now % 50 === 0) steps.push(at - last);
        if (now % 50 === 0) last = at;
      }
      // never stops and never goes back, and ends at the speed of the new gait
      expect(Math.min(...steps)).toBeGreaterThanOrEqual(Math.min(from, to) - 1);
      expect(steps[steps.length - 1]).toBeCloseTo(to, 0);
    });
  }
});
