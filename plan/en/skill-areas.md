# Skill areas

Status: `agreed` (decided by the owner on 2026-12-06).

While a skill is aimed, the client shows where it can be cast and what it will hit: the circle of its range around the character, and the area that it hits at the mouse. The area is worked out by the formulas of the skill, which the client and the server both have, from the numbers that `Welcome` tells ([skill activities](skill-activities.md)). Pointing at the slot of a skill shows the circle of its range.

## What there is today

| Where | What |
|---|---|
| `SkillDetail` | the range, the cooldown, whether it is cast, and the start and the speed of a projectile |
| `client/src/render/scene.ts` | `showAim` draws the circle of the range of the skill that is aimed, or of the attack (A) |
| `DragonFlightSkill` | the projectile flies from `start_units` to `range_units` toward the point, and hits what it passes within `radius_units` |
| the normal attack | is cast on a character: it has a range and no area |

## Design

### 1. The shape of the area

- The area of a skill is one of:

| Shape | Numbers | Drawn |
|---|---|---|
| `line` | `start_units`, `end_units`, `radius_units` | a band from the caster toward the mouse, from `start_units` to `end_units` away, `radius_units` wide on each side, its ends round |
| `at_point` | `radius_units` | a circle at the point that the mouse aims, held in the range |
| `around_caster` | `radius_units` | a circle around the caster |

- A skill with none (the normal attack, a passive skill) has no `area`.
- Each kind of skill says its own area, from its numbers, in its own file of the client and of the server (R0): the dragon flight is a `line` from its `start_units` to the range it reached, `radius_units` wide. A new kind of skill that hits an area says it in its own files.

### 2. What is drawn

- While a skill is aimed: the circle of its range around the character, light, and its area at the mouse, darker. The area of a `line` turns with the mouse; one of `at_point` stands at the mouse, or at the edge of the range when the mouse is past it.
- While the mouse is on the slot of a skill, and nothing is aimed: the circle of its range.
- The attack (A) is unchanged: the circle of its range.

## Order

| # | Step |
|---|---|
| 1 | This plan |
| 2 | `SkillArea` in the protocol, the area of the dragon flight, the encoder |
| 3 | The client: the area while aimed, the circle of the range on the slot |

One pull request, passing `make ci` and `make client-ci`.

## Tests

- The formulas of the area of each skill, by the vectors of the formulas.
- The client: where each shape is drawn for a caster, a mouse and a range (a point past the range is held at its edge; a line turns toward the mouse).
- In Chrome: aim the dragon flight and see the band; point at its slot and see the circle.
