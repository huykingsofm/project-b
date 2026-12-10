import type { ActorAction, LookArt } from '../src/render/catalog.js';

// The look of a person for the tests: the eight actions that a person plays, a cell of 100 pixels,
// and a sword.

// anAction is an action of frames that last 100 ms each.
export function anAction(name: string, frames: number, extra: Partial<ActorAction> = {}): ActorAction {
  return {
    picture: `actor/look/${name}`, equippedPicture: `actor/look/${name}-equipped`, frames,
    durationsMs: Array<number>(frames).fill(100), ...extra,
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
    scale: 1,
    weaponItem: 'sword',
    actions: actionsOfALook(),
  };
}
