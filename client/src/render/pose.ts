// The motion of a character is a pose worked out from the code, not a frame drawn: a pose is how
// far the feet are swept apart, how far the body is lifted, how far it leans, and the angle of the
// weapon. The tables are those of the draft of the art (clientdraft/src/motion.js).

export interface Pose {
  // sweep is how far the feet are apart, in pixels of the art
  sweep: number;
  // lift is how far the body is raised, in pixels (negative is up)
  lift: number;
  // lean is how far the body leans, in radians
  lean: number;
  // swing is the angle of the weapon, in radians
  swing: number;
}

// STRIDE is how far a character goes, in units, for one turn of the walk.
export const STRIDE = 96;
// CAST_MS is how long the pose of an attack lasts, in milliseconds.
export const CAST_MS = 380;
const IDLE_BEATS_PER_SECOND = 1.3;

type Row = ReadonlyArray<readonly [number, number, number, number]>;

const IDLE: Row = [[0, 0, 0, 0], [0, -1, 0, 0.025], [0, -2, 0, 0.045], [0, -1, 0, 0.025]];
const WALK: Row = [
  [0, 0, 0.02, -0.08], [2, -1, 0.03, -0.06], [4, -2, 0.04, 0.03], [2, -1, 0.03, 0.08],
  [0, 0, 0.02, 0.08], [-2, -1, 0.03, 0.06], [-4, -2, 0.04, -0.03], [-2, -1, 0.03, -0.08],
];
const CAST: Row = [
  [0, 0, -0.1, -0.52], [0, -1, -0.21, -1.15], [3, -2, 0.19, 0.76], [4, -3, 0.22, 1.04],
  [3, -2, 0.15, 0.7], [2, -1, 0.08, 0.37], [0, 0, 0.03, 0.14],
];

export interface PoseInput {
  // travel is how far the character has gone in all, in units
  travel: number;
  moving: boolean;
  // castAge is the milliseconds since the attack began, or undefined when there is none
  castAge: number | undefined;
  // seconds is the clock, in seconds; phase tells one character's breath from another's
  seconds: number;
  phase: number;
}

// poseOf is the pose of a character: the attack while it lasts, then the walk while it moves, and
// the breath when it stands.
export function poseOf(input: PoseInput): Pose {
  if (input.castAge !== undefined && input.castAge >= 0 && input.castAge < CAST_MS) {
    return pick(CAST, input.castAge / CAST_MS);
  }
  if (input.moving) return pick(WALK, fraction(input.travel / STRIDE));
  return pick(IDLE, fraction(input.seconds * IDLE_BEATS_PER_SECOND + input.phase));
}

function pick(row: Row, progress: number): Pose {
  const index = Math.min(row.length - 1, Math.floor(Math.max(0, progress) * row.length));
  const [sweep, lift, lean, swing] = row[index] ?? [0, 0, 0, 0];
  return { sweep, lift, lean, swing };
}

function fraction(value: number): number {
  return value - Math.floor(value);
}
