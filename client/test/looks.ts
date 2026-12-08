import { WEAPON_OVER_BODY, WEAPON_UNDER_BODY, type ActorAction, type LookArt } from '../src/render/catalog.js';

// The look of a person for the tests: the eight actions that a person plays, a cell of 100 pixels,
// and a sword.

// anAction is an action of frames that last 100 ms each, with the sword put at (10 + frame, 20)
// under the body in the even frames and over it in the odd ones, for every heading.
export function anAction(name: string, frames: number, extra: Partial<ActorAction> = {}): ActorAction {
  const weapons = Array.from({ length: 16 }, () => Array.from({ length: frames }, (_, frame) => [
    frame % 2 === 0 ? WEAPON_UNDER_BODY : WEAPON_OVER_BODY, 0.5, 0, 0, 0.5, 10 + frame, 20,
  ] as [number, number, number, number, number, number, number]));
  return {
    picture: `actor/look/${name}`, frames, durationsMs: Array<number>(frames).fill(100), weapons, ...extra,
  };
}

export function actionsOfALook(): Record<string, ActorAction> {
  return {
    stand: anAction('stand', 2, { loop: true, durationsMs: [480, 480] }),
    walk: anAction('walk', 4, { loop: true, distancePerCycle: 100 }),
    run: anAction('run', 4, { loop: true, distancePerCycle: 60 }),
    'punch-down': anAction('punch-down', 4, { impactMs: 190 }),
    'punch-forward': anAction('punch-forward', 4, { impactMs: 150 }),
    hurt: anAction('hurt', 2),
    fall: anAction('fall', 2, { holdLastFrame: true }),
    meditate: anAction('meditate', 2, { loop: true, durationsMs: [1000, 1000] }),
  };
}

export function aLook(name: string): LookArt {
  return {
    name,
    portrait: `ui/portrait/${name}`,
    cell: 100,
    anchor: [50, 70],
    restHeight: 60,
    weapon: { item: 'sword', picture: `actor/${name}/weapon`, cell: [40, 56] },
    actions: actionsOfALook(),
  };
}
