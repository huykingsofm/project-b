import { DRAGON_FLIGHT_SKILL_ID, NORMAL_ATTACK_SKILL_ID } from '../world/model.js';
import type { ActorAction } from './catalog.js';

// Which action of its look a person plays, and which frame of it: from the state that the client
// knows of the person (R0: a state has an entry in ACTOR_STATES, and its place in the priority).

// ActorState is what decides the action: each age is in milliseconds since the thing began, or
// nothing when it is not on.
export interface ActorState {
  dead: boolean;
  // deadAge is how long ago the person was first seen dead
  deadAge: number;
  // struckAge is how long ago an attack hit it
  struckAge?: number;
  // swingAge is how long ago it began to cast a skill, and swingSkillId the skill
  swingAge?: number;
  swingSkillId?: number;
  // meditating is that it is in seclusion
  meditating: boolean;
  moving: boolean;
  running: boolean;
  // travel is how far it has gone in all, in units
  travel: number;
  // now is the time of the clock of the client, in milliseconds: what loops in place (standing,
  // sitting in meditation) goes round with it
  now: number;
}

// ActorPlay is an action and a frame of it.
export interface ActorPlay {
  name: string;
  action: ActorAction;
  frame: number;
}

export type ActorStateName =
  'corpse' | 'struck' | 'attacking' | 'running' | 'walking' | 'meditating' | 'standing';

// ACTOR_STATE_PRIORITY is the states from the one that wins over the others.
export const ACTOR_STATE_PRIORITY: readonly ActorStateName[] = [
  'corpse', 'struck', 'attacking', 'running', 'walking', 'meditating', 'standing',
];

// ATTACK_ACTION_BY_SKILL is the action that casting each skill plays (R0: a new skill is a new entry).
// The normal attack is a blow down, as a slash is; the dragon strike is a punch straight ahead.
export const ATTACK_ACTION_BY_SKILL: ReadonlyMap<number, string> = new Map([
  [NORMAL_ATTACK_SKILL_ID, 'punch-down'],
  [DRAGON_FLIGHT_SKILL_ID, 'punch-forward'],
]);

// DEFAULT_ATTACK_ACTION is what a skill that is not in the table plays.
export const DEFAULT_ATTACK_ACTION = 'punch-forward';

// attackActionOf is the name of the action that casting the skill plays.
export function attackActionOf(skillId: number | undefined): string {
  return ATTACK_ACTION_BY_SKILL.get(skillId ?? NORMAL_ATTACK_SKILL_ID) ?? DEFAULT_ATTACK_ACTION;
}

// totalOf is how long an action lasts, in milliseconds.
export function totalOf(action: ActorAction): number {
  return action.durationsMs.reduce((sum, duration) => sum + duration, 0);
}

// frameAt is the frame of the action that is shown at the age: an action that loops goes round, one
// that does not stops on its last frame.
export function frameAt(action: ActorAction, age: number): number {
  const total = totalOf(action);
  let left = action.loop === true && total > 0 ? ((age % total) + total) % total : Math.max(age, 0);
  for (let frame = 0; frame < action.frames; frame++) {
    const duration = action.durationsMs[frame] ?? 0;
    if (left < duration) return frame;
    left -= duration;
  }
  return action.frames - 1;
}

// frameAtTravel is the frame of a gait for the distance gone: one turn of its frames is the distance
// that it covers in a cycle, in units, each frame for as long as its time says.
export function frameAtTravel(action: ActorAction, travel: number): number {
  const cycle = action.distancePerCycle ?? 0;
  if (cycle <= 0) return 0;
  const turn = ((travel / cycle) % 1 + 1) % 1;
  return frameAt({ ...action, loop: true }, turn * totalOf(action));
}

type Actions = Record<string, ActorAction>;

interface Entry {
  applies(state: ActorState, actions: Actions): boolean;
  play(state: ActorState): { name: string; frame: (action: ActorAction) => number };
}

const lasts = (age: number | undefined, action: ActorAction | undefined): boolean =>
  age !== undefined && action !== undefined && age < totalOf(action);

// ACTOR_STATES is what each state plays.
export const ACTOR_STATES: Record<ActorStateName, Entry> = {
  corpse: {
    applies: (state) => state.dead,
    play: (state) => ({ name: 'fall', frame: (action) => frameAt(action, state.deadAge) }),
  },
  struck: {
    applies: (state, actions) => lasts(state.struckAge, actions.hurt),
    play: (state) => ({ name: 'hurt', frame: (action) => frameAt(action, state.struckAge ?? 0) }),
  },
  attacking: {
    applies: (state, actions) => lasts(state.swingAge, actions[attackActionOf(state.swingSkillId)]),
    play: (state) => ({
      name: attackActionOf(state.swingSkillId), frame: (action) => frameAt(action, state.swingAge ?? 0),
    }),
  },
  running: {
    applies: (state) => state.moving && state.running,
    play: (state) => ({ name: 'run', frame: (action) => frameAtTravel(action, state.travel) }),
  },
  walking: {
    applies: (state) => state.moving,
    play: (state) => ({ name: 'walk', frame: (action) => frameAtTravel(action, state.travel) }),
  },
  meditating: {
    applies: (state) => state.meditating,
    play: (state) => ({ name: 'meditate', frame: (action) => frameAt(action, state.now) }),
  },
  standing: {
    applies: () => true,
    play: (state) => ({ name: 'stand', frame: (action) => frameAt(action, state.now) }),
  },
};

function actionOf(actions: Actions, name: string): ActorAction {
  const action = actions[name];
  if (action === undefined) throw new Error(`the look has no action ${name}`);
  return action;
}

// playOf is the action that the person plays, and its frame, in the state: the first state of the
// priority that applies.
export function playOf(actions: Actions, state: ActorState): ActorPlay {
  for (const name of ACTOR_STATE_PRIORITY) {
    const entry = ACTOR_STATES[name];
    if (entry.applies(state, actions)) {
      const { name: actionName, frame } = entry.play(state);
      const action = actionOf(actions, actionName);
      return { name: actionName, action, frame: frame(action) };
    }
  }
  throw new Error('no state applies');
}
