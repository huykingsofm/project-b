import { describe, expect, it } from 'vitest';
import { Smoother, smoothingFor } from '../src/predict/smoother.js';
import { CELL, random } from './helpers.js';

const TICK = 50;
const FRAME = 16;
const SETTINGS = smoothingFor(CELL);
const { floor, extra, snapUnits } = SETTINGS;

// A character that follows a place that walks east at `speed` units a tick (and a speed that may
// change), from `error` units ahead of it (positive) or behind it; it returns what it was drawn at
// in each frame.
function follow(speeds: (tick: number) => number, error: number, ticks: number, across = 0) {
  const smoother = new Smoother(TICK, SETTINGS);
  let target = 1000;
  // the character is drawn off by `error` from the place that it will follow
  let drawn = smoother.step(0, { target: { x: target + error, y: 1000 + across }, velocity: { x: 0, y: 0 }, speed: 0 });
  const frames: Array<{ drawn: number; target: number; across: number; dt: number; speed: number }> = [];
  let last = 0;
  for (let now = FRAME; now <= ticks * TICK; now += FRAME) {
    const speed = speeds(now / TICK) / TICK;
    target += speed * (now - last);
    const place = smoother.step(now, { target: { x: target, y: 1000 }, velocity: { x: speed, y: 0 }, speed }, undefined);
    frames.push({ drawn: place.x, target, across: place.y - 1000, dt: now - last, speed });
    drawn = place;
    last = now;
  }
  return { frames, drawn };
}

describe('Smoother', () => {
  it('never goes back while the character walks, for any speed and any error under two tiles', () => {
    const next = random(7);
    for (let i = 0; i < 60; i++) {
      const speed = 1 + next() * 14; // units a tick
      const error = (next() * 2 - 1) * (snapUnits - 1);
      const { frames } = follow(() => speed, error, 80);
      let before = frames[0]?.drawn ?? 0;
      for (const frame of frames.slice(1)) {
        const step = frame.drawn - before;
        // at least `floor` of the step that the place makes, at most `1 + extra` of it
        expect(step, `speed ${speed}, error ${error}`).toBeGreaterThanOrEqual(floor * frame.speed * frame.dt - 1e-6);
        expect(step, `speed ${speed}, error ${error}`).toBeLessThanOrEqual((1 + extra) * frame.speed * frame.dt + 1e-6);
        before = frame.drawn;
      }
    }
  });

  it('takes the difference away, in about the distance that the speed and the floor say', () => {
    for (const speed of [4, 10, 15]) {
      const { frames } = follow(() => speed, 100, 400);
      const left = Math.abs((frames[frames.length - 1]?.drawn ?? 0) - (frames[frames.length - 1]?.target ?? 0));
      expect(left, `speed ${speed}`).toBeLessThan(1);
      // it is gone in the time that the share and the speed give: 100 / ((1 - floor) * speed) ticks and a tail
      const gone = frames.findIndex((f) => Math.abs(f.drawn - f.target) < 1);
      const ticks = ((gone + 1) * FRAME) / TICK;
      expect(ticks, `speed ${speed}`).toBeLessThan(100 / ((1 - floor) * speed) + 12);
    }
  });

  it('follows a speed that changes while it takes the difference away', () => {
    const { frames } = follow((tick) => (tick < 10 ? 12 : 5), 90, 200);
    const end = frames[frames.length - 1];
    expect(Math.abs((end?.drawn ?? 0) - (end?.target ?? 0))).toBeLessThan(1);
    let before = frames[0]?.drawn ?? 0;
    for (const frame of frames.slice(1)) {
      expect(frame.drawn - before).toBeGreaterThanOrEqual(floor * frame.speed * frame.dt - 1e-6);
      before = frame.drawn;
    }
  });

  it('takes away an error across the way as well', () => {
    const { frames } = follow(() => 10, 0, 200, 60);
    const end = frames[frames.length - 1];
    expect(Math.abs(end?.across ?? 1)).toBeLessThan(1);
    // across the way it goes at most `extra` of its speed
    for (const frame of frames.slice(1)) expect(Math.abs(frame.across)).toBeLessThanOrEqual(60 + 1e-6);
  });

  it('draws the character where it should be at once when it is off by more than two tiles', () => {
    const smoother = new Smoother(TICK, SETTINGS);
    smoother.step(0, { target: { x: 1000, y: 1000 }, velocity: { x: 0, y: 0 }, speed: 0.2 });
    const drawn = smoother.step(FRAME, { target: { x: 1000 + snapUnits + 1, y: 1000 }, velocity: { x: 0, y: 0 }, speed: 0.2 });

    expect(drawn).toEqual({ x: 1000 + snapUnits + 1, y: 1000 });
  });

  it('goes to a place that stands still at most at its own speed, and gets there', () => {
    const smoother = new Smoother(TICK, SETTINGS);
    smoother.step(0, { target: { x: 1100, y: 1000 }, velocity: { x: 0, y: 0 }, speed: 0.2 });
    let before = 1100;
    for (let now = FRAME; now <= 6000; now += FRAME) {
      const drawn = smoother.step(now, { target: { x: 1000, y: 1000 }, velocity: { x: 0, y: 0 }, speed: 0.2 });
      expect(before - drawn.x).toBeLessThanOrEqual(0.2 * FRAME + 1e-6);
      before = drawn.x;
    }
    expect(before).toBeCloseTo(1000, 0);
  });

  it('draws the place it follows at the first frame, after a long time with no frame and when the clock goes back', () => {
    const smoother = new Smoother(TICK, SETTINGS);
    const at = (x: number) => ({ target: { x, y: 0 }, velocity: { x: 0, y: 0 }, speed: 0.2 });

    expect(smoother.step(100, at(10))).toEqual({ x: 10, y: 0 });
    expect(smoother.step(100 + 7 * TICK, at(50))).toEqual({ x: 50, y: 0 });
    expect(smoother.step(50, at(70))).toEqual({ x: 70, y: 0 });
  });

  it('leaves it where it is when no time has gone, and lets the place of a step be decided by whoever asks', () => {
    const smoother = new Smoother(TICK, SETTINGS);
    smoother.step(100, { target: { x: 0, y: 0 }, velocity: { x: 0.2, y: 0 }, speed: 0.2 });
    const first = smoother.step(116, { target: { x: 3, y: 0 }, velocity: { x: 0.2, y: 0 }, speed: 0.2 });
    expect(smoother.step(116, { target: { x: 99, y: 0 }, velocity: { x: 0.2, y: 0 }, speed: 0.2 })).toEqual(first);

    // a wall that stops the step: the body stays where it is
    const blocked = smoother.step(132, { target: { x: 6, y: 0 }, velocity: { x: 0.2, y: 0 }, speed: 0.2 }, (from) => from);
    expect(blocked).toEqual(first);
  });

  it('goes on at its own speed to the place that stands, with no slowing down, and stops there', () => {
    const SPEED = 10 / TICK; // units a millisecond
    const smoother = new Smoother(TICK, SETTINGS);
    const target = { x: 1000, y: 1000 };
    // the character is drawn 30 units short of a place that stands
    smoother.step(0, { target: { x: target.x - 30, y: 1000 }, velocity: { x: 0, y: 0 }, speed: SPEED });
    let drawn = target.x - 30;
    const steps: number[] = [];
    for (let now = FRAME; now <= 20 * FRAME; now += FRAME) {
      const x = smoother.step(now, { target, velocity: { x: 0, y: 0 }, speed: SPEED }).x;
      steps.push(x - drawn);
      drawn = x;
    }

    expect(drawn).toBeCloseTo(target.x, 6);
    const moving = steps.filter((step) => step > 1e-9);
    expect(moving.length).toBeGreaterThan(5); // 30 units at a few units a frame
    // every step but the last is as long as the character goes in a frame: it does not slow down
    for (const step of moving.slice(0, -1)) expect(step).toBeCloseTo(SPEED * FRAME, 6);
    expect(moving[moving.length - 1]).toBeLessThanOrEqual(SPEED * FRAME + 1e-9);
    expect(steps.every((step) => step >= -1e-9)).toBe(true); // it never goes back
  });
});
