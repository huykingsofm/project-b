// The motes that rise from a person who died: a strip that plays once from the feet, a while after the
// person has gone down. The client's own numbers (rule R2).

// DEATH_MOTES is the picture of the strip.
export const DEATH_MOTES = 'effect/character/death-motes';

// DEATH_MOTES_DELAY_MS is how long after the person went down that the motes begin.
export const DEATH_MOTES_DELAY_MS = 2000;

// DEATH_GONE_MS is how long after the person went down that its body is fully clear: the server takes
// the body off the ground about then (`player.corpse_seconds`), so it has faded out when it goes.
export const DEATH_GONE_MS = 5000;

const FRAMES_PER_SECOND = 30;

// bodyAlphaOf is how solid the body of a person is `deadAge` milliseconds after it went down: whole
// until the motes begin, then fading out smoothly with them to nothing at DEATH_GONE_MS.
export function bodyAlphaOf(deadAge: number): number {
  const time = (deadAge - DEATH_MOTES_DELAY_MS) / (DEATH_GONE_MS - DEATH_MOTES_DELAY_MS);
  if (time <= 0) return 1;
  if (time >= 1) return 0;
  return 1 - time * time * (3 - 2 * time);
}

// DEATH_MOTES_STAGGER_MS is how long after one copy of the strip begins that the next begins: the strip
// plays again and again, each copy turned the other way round from the one before, so that there are
// many motes at once and they go on until the body is clear.
export const DEATH_MOTES_STAGGER_MS = 250;

// DEATH_MOTES_TINT is the jade colour that the motes are drawn in, added to what is under them so that
// they glow.
export const DEATH_MOTES_TINT = 0x4fe8ff;

// DEATH_MOTES_RISE_PX_PER_SECOND is how far each copy of the strip goes up besides, in pixels a second
// of its own life, so that the motes go higher than the strip draws them.
export const DEATH_MOTES_RISE_PX_PER_SECOND = 50;

// deathMotesFrames is the frame, and how long the copy has played, that each copy of the strip shows `deadAge` milliseconds after the
// person went down, or nothing for a copy that has not begun or is over. The last copy ends no sooner
// than DEATH_GONE_MS, so there are motes until the body is clear.
export function deathMotesFrames(
  deadAge: number, frames: number,
): Array<{ frame: number; ageMs: number } | undefined> {
  const stripMs = (frames / FRAMES_PER_SECOND) * 1000;
  const copies = Math.max(1, Math.ceil((DEATH_GONE_MS - DEATH_MOTES_DELAY_MS - stripMs) / DEATH_MOTES_STAGGER_MS) + 1);
  return Array.from({ length: copies }, (_, copy) => {
    const age = deadAge - DEATH_MOTES_DELAY_MS - copy * DEATH_MOTES_STAGGER_MS;
    if (age < 0) return undefined;
    const frame = Math.floor((age / 1000) * FRAMES_PER_SECOND);
    return frame < frames ? { frame, ageMs: age } : undefined;
  });
}
