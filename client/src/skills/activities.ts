import type { ClientKey } from '../i18n/clientWords.js';
import { skillNumber } from './caster.js';
import { DRAGON_FLIGHT_SKILL_ID, type ShownActivity } from '../world/model.js';

// The kinds of activity, by the numbers that the server tells (action/activity_kind_id.go), with
// the tags that each declares, the same as the server's (action/activity_table.go). The tags are
// what the rules of the player's own character ask: the client applies them at once to be smooth,
// and the server decides.

export const WALK_ACTIVITY_KIND = 1;
export const DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND = 2;
export const SECLUSION_ACTIVITY_KIND = 3;

// ActivityTag is a tag that a kind of activity declares: what it is (move, skill, the skill it is
// of), what it refuses (rooted: a walk; busy: a skill or an attack), and what breaks it.
export type ActivityTag =
  | 'move'
  | 'skill'
  | 'rooted'
  | 'busy'
  | 'broken_by_move'
  | 'broken_by_skill'
  | 'dragon_flight'
  | 'seclusion';

// ActivityKind is a kind of activity: its tags, the words of its name, and the skill that it is of,
// whose look draws it (0 for none).
export interface ActivityKind {
  tags: ReadonlySet<ActivityTag>;
  nameKey: ClientKey;
  // statusKey is the words written over the head of a character that is in the activity, none for
  // an activity that is not told over the head
  statusKey?: ClientKey;
  skillId: number;
  // moveSpeedPercent is the percent of its speed that a character keeps walking while it is in the
  // activity (the server's `moveSpeedPercent`), none for an activity that does not slow the walk
  moveSpeedPercent?(numbers: ReadonlyMap<string, number>): number;
}

// ACTIVITY_KINDS are the kinds of activity by their numbers (R0: a new kind is a new entry).
export const ACTIVITY_KINDS: ReadonlyMap<number, ActivityKind> = new Map<number, ActivityKind>([
  [WALK_ACTIVITY_KIND, {
    tags: new Set<ActivityTag>(['move', 'broken_by_move', 'broken_by_skill']),
    nameKey: 'activity.walk',
    skillId: 0,
  }],
  [DRAGON_FLIGHT_CHARGE_ACTIVITY_KIND, {
    tags: new Set<ActivityTag>(['skill', 'dragon_flight', 'busy']),
    nameKey: 'activity.dragon_flight',
    skillId: DRAGON_FLIGHT_SKILL_ID,
    moveSpeedPercent: (numbers) => skillNumber(numbers, 'dragon_flight', 'charge_move_speed_percent'),
  }],
  [SECLUSION_ACTIVITY_KIND, {
    tags: new Set<ActivityTag>(['seclusion', 'broken_by_move', 'broken_by_skill']),
    nameKey: 'activity.seclusion',
    statusKey: 'activity.seclusion',
    skillId: 0,
  }],
]);

// activityTagged is the first activity of the character that declares the tag, or none.
export function activityTagged(
  activities: readonly ShownActivity[] | undefined, tag: ActivityTag,
): ShownActivity | undefined {
  return activities?.find((activity) => ACTIVITY_KINDS.get(activity.kind)?.tags.has(tag) === true);
}

// moveRefusedBy is the kind of the activity that refuses a walk of the character (a rooted one),
// 0 for none.
export function moveRefusedBy(activities: readonly ShownActivity[] | undefined): number {
  return activityTagged(activities, 'rooted')?.kind ?? 0;
}

// skillRefusedBy is the kind of the activity that refuses a skill or an attack of the character (a
// busy one), 0 for none.
export function skillRefusedBy(activities: readonly ShownActivity[] | undefined): number {
  return activityTagged(activities, 'busy')?.kind ?? 0;
}

// moveSpeedPercentOf is the percent of its speed that the character keeps walking in its activities:
// the least that they give, 100 when none slows it.
export function moveSpeedPercentOf(
  activities: readonly ShownActivity[] | undefined, numbers: ReadonlyMap<string, number>,
): number {
  let percent = 100;
  for (const activity of activities ?? []) {
    const own = ACTIVITY_KINDS.get(activity.kind)?.moveSpeedPercent?.(numbers);
    if (own !== undefined) percent = Math.min(percent, own);
  }
  return percent;
}
