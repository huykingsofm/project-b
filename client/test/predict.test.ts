import { describe, expect, it } from 'vitest';
import { Clock } from '../src/predict/clock.js';
import { MoveRule } from '../src/predict/moveRule.js';
import { Predictor } from '../src/predict/predictor.js';
import type { Rule } from '../src/predict/rule.js';
import { StandRule } from '../src/predict/standRule.js';
import { WorldModel, ZoneLayerModel, type Entity } from '../src/world/model.js';
import { zoneOf } from './helpers.js';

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
  const predictor = new Predictor(world, clock, rules, SPEED, TICK);
  predictor.update(1000);
  return { world, layer, self, predictor, clock };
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

    expect(predictor.sent('moveTo', east(1500), 1, 1000)).toBe(true);

    // the command takes effect in tick 103, which is at 1100 on the clock of the client
    expect(predictor.presented(1000)).toMatchObject({ x: 1000, y: 1000, moving: false });
    expect(predictor.presented(1100)).toMatchObject({ x: 1010, y: 1000, moving: true });
    expect(predictor.presented(1125)?.x).toBeCloseTo(1015);
    expect(predictor.presented(1500)?.x).toBeCloseTo(1090);
  });

  it('says where the character will be when the next command arrives, to plan the way from', () => {
    const { predictor } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);

    // a command sent at 1200 arrives in tick 107: the character has gone 4 ticks, from tick 103
    expect(predictor.startOfNext(1200)).toEqual({ x: 1040, y: 1000 });
    // with no move, it is where it stands
    expect(started().predictor.startOfNext(1200)).toEqual({ x: 1000, y: 1000 });
  });

  it('keeps the move when the server says that it took effect in the tick that was predicted', () => {
    const { predictor, layer, self } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);
    const drawn = predictor.presented(1250);

    told(layer, self, 103, 1010);
    told(layer, self, 104, 1020);
    layer.resolved.push({ seq: 1, tick: 103 });
    layer.resolvedCount = 1;
    layer.tickAt = 1200;
    predictor.update(1250);

    expect(predictor.presented(1250)?.x).toBeCloseTo(drawn?.x ?? 0, 5);
  });

  it('works the move again from the tick that the server says, and eases the difference out', () => {
    const { predictor, layer, self } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);
    const drawn = predictor.presented(1250); // 1040: tick 103 + 3

    // the server took it a tick later than predicted
    told(layer, self, 104, 1010);
    layer.resolved.push({ seq: 1, tick: 104 });
    layer.resolvedCount = 1;
    layer.tickAt = 1200;
    predictor.update(1250);

    // the move is a tick behind, but what is drawn does not jump: it is the same place at once ...
    expect(predictor.presented(1250)?.x).toBeCloseTo(drawn?.x ?? 0, 5);
    // ... and is where the move says after 3 ticks
    const later = 1250 + 3 * TICK;
    const expected = 1000 + 10 * (predictorTickAt(later) - 104 + 1);
    expect(predictor.presented(later)?.x).toBeCloseTo(expected, 5);
  });

  it('snaps the character to the truth when the prediction was far off', () => {
    const { predictor, layer, self } = started();
    predictor.sent('moveTo', east(2000), 1, 1000);
    predictor.presented(1500);

    // the character is drawn 18 steps along, and the server says that it took effect in tick 120, so
    // its first step is the only one that it has made
    expect(predictor.presented(1950)?.x).toBeCloseTo(1180, 5);
    told(layer, self, 120, 1010);
    layer.resolved.push({ seq: 1, tick: 120 });
    layer.resolvedCount = 1;
    layer.tickAt = 1900;
    predictor.update(1950);

    // that is farther than an easing goes, so the character is drawn where the move says at once: the
    // frame of tick 120 puts the server at tick 122 at 1950, which is two steps after the first
    expect(predictor.presented(1950)?.x).toBeCloseTo(1030, 5);
  });

  it('forgets a move that the server never said took effect, and goes back to the truth', () => {
    const { predictor } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);
    expect(predictor.presented(1300)?.x).toBeGreaterThan(1000);

    predictor.update(10_000);

    expect(predictor.presented(10_000)).toMatchObject({ x: 1000, y: 1000, moving: false });
  });

  it('forgets a move whose end the truth has gone past', () => {
    const { predictor, layer, self } = started();
    predictor.sent('moveTo', east(1020), 1, 1000);
    told(layer, self, 103, 1010);
    told(layer, self, 104, 1020);
    layer.resolved.push({ seq: 1, tick: 103 });
    layer.resolvedCount = 1;
    predictor.update(1300);

    // nothing is left to predict: the character stands where the server put it
    expect(predictor.presented(1400)).toMatchObject({ x: 1020, y: 1000, moving: false });
  });

  it('takes a move that the truth contradicts for wrong, and draws what the server said', () => {
    const { predictor, layer, self } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);
    // the server stopped the character at once: a step was blocked
    told(layer, self, 103, 1004);
    layer.resolved.push({ seq: 1, tick: 103 });
    layer.resolvedCount = 1;
    predictor.update(1300);

    expect(predictor.presented(1800)).toMatchObject({ x: 1004, y: 1000 });
  });

  it('predicts a stand as an order that stops a move', () => {
    const { predictor } = started();
    predictor.sent('moveTo', east(1500), 1, 1000);
    predictor.sent('stand', {}, 2, 1200); // takes effect in tick 107, after the character has gone to 1040

    expect(predictor.presented(1900)).toMatchObject({ x: 1040, y: 1000, moving: false });
  });

  it('does not predict a kind that has no rule, nor before the server has been heard', () => {
    const { predictor, world, clock } = started();
    expect(predictor.sent('somethingNew', {}, 1, 1000)).toBe(false);

    const unheard = new Predictor(world, new Clock(TICK, () => 0), new Map(), SPEED, TICK);
    expect(unheard.sent('moveTo', east(1500), 1, 1000)).toBe(false);
    expect(unheard.presented(1000)).toBeUndefined();
    expect(clock.known).toBe(true);
  });
});

// predictorTickAt is the tick that the clock of these tests gives for a time: the server is at tick
// 100 at 1000, and a one-way delay of 50 ms ahead of that.
function predictorTickAt(now: number): number {
  return 100 + (now - 1000 + ROUND_TRIP / 2) / TICK;
}
