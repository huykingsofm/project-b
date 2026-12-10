import { describe, expect, it } from 'vitest';
import {
  ACTOR_STATE_PRIORITY, ACTOR_STATES, frameAt, frameAtTravel, playOf, type ActorState,
} from '../src/render/actorClip.js';
import { aClip, clipsOfAnAtlas } from './looks.js';
import { ringColorOf, REALM_RING_COLORS } from '../src/render/ringColor.js';

const clips = clipsOfAnAtlas();
const STILL: ActorState = { dead: false, deadAge: 0, moving: false, running: false, travel: 0, armed: false };

describe('ACTOR_STATES', () => {
  it('has an entry for each state of the priority, once', () => {
    expect(new Set(ACTOR_STATE_PRIORITY).size).toBe(ACTOR_STATE_PRIORITY.length);
    expect(Object.keys(ACTOR_STATES).sort()).toEqual([...ACTOR_STATE_PRIORITY].sort());
  });
});

describe('frameAt', () => {
  it('goes round a clip that loops, and stops on the last frame of one that does not', () => {
    const loops = aClip(0, 3, { loop: true });
    expect([0, 99, 100, 299, 300, 450].map((age) => frameAt(loops, age))).toEqual([0, 0, 1, 2, 0, 1]);
    const once = aClip(0, 3);
    expect([0, 150, 299, 300, 9999].map((age) => frameAt(once, age))).toEqual([0, 1, 2, 2, 2]);
  });

  it('stops on the frame that a clip holds', () => {
    expect(frameAt(aClip(0, 3, { end: 'hold', holdFrame: 1 }), 9999)).toBe(1);
  });
});

describe('frameAtTravel', () => {
  it('turns the frames once for the stride, by the time of each', () => {
    const walk = aClip(0, 4, { loop: true, stride: 100 });
    expect([0, 24, 26, 60, 99, 100, 130].map((travel) => frameAtTravel(walk, travel))).toEqual([0, 0, 1, 2, 3, 0, 1]);
  });

  it('shows the first frame for a clip with no stride', () => {
    expect(frameAtTravel(aClip(0, 4, { loop: true }), 70)).toBe(0);
  });
});

describe('playOf', () => {
  it('stands with the hands empty, or with the sword when it holds the one that the art draws', () => {
    expect(playOf(clips, STILL).name).toBe('stand');
    expect(playOf(clips, { ...STILL, armed: true }).name).toBe('armedStand');
  });

  it('walks, then runs, by the distance gone', () => {
    expect(playOf(clips, { ...STILL, moving: true, travel: 60 })).toMatchObject({ name: 'walk', frame: 2 });
    expect(playOf(clips, { ...STILL, moving: true, running: true, travel: 30 })).toMatchObject({ name: 'run', frame: 2 });
  });

  it('attacks while the attack lasts, and goes back to standing after', () => {
    expect(playOf(clips, { ...STILL, moving: true, swingAge: 150 })).toMatchObject({ name: 'attack', frame: 1 });
    expect(playOf(clips, { ...STILL, swingAge: 400 }).name).toBe('stand');
  });

  it('charges, holding the last frame, and the charge wins over the attack', () => {
    expect(playOf(clips, { ...STILL, chargeAge: 5000, swingAge: 50 })).toMatchObject({ name: 'charge', frame: 2 });
  });

  it('is struck over a charge and an attack, for as long as the clip lasts', () => {
    expect(playOf(clips, { ...STILL, struckAge: 50, chargeAge: 10, swingAge: 10 }).name).toBe('hurt');
    expect(playOf(clips, { ...STILL, struckAge: 200 }).name).toBe('stand');
  });

  it('lies as a corpse over everything, on the frame that it holds, and gets up when it lives again', () => {
    const dead = { ...STILL, dead: true, struckAge: 10, chargeAge: 10, moving: true };
    expect(playOf(clips, { ...dead, deadAge: 0 })).toMatchObject({ name: 'corpse', frame: 0 });
    expect(playOf(clips, { ...dead, deadAge: 5000 })).toMatchObject({ name: 'corpse', frame: 2 });
    expect(playOf(clips, { ...STILL, dead: false }).name).toBe('stand');
  });

  it('fails with the name of a clip that the atlas lacks', () => {
    const { walk: _walk, ...without } = clips;
    expect(() => playOf(without, { ...STILL, moving: true })).toThrow('walk');
  });
});

describe('ringColorOf', () => {
  it('puts no ring at the feet of the first realm, and the color of the last past the last', () => {
    expect(ringColorOf(0)).toBeUndefined();
    expect(ringColorOf(1)).toBe(REALM_RING_COLORS[0]);
    expect(ringColorOf(99)).toBe(REALM_RING_COLORS[REALM_RING_COLORS.length - 1]);
  });
});
