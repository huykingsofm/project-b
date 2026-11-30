import { describe, expect, it } from 'vitest';
import { findPath } from '../src/game/pathfinding.js';
import { Collision } from '../src/world/collision.js';
import { walk, zoneOf } from './helpers.js';

// the map of world-test-small.json, the first zone: 10 by 5 tiles with a tree on the tiles (5,0) and (5,1)
const zone = zoneOf(10, 5, [[5, 0], [5, 1]]);
const collision = new Collision(zone);
// the body and the speed of world-test-small.json
const RADIUS = 24;
const SPEED = 10;
// JITTER is how far the server can be from where the client read the character, in units on each
// axis: a step and a half. The whole log of a real game, with the character read 3 ticks late, is
// walked with no step blocked.
const JITTER = 16;

// random is a generator of numbers that is the same every run.
function random(seed: number): () => number {
  let s = seed;
  return () => (s = (s * 1664525 + 1013904223) % 4294967296) / 4294967296;
}

function somewhere(next: () => number): { x: number; y: number } {
  return { x: Math.floor(20 + next() * 600), y: Math.floor(20 + next() * 280) };
}

describe('walking the way that the client works out', () => {
  it('reaches the end of the way, from a start a few units from where the client read it', () => {
    const next = random(7);
    let walks = 0;
    const stuck: string[] = [];
    for (let i = 0; i < 4000; i++) {
      const from = somewhere(next);
      const to = somewhere(next);
      const moved = { x: from.x + Math.floor(next() * (2 * JITTER + 1) - JITTER), y: from.y + Math.floor(next() * (2 * JITTER + 1) - JITTER) };
      // the end of a way is a place where the body fits with room to spare: the client moves a
      // click that is closer to a wall than that
      if (!collision.freeForBody(to, RADIUS + JITTER)) continue;
      if (![from, moved].every((p) => collision.freeForBody(p, RADIUS))) continue;
      const points = findPath(zone, from, to, RADIUS, SPEED, { maxPoints: 512 });
      if (points.length === 0) continue;
      walks++;
      const result = walk(collision, moved, points, SPEED, RADIUS);
      if (result.blocked) stuck.push(JSON.stringify({ from, moved, to, points, at: result.at }));
    }
    expect(walks).toBeGreaterThan(1500);
    expect(stuck.slice(0, 3)).toEqual([]);
  });

  it('is never stuck by a click that comes before the move before it ended', () => {
    const next = random(11);
    const stuck: string[] = [];
    for (let i = 0; i < 300; i++) {
      let at = somewhere(next);
      if (!collision.freeForBody(at, RADIUS)) continue;
      for (let click = 0; click < 12; click++) {
        const to = somewhere(next);
        const points = findPath(zone, at, to, RADIUS, SPEED, { maxPoints: 512 });
        if (points.length === 0) continue;
        // the character goes on for some ticks before the next click
        const partial = walk(collision, at, points.slice(0, 1), SPEED, RADIUS);
        if (partial.blocked) stuck.push(JSON.stringify({ at, to, points }));
        const first = points[0];
        if (first === undefined) continue;
        const length = Math.hypot(first.x - at.x, first.y - at.y);
        const fraction = next();
        at = walk(
          collision, at, [{ x: Math.round(at.x + (first.x - at.x) * fraction * 0.6), y: Math.round(at.y + (first.y - at.y) * fraction * 0.6) }],
          SPEED, RADIUS,
        ).at;
        if (length === 0) break;
      }
    }
    expect(stuck.slice(0, 3)).toEqual([]);
  });
});
