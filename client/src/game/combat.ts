import type { Point } from '../world/geometry.js';

// The rules of the normal attack that the client holds, so that it acts at once (R8): whether the
// target is in range, and where to stand to be. The server checks the same rules and decides. The
// range is the one of the normal attack that the character owns, which the server tells with the
// character (`CharacterDetail.skills`).

export interface Body extends Point {
  // radius is how far the body reaches from its middle on every side: it is a square
  radius: number;
}

// distanceSquaredToBody is the square of the distance from a point to the nearest unit of a body.
export function distanceSquaredToBody(from: Point, body: Body): number {
  const dx = Math.max(body.x - body.radius - from.x, 0, from.x - (body.x + body.radius));
  const dy = Math.max(body.y - body.radius - from.y, 0, from.y - (body.y + body.radius));
  return dx * dx + dy * dy;
}

// inAttackRange says whether an attacker at a position reaches the target.
export function inAttackRange(attacker: Point, target: Body, range: number): boolean {
  return distanceSquaredToBody(attacker, target) <= range * range;
}

// nearestPointInAttackRange is the point nearest to the attacker from which the attack reaches the
// target: the attacker's own position when it is there already. It stops two units inside the
// range, so that the rounding of the steps never leaves it just outside.
export function nearestPointInAttackRange(attacker: Point, target: Body, range: number): Point {
  if (inAttackRange(attacker, target, range)) return { x: attacker.x, y: attacker.y };
  const nearestX = Math.min(Math.max(attacker.x, target.x - target.radius), target.x + target.radius);
  const nearestY = Math.min(Math.max(attacker.y, target.y - target.radius), target.y + target.radius);
  const dx = attacker.x - nearestX;
  const dy = attacker.y - nearestY;
  const length = Math.hypot(dx, dy);
  const reach = range - 2;
  return {
    x: Math.round(nearestX + (dx / length) * reach),
    y: Math.round(nearestY + (dy / length) * reach),
  };
}
