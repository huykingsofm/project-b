import type { Point } from './geometry.js';
import type { Entity, ZoneLayerModel } from './model.js';

// A lit circle is what a character sees round its body, in units of the ground: the server tells a
// position seen when it is within `radius` of the middle of the body.
export interface LitCircle {
  x: number;
  y: number;
  radius: number;
}

// Where the soft edge of a lit circle begins, as a share of its radius: the dark is full at the
// radius, which is where the server stops seeing, and the edge is inside it.
export const SOFT_FROM = 0.85;

// How far round a character that is in the dark but seen (one that everyone sees) the dark is
// lifted, in units.
export const REVEAL_RADIUS = 96;

// litCircles are the circles that the player sees by: the one of their own character, which is
// always lit, and the ones of the characters that are in their group when the group shares its
// sight. `selfAt` is where the own character is drawn, when that is not where the server told.
export function litCircles(layer: ZoneLayerModel, selfAt?: Point): LitCircle[] {
  const self = layer.entities.get(layer.viewerEntityId);
  if (self === undefined || layer.sight <= 0) return [];
  const circles: LitCircle[] = [{ x: selfAt?.x ?? self.x, y: selfAt?.y ?? self.y, radius: layer.sight }];
  const group = self.character?.groupId ?? 0n;
  if (group === 0n) return circles;
  for (const entity of layer.entities.values()) {
    const character = entity.character;
    if (entity.id === self.id || character === undefined) continue;
    if (character.groupId !== group || !character.sharesSight || character.sightUnits <= 0) continue;
    circles.push({ x: entity.x, y: entity.y, radius: character.sightUnits });
  }
  return circles;
}

// isLit says whether a position is within one of the circles.
export function isLit(circles: readonly LitCircle[], at: Point): boolean {
  return circles.some((circle) => (at.x - circle.x) ** 2 + (at.y - circle.y) ** 2 <= circle.radius ** 2);
}

// revealed are the characters that the player sees in the dark: the ones that everyone sees, which
// stand where no circle reaches.
export function revealed(layer: ZoneLayerModel, circles: readonly LitCircle[]): Entity[] {
  if (circles.length === 0) return [];
  const found: Entity[] = [];
  for (const entity of layer.entities.values()) {
    if (entity.character === undefined || entity.dead) continue;
    if (!isLit(circles, entity)) found.push(entity);
  }
  return found;
}
