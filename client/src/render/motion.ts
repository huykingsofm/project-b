// motionReduced says whether the player asked the system for less motion: what only moves for show
// (the shake of the screen, the push of a body) does not move then.
export function motionReduced(): boolean {
  return matchMedia('(prefers-reduced-motion: reduce)').matches;
}
