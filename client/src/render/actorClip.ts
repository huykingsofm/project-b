import type { ActorClip } from './catalog.js';

// Which clip of its atlas a person plays, and which frame of it: from the state that the client
// knows of the person (R0: a state has an entry in ACTOR_STATES, and its place in the priority).

// ActorState is what decides the clip: each age is in milliseconds since the thing began, or
// nothing when it is not on.
export interface ActorState {
  dead: boolean;
  // deadAge is how long ago the person was first seen dead
  deadAge: number;
  // struckAge is how long ago an attack hit it
  struckAge?: number;
  // chargeAge is how long it has been charging a skill
  chargeAge?: number;
  // swingAge is how long ago it began an attack
  swingAge?: number;
  moving: boolean;
  running: boolean;
  // travel is how far it has gone in all, in units
  travel: number;
  // armed is that it wears the weapon that the art draws on it
  armed: boolean;
}

// ActorPlay is a clip and a frame of it.
export interface ActorPlay {
  name: string;
  clip: ActorClip;
  frame: number;
}

export type ActorStateName =
  'corpse' | 'struck' | 'charging' | 'attacking' | 'running' | 'walking' | 'standing';

// ACTOR_STATE_PRIORITY is the states from the one that wins over the others.
export const ACTOR_STATE_PRIORITY: readonly ActorStateName[] = [
  'corpse', 'struck', 'charging', 'attacking', 'running', 'walking', 'standing',
];

// totalOf is how long a clip lasts, in milliseconds.
export function totalOf(clip: ActorClip): number {
  return clip.durationsMs.reduce((sum, duration) => sum + duration, 0);
}

// frameAt is the frame of the clip that is shown at the age: a clip that loops goes round, one that
// does not stops on its last frame, or on the frame that it holds.
export function frameAt(clip: ActorClip, age: number): number {
  const total = totalOf(clip);
  let left = clip.loop === true && total > 0 ? ((age % total) + total) % total : Math.max(age, 0);
  for (let frame = 0; frame < clip.frames; frame++) {
    const duration = clip.durationsMs[frame] ?? 0;
    if (left < duration) return frame;
    left -= duration;
  }
  return clip.end === 'hold' ? clip.holdFrame ?? clip.frames - 1 : clip.frames - 1;
}

// frameAtTravel is the frame of a clip of a gait for the distance gone: one turn of its frames is
// its stride in units, each frame for as long as its time says.
export function frameAtTravel(clip: ActorClip, travel: number): number {
  const stride = clip.stride ?? 0;
  if (stride <= 0) return 0;
  const turn = ((travel / stride) % 1 + 1) % 1;
  return frameAt({ ...clip, loop: true }, turn * totalOf(clip));
}

type Clips = Record<string, ActorClip>;

interface Entry {
  applies(state: ActorState, clips: Clips): boolean;
  play(state: ActorState, clips: Clips): { name: string; frame: number };
}

const lasts = (age: number | undefined, clip: ActorClip | undefined): boolean =>
  age !== undefined && clip !== undefined && age < totalOf(clip);

// ACTOR_STATES is what each state plays.
export const ACTOR_STATES: Record<ActorStateName, Entry> = {
  corpse: {
    applies: (state) => state.dead,
    play: (state, clips) => ({ name: 'corpse', frame: frameAt(clipOf(clips, 'corpse'), state.deadAge) }),
  },
  struck: {
    applies: (state, clips) => lasts(state.struckAge, clips.hurt),
    play: (state, clips) => ({ name: 'hurt', frame: frameAt(clipOf(clips, 'hurt'), state.struckAge ?? 0) }),
  },
  charging: {
    applies: (state) => state.chargeAge !== undefined,
    play: (state, clips) => ({ name: 'charge', frame: frameAt(clipOf(clips, 'charge'), state.chargeAge ?? 0) }),
  },
  attacking: {
    applies: (state, clips) => lasts(state.swingAge, clips.attack),
    play: (state, clips) => ({ name: 'attack', frame: frameAt(clipOf(clips, 'attack'), state.swingAge ?? 0) }),
  },
  running: {
    applies: (state) => state.moving && state.running,
    play: (state, clips) => ({ name: 'run', frame: frameAtTravel(clipOf(clips, 'run'), state.travel) }),
  },
  walking: {
    applies: (state) => state.moving,
    play: (state, clips) => ({ name: 'walk', frame: frameAtTravel(clipOf(clips, 'walk'), state.travel) }),
  },
  standing: {
    applies: () => true,
    play: (state) => ({ name: state.armed ? 'armedStand' : 'stand', frame: 0 }),
  },
};

function clipOf(clips: Clips, name: string): ActorClip {
  const clip = clips[name];
  if (clip === undefined) throw new Error(`the atlas has no clip ${name}`);
  return clip;
}

// playOf is the clip that the person plays, and its frame, in the state: the first state of the
// priority that applies.
export function playOf(clips: Clips, state: ActorState): ActorPlay {
  for (const name of ACTOR_STATE_PRIORITY) {
    const entry = ACTOR_STATES[name];
    if (entry.applies(state, clips)) {
      const { name: clipName, frame } = entry.play(state, clips);
      return { name: clipName, clip: clipOf(clips, clipName), frame };
    }
  }
  throw new Error('no state applies');
}
