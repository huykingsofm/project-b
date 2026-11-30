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
// RUN_STRIDE is the same for the run: the feet turn faster at the same speed, with wider poses.
export const RUN_STRIDE = 72;
// CAST_MS is how long the pose of an attack lasts, in milliseconds.
export const CAST_MS = 380;
const IDLE_BEATS_PER_SECOND = 1.3;

type Row = ReadonlyArray<readonly [number, number, number, number]>;

const IDLE: Row = [[0, 0, 0, 0], [0, -1, 0, 0.025], [0, -2, 0, 0.045], [0, -1, 0, 0.025]];
const WALK: Row = [
  [0, 0, 0.02, -0.08], [2, -1, 0.03, -0.06], [4, -2, 0.04, 0.03], [2, -1, 0.03, 0.08],
  [0, 0, 0.02, 0.08], [-2, -1, 0.03, 0.06], [-4, -2, 0.04, -0.03], [-2, -1, 0.03, -0.08],
];
const RUN: Row = [
  [0, -3, 0.1, -0.4], [4, -4, 0.12, -0.25], [7, -2, 0.15, 0.15], [4, -1, 0.12, 0.28],
  [0, -3, 0.1, 0.4], [-4, -4, 0.12, 0.25], [-7, -2, 0.15, -0.15], [-4, -1, 0.12, -0.28],
];
const CAST: Row = [
  [0, 0, -0.1, -0.52], [0, -1, -0.21, -1.15], [3, -2, 0.19, 0.76], [4, -3, 0.22, 1.04],
  [3, -2, 0.15, 0.7], [2, -1, 0.08, 0.37], [0, 0, 0.03, 0.14],
];

export interface PoseInput {
  // travel is how far the character has gone in all, in units
  travel: number;
  moving: boolean;
  // running is the player holding the key of the run: the same speed, in the poses of a run
  running?: boolean;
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
    return pick(CAST, input.castAge / CAST_MS, false);
  }
  if (input.moving && input.running === true) return pick(RUN, fraction(input.travel / RUN_STRIDE), true);
  if (input.moving) return pick(WALK, fraction(input.travel / STRIDE), true);
  return pick(IDLE, fraction(input.seconds * IDLE_BEATS_PER_SECOND + input.phase), true);
}

// pick is the pose at the progress (0 to 1) of a row of poses: each pose of the row is the one at the
// middle of its share of the progress, and between two the pose is worked out in between, so that the
// feet and the body go over smoothly and not from one pose to the next at once. A row that goes round
// (the walk, the breath) goes on from its last pose to its first; the attack stays at its first and
// its last.
function pick(row: Row, progress: number, round: boolean): Pose {
  const at = Math.max(0, progress) * row.length - 0.5;
  const before = Math.floor(at);
  const share = at - before;
  const one = pose(row, before, round);
  const two = pose(row, before + 1, round);
  return {
    sweep: one.sweep + (two.sweep - one.sweep) * share,
    lift: one.lift + (two.lift - one.lift) * share,
    lean: one.lean + (two.lean - one.lean) * share,
    swing: one.swing + (two.swing - one.swing) * share,
  };
}

function pose(row: Row, index: number, round: boolean): Pose {
  const n = row.length;
  const at = round ? ((index % n) + n) % n : Math.min(n - 1, Math.max(0, index));
  const [sweep, lift, lean, swing] = row[at] ?? [0, 0, 0, 0];
  return { sweep, lift, lean, swing };
}

function fraction(value: number): number {
  return value - Math.floor(value);
}
