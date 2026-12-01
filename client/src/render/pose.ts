// The motion of a character is a pose worked out from the code, not a frame drawn: a pose is how
// far the feet are swept apart, how far the body is lifted, how far it leans, and the angle of the
// weapon.

export interface Pose {
  // sweep is how far the feet are apart, in pixels of the art
  sweep: number;
  // lift is how far the body is raised, in pixels (negative is up)
  lift: number;
  // lean is how far the body leans, in radians
  lean: number;
  // swing is the angle of the weapon, in radians
  swing: number;
  // feet is, for each foot (left, then right), how far it is along the way of the walk and how far
  // it is lifted, in pixels of the art: a pose that has it puts each foot by itself, and a pose
  // that has not sweeps the two feet apart (sweep)
  feet?: ReadonlyArray<readonly [number, number]>;
}

// WALK_STEP is how far a foot goes along the way in the walk, in pixels of the art, and WALK_DEPTH
// how much of that shows on the screen when the way goes south or north.
const WALK_STEP = 9;
export const WALK_DEPTH = 0.72;

// STRIDE is how far a character goes, in units, for one turn of the walk.
export const STRIDE = 96;
// RUN_STRIDE is the same for the run: the feet turn faster at the same speed, with wider poses.
export const RUN_STRIDE = 72;
// CAST_MS is how long the pose of an attack lasts, in milliseconds.
export const CAST_MS = 380;
const IDLE_BEATS_PER_SECOND = 1.3;

type Row = ReadonlyArray<readonly [number, number, number, number]>;

const IDLE: Row = [[0, 0, 0, 0], [0, -1, 0, 0.025], [0, -2, 0, 0.045], [0, -1, 0, 0.025]];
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

// poseOf is the pose of a character: the attack while it lasts, then the run or the walk while it moves, and
// the breath when it stands.
export function poseOf(input: PoseInput): Pose {
  if (input.castAge !== undefined && input.castAge >= 0 && input.castAge < CAST_MS) {
    return pick(CAST, input.castAge / CAST_MS, false);
  }
  if (input.moving && input.running === true) return pick(RUN, fraction(input.travel / RUN_STRIDE), true);
  if (input.moving) return walkPose(fraction(input.travel / STRIDE));
  return pick(IDLE, fraction(input.seconds * IDLE_BEATS_PER_SECOND + input.phase), true);
}

// walkFoot is where a foot is at the phase (0 to 1) of the walk: for the first half it is on the
// ground and goes back, then it is lifted and swings forward.
function walkFoot(phase: number): readonly [number, number] {
  if (phase < 0.5) return [WALK_STEP * (1 - 4 * phase), 0];
  const swing = (phase - 0.5) * Math.PI * 2;
  return [-WALK_STEP * Math.cos(swing), 4 * Math.sin(swing)];
}

// walkPose is the pose of the walk at the phase (0 to 1) of a turn: the two feet half a turn apart,
// the body rising at each step and leaning a little.
function walkPose(phase: number): Pose {
  const step = Math.PI * 2 * phase;
  return {
    sweep: Math.cos(step) * 3,
    lift: -0.5 + 0.5 * Math.cos(step * 2),
    lean: 0.022,
    swing: -0.11 * Math.cos(step),
    feet: [walkFoot(phase), walkFoot((phase + 0.5) % 1)],
  };
}

// pick is the pose at the progress (0 to 1) of a row of poses: each pose of the row is the one at the
// middle of its share of the progress, and between two the pose is worked out in between, so that the
// feet and the body go over smoothly and not from one pose to the next at once. A row that goes round
// (the run, the breath) goes on from its last pose to its first; the attack stays at its first and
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
