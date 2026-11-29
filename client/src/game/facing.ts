// The way a body looks is one of sixteen directions, 22.5 degrees apart: 0 is east, and the numbers
// go round clockwise on the screen (the y axis goes down), so 4 is south, 8 west and 12 north. The
// server works it out as this does, with integers, from the same cuts (state.FacingOf in Go), and
// tells it; the client works it out only for the one thing it does before the server says so: the
// swing of its own attack.

// The tangents, times a million, of the angles that cut the first quarter of a turn in four: 11.25,
// 33.75, 56.25 and 78.75 degrees.
const TANGENTS = [198912, 668179, 1496606, 5027339];
const SIXTEEN = 16;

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
