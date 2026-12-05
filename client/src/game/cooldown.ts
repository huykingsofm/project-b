// Cooldown is a skill or a kind of item that cannot be used yet: when it can, in milliseconds of the
// clock of the client, and how long it waits in all, from when it started.
export interface Cooldown {
  readyAt: number;
  milliseconds: number;
}

// cooldownOf is the cooldown that starts at the time and lasts the milliseconds.
export function cooldownOf(now: number, milliseconds: number): Cooldown {
  return { readyAt: now + milliseconds, milliseconds };
}

// cooldownLeft is how many milliseconds of the cooldown are left at the time, 0 for none.
export function cooldownLeft(cooldown: Cooldown | undefined, now: number): number {
  return cooldown === undefined ? 0 : Math.max(cooldown.readyAt - now, 0);
}

// cooldownPassed is the part of the cooldown that has passed at the time, from 0 (it just started)
// to 1 (it is over).
export function cooldownPassed(cooldown: Cooldown | undefined, now: number): number {
  if (cooldown === undefined || cooldown.milliseconds <= 0) return 1;
  return 1 - Math.min(cooldownLeft(cooldown, now) / cooldown.milliseconds, 1);
}

// secondsLeftLabel is how the seconds that are left are written: whole seconds rounded up while a
// second or more is left, then tenths, so it never reads 0 while it waits ("3", "1", "0.4").
export function secondsLeftLabel(millisecondsLeft: number): string {
  const tenths = Math.ceil(millisecondsLeft / 100);
  return tenths >= 10 ? String(Math.ceil(millisecondsLeft / 1000)) : `0.${tenths}`;
}
