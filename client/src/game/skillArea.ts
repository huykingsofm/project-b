import type { Point } from '../world/geometry.js';
import type { SkillArea } from '../world/model.js';

// AreaOnGround is where the area of a skill lies on the ground, in units: a band between two
// points, with round ends, or a circle.
export type AreaOnGround =
  | { shape: 'band'; from: Point; to: Point; radiusUnits: number }
  | { shape: 'circle'; at: Point; radiusUnits: number };

// POINTS_OF_A_HALF_CIRCLE is how many points an outline has along each half circle.
const POINTS_OF_A_HALF_CIRCLE = 16;

// areaOnGround is where the area of a skill lies when its caster stands at a place and the player
// aims at a point, with the range of the skill, all in units. A line turns toward the point (to
// the right when the point is the place of the caster); a circle at the point is held in the range.
export function areaOnGround(area: SkillArea, caster: Point, aimedAt: Point, rangeUnits: number): AreaOnGround {
  switch (area.shape) {
    case 'line': {
      const toward = directionOf(caster, aimedAt);
      return {
        shape: 'band',
        from: moved(caster, toward, area.startUnits),
        to: moved(caster, toward, area.endUnits),
        radiusUnits: area.radiusUnits,
      };
    }
    case 'at_point': {
      const away = Math.hypot(aimedAt.x - caster.x, aimedAt.y - caster.y);
      const at = away <= rangeUnits ? aimedAt : moved(caster, directionOf(caster, aimedAt), rangeUnits);
      return { shape: 'circle', at, radiusUnits: area.radiusUnits };
    }
    case 'around_caster':
      return { shape: 'circle', at: caster, radiusUnits: area.radiusUnits };
  }
}

// outlineOf is the points around an area on the ground, in order: a band is its two sides and a
// half circle at each end.
export function outlineOf(area: AreaOnGround): Point[] {
  if (area.shape === 'circle') {
    return halfCircle(area.at, area.radiusUnits, 0).concat(halfCircle(area.at, area.radiusUnits, Math.PI));
  }
  const toward = directionOf(area.from, area.to);
  const angle = Math.atan2(toward.y, toward.x);
  return halfCircle(area.to, area.radiusUnits, angle - Math.PI / 2)
    .concat(halfCircle(area.from, area.radiusUnits, angle + Math.PI / 2));
}

// halfCircle is the points of the half circle around a centre that starts at the angle, turning
// the way that the angles grow.
function halfCircle(centre: Point, radius: number, startAngle: number): Point[] {
  const points: Point[] = [];
  for (let step = 0; step <= POINTS_OF_A_HALF_CIRCLE; step++) {
    const angle = startAngle + (Math.PI * step) / POINTS_OF_A_HALF_CIRCLE;
    points.push({ x: centre.x + radius * Math.cos(angle), y: centre.y + radius * Math.sin(angle) });
  }
  return points;
}

// directionOf is the direction from a place to a point, one unit long; to the right when they are
// the same.
function directionOf(from: Point, to: Point): Point {
  const length = Math.hypot(to.x - from.x, to.y - from.y);
  if (length === 0) return { x: 1, y: 0 };
  return { x: (to.x - from.x) / length, y: (to.y - from.y) / length };
}

function moved(from: Point, direction: Point, distance: number): Point {
  return { x: from.x + direction.x * distance, y: from.y + direction.y * distance };
}
