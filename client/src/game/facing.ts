// The way a body looks is one of sixteen directions, 22.5 degrees apart: 0 is east, and the numbers
// go round clockwise on the screen (the y axis goes down), so 4 is south, 8 west and 12 north. The
// server works it out as this does, with integers, from the same cuts (state.FacingOf in Go), and
// tells it; the client works it out only for the one thing it does before the server says so: the
// swing of its own attack.

// The tangents, times a million, of the angles that cut the first quarter of a turn in four: 11.25,
// 33.75, 56.25 and 78.75 degrees.
const TANGENTS = [198912, 668179, 1496606, 5027339];
const SIXTEEN = 16;

// HOLD_DEGREES is how far past the edge of its sector the way of a body may turn before it looks the
// other way. The stretches of a way that are put one every 64 units on a line are whole positions, a
// degree off the line from one to the next, which would turn a body that goes along the edge of two
// sectors from one to the other and back.
const HOLD_DEGREES = 3;

// steadyFacing is the facing of a body that goes the way of (dx, dy), as `facingOfMove` says, but it
// keeps the facing it has while the way is within HOLD_DEGREES of the sector of that facing. It is for
// what is drawn: a body that is seen to turn back and forth on a straight walk shakes.
export function steadyFacing(current: number, dx: number, dy: number): number {
  const wanted = facingOfMove(dx, dy);
  if (wanted === undefined || wanted === current) return current;
  const way = (Math.atan2(dy, dx) * 180) / Math.PI;
  let off = Math.abs(way - current * (360 / SIXTEEN)) % 360;
  if (off > 180) off = 360 - off;
  return off <= 180 / SIXTEEN + HOLD_DEGREES ? current : wanted;
}

// facingOfMove is the facing of a body that goes from one position to another, and undefined when
// they are the same position.
export function facingOfMove(dx: number, dy: number): number | undefined {
  if (dx === 0 && dy === 0) return undefined;
  const ax = Math.abs(dx);
  const ay = Math.abs(dy);
  let sector = 0;
  for (const tangent of TANGENTS) {
    if (ay * 1_000_000 >= ax * tangent) sector++;
  }
  if (dx < 0 && dy >= 0) return SIXTEEN / 2 - sector;
  if (dx < 0 && dy < 0) return SIXTEEN / 2 + sector;
  if (dx >= 0 && dy < 0) return (SIXTEEN - sector) % SIXTEEN;
  return sector;
}
