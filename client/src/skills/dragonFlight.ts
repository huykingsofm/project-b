import { bandToward } from '../game/skillArea.js';
import type { Point } from '../world/geometry.js';
import { DRAGON_FLIGHT_SKILL_ID, type ShownActivity } from '../world/model.js';
import { activityTagged, DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, skillRefusedBy } from './activities.js';
import { skillNumber, type SkillCaster } from './caster.js';
import { grownEvenly } from './formulas.js';
import type { ClientSkill } from './index.js';

const NAME = 'dragon_flight';

// The dragons are drawn by the views of the flights: their frames one after the other as they fly,
// from the point that they were thrown from, lifted as the art was drawn.
const DRAGONS = 'effect/skill/dragon-flight';
const DRAGON_FRAMES_PER_SECOND = 120;
const DRAGON_LIFT_PIXELS = 24 * 0.590681;
// where the art comes in from the origin of the flight, and how long the body of a dragon is, in
// units: `DRAGON_FRONT_ALONG` times `DRAGON_ALONG_SCALE` of clientdraft/src/dragon-flight.js, and the
// number `skills.dragon_flight.body_units` of the world file, which the footprint of the dragons
// follows.
const DRAGON_ENTRY_UNITS = 118 * 0.590681 * 1.25;
const DRAGON_BODY_UNITS = 208;
// The mark at the feet of a caster that charges, which is all the others see of the charge.
const CHARGE_MARK_UNITS = 36;

// dragonFlightChargedRangeUnits is how far the dragons fly after a charge of chargedMilliseconds:
// from rangeUnits to maxRangeUnits evenly in chargeMilliseconds (the formula
// `dragon_flight.range_units`).
export function dragonFlightChargedRangeUnits(
  rangeUnits: number, maxRangeUnits: number, chargeMilliseconds: number, chargedMilliseconds: number,
): number {
  return grownEvenly(rangeUnits, maxRangeUnits, chargeMilliseconds, chargedMilliseconds);
}

// ownCharge is the charge of dragon flight that the caster holds, none when it holds none.
function ownCharge(activities: readonly ShownActivity[] | undefined): ShownActivity | undefined {
  return activityTagged(activities, 'dragon_flight');
}

// rangeNow is how far the dragons fly when they are let go now: what the charge reached, or the
// least range when nothing is charged.
function rangeNow(caster: SkillCaster, activities: readonly ShownActivity[] | undefined, now: number): number {
  const charge = ownCharge(activities);
  return dragonFlightChargedRangeUnits(
    skillNumber(caster.numbers, NAME, 'range_units'), skillNumber(caster.numbers, NAME, 'max_range_units'),
    skillNumber(caster.numbers, NAME, 'charge_milliseconds'),
    charge === undefined ? 0 : now - charge.startedAt,
  );
}

// DRAGON_FLIGHT charges, then throws two dragons toward the mouse, through what they hit. The key
// starts the charge at once, and the range grows while it is held; its release, or a left click,
// lets the dragons go with the range reached, and starts the cooldown. The caster walks while it charges, slower; holding past its
// time breaks the charge with a part of the cooldown. Only the player sees the circle of the range
// grow and the line of the flight; the others see that the caster charges. The dragons are a thing
// in the world.
export const DRAGON_FLIGHT: ClientSkill = {
  skillId: DRAGON_FLIGHT_SKILL_ID,
  aims: 'point',
  presses: 'hold',
  repeats: false,
  keepsWalk: true,
  cooldownAtPress: (activities) => ownCharge(activities) !== undefined,
  refusedBy: (activities) => (ownCharge(activities) === undefined ? skillRefusedBy(activities) : 0),
  rangeUnits: rangeNow,
  cooldownMilliseconds: (caster) => skillNumber(caster.numbers, NAME, 'cooldown_milliseconds'),
  area: (caster, from, aimedAt, activities, now) => bandToward(
    from, aimedAt, skillNumber(caster.numbers, NAME, 'start_units'), rangeNow(caster, activities, now),
    skillNumber(caster.numbers, NAME, 'radius_units'),
  ),
  predictedActivity: (activities, _from, _aimedAt, caster, now) => {
    if (ownCharge(activities) !== undefined) return undefined;
    return {
      number: 0n,
      kind: DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND,
      startedAt: now,
      endsAt: now + skillNumber(caster.numbers, NAME, 'hold_milliseconds'),
      predictedSeq: 0,
    };
  },
  predictedFlight: (activities, from: Point, toward: Point, caster, now) => {
    if (ownCharge(activities) === undefined) return undefined;
    return {
      origin: { x: from.x, y: from.y },
      toward: { x: toward.x, y: toward.y },
      startUnits: skillNumber(caster.numbers, NAME, 'start_units'),
      rangeUnits: rangeNow(caster, activities, now),
      speedPerSecond: skillNumber(caster.numbers, NAME, 'speed_per_second'),
    };
  },
  look: {
    activity: (frame, key, _caster, casterAt) => {
      frame.canvas.circle(key, casterAt, CHARGE_MARK_UNITS, {
        fill: 0x7fd4ff, fillAlpha: 0.18, edge: 0xbfe9ff, edgeAlpha: 0.8,
      });
    },
    flight: {
      art: DRAGONS,
      framesPerSecond: DRAGON_FRAMES_PER_SECOND,
      liftPixels: DRAGON_LIFT_PIXELS,
      entryUnits: DRAGON_ENTRY_UNITS,
      bodyUnits: DRAGON_BODY_UNITS,
      flightOf: (entity) => (entity.skillEntity?.shape?.skill === 'dragonFlight' ? entity.skillEntity.shape.flight : undefined),
    },
  },
};
