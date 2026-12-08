import { describe, expect, it } from 'vitest';
import {
  ACTOR_STATE_PRIORITY, ACTOR_STATES, ATTACK_ACTION_BY_SKILL, attackActionOf, frameAt, frameAtTravel, playOf,
  type ActorState,
} from '../src/render/actorClip.js';
import { DRAGON_FLIGHT_SKILL_ID, NORMAL_ATTACK_SKILL_ID } from '../src/world/model.js';
import { actionsOfALook, anAction } from './looks.js';
import { ringColorOf, REALM_RING_COLORS } from '../src/render/ringColor.js';

const actions = actionsOfALook();
const STILL: ActorState = {
  dead: false, deadAge: 0, meditating: false, moving: false, running: false, travel: 0, now: 0,
};

describe('ACTOR_STATES', () => {
  it('has an entry for each state of the priority, once', () => {
    expect(new Set(ACTOR_STATE_PRIORITY).size).toBe(ACTOR_STATE_PRIORITY.length);
    expect(Object.keys(ACTOR_STATES).sort()).toEqual([...ACTOR_STATE_PRIORITY].sort());
  });
});

describe('frameAt', () => {
  it('goes round an action that loops, and stops on the last frame of one that does not', () => {
    const loops = anAction('a', 3, { loop: true });
    expect([0, 99, 100, 299, 300, 450].map((age) => frameAt(loops, age))).toEqual([0, 0, 1, 2, 0, 1]);
    const once = anAction('a', 3);
    expect([0, 150, 299, 300, 9999].map((age) => frameAt(once, age))).toEqual([0, 1, 2, 2, 2]);
  });
});

describe('frameAtTravel', () => {
  it('turns the frames once for the distance of a cycle, by the time of each', () => {
    const walk = anAction('a', 4, { loop: true, distancePerCycle: 100 });
    expect([0, 24, 26, 60, 99, 100, 130].map((travel) => frameAtTravel(walk, travel))).toEqual([0, 0, 1, 2, 3, 0, 1]);
  });

  it('keeps the phase when the heading changes, as only the distance gone decides it', () => {
    const walk = anAction('a', 4, { loop: true, distancePerCycle: 100 });
    expect(frameAtTravel(walk, 260)).toBe(frameAtTravel(walk, 60));
  });

  it('shows the first frame for an action with no distance', () => {
    expect(frameAtTravel(anAction('a', 4, { loop: true }), 70)).toBe(0);
  });
});

describe('attackActionOf', () => {
  it('plays a blow down for the normal attack and a punch ahead for the dragon, and a punch ahead for the rest', () => {
    expect(attackActionOf(NORMAL_ATTACK_SKILL_ID)).toBe('punch-down');
    expect(attackActionOf(DRAGON_FLIGHT_SKILL_ID)).toBe('punch-forward');
    expect(attackActionOf(undefined)).toBe('punch-down');
    expect(attackActionOf(99)).toBe('punch-forward');
    expect(ATTACK_ACTION_BY_SKILL.size).toBe(2);
  });
});

describe('playOf', () => {
  it('stands, going round by the clock', () => {
    expect(playOf(actions, STILL)).toMatchObject({ name: 'stand', frame: 0 });
    expect(playOf(actions, { ...STILL, now: 500 })).toMatchObject({ name: 'stand', frame: 1 });
  });

  it('sits in meditation, going round by the clock, and a walk wins over it', () => {
    expect(playOf(actions, { ...STILL, meditating: true, now: 1500 })).toMatchObject({ name: 'meditate', frame: 1 });
    expect(playOf(actions, { ...STILL, meditating: true, moving: true }).name).toBe('walk');
  });

  it('walks, then runs, by the distance gone', () => {
    expect(playOf(actions, { ...STILL, moving: true, travel: 60 })).toMatchObject({ name: 'walk', frame: 2 });
    expect(playOf(actions, { ...STILL, moving: true, running: true, travel: 30 })).toMatchObject({ name: 'run', frame: 2 });
  });

  it('attacks with the action of the skill while it lasts, and goes back to standing after', () => {
    const swing = { ...STILL, moving: true, swingSkillId: NORMAL_ATTACK_SKILL_ID };
    expect(playOf(actions, { ...swing, swingAge: 150 })).toMatchObject({ name: 'punch-down', frame: 1 });
    expect(playOf(actions, { ...swing, swingSkillId: DRAGON_FLIGHT_SKILL_ID, swingAge: 150 }))
      .toMatchObject({ name: 'punch-forward', frame: 1 });
    expect(playOf(actions, { ...STILL, swingAge: 400 }).name).toBe('stand');
  });

  it('is struck over an attack, for as long as the action lasts', () => {
    expect(playOf(actions, { ...STILL, struckAge: 50, swingAge: 10 }).name).toBe('hurt');
    expect(playOf(actions, { ...STILL, struckAge: 200 }).name).toBe('stand');
  });

  it('falls over everything, holds its last frame, and gets up when it lives again', () => {
    const dead = { ...STILL, dead: true, struckAge: 10, swingAge: 10, moving: true };
    expect(playOf(actions, { ...dead, deadAge: 0 })).toMatchObject({ name: 'fall', frame: 0 });
    expect(playOf(actions, { ...dead, deadAge: 5000 })).toMatchObject({ name: 'fall', frame: 1 });
    expect(playOf(actions, { ...STILL, dead: false }).name).toBe('stand');
  });

  it('fails with the name of an action that the look lacks', () => {
    const { walk: _walk, ...without } = actions;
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
