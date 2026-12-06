// What the formulas of the skills share : each is the function of the same name of the
// server, worked out the same way, and the vectors check them (formulaTable.ts).

// grownEvenly is a number that grows evenly from `from` to `to` in growMilliseconds, after
// grownMilliseconds of it: `to` from then on, and at once when it takes no time. The part is
// rounded toward 0, as the server divides. It is grownEvenly of the server.
export function grownEvenly(from: number, to: number, growMilliseconds: number, grownMilliseconds: number): number {
  if (growMilliseconds <= 0 || grownMilliseconds >= growMilliseconds) return to;
  const grown = Math.max(grownMilliseconds, 0);
  return from + Math.trunc(((to - from) * grown) / growMilliseconds);
}

// partOfCooldown is percent of the cooldown, rounded toward 0 as the server divides: what a charge
// that is broken leaves. It is partOfCooldown of the server.
export function partOfCooldown(cooldownMilliseconds: number, percent: number): number {
  return Math.trunc((cooldownMilliseconds * Math.max(percent, 0)) / 100);
}
