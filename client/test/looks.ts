import type { ActorClip, LookArt } from '../src/render/catalog.js';

// The look of a person for the tests: six tiers of sixteen atlases, each with the clips that a
// person needs, a cell of 100 pixels drawn at half size, and a sword.

export const TIER_NAMES = ['mortal', 'qi-refining', 'foundation', 'golden-core', 'nascent-soul', 'spirit-transformation'];

// aClip is a clip of frames that last 100 ms each, in the row.
export function aClip(row: number, frames: number, extra: Partial<ActorClip> = {}): ActorClip {
  return { row, column: 0, frames, durationsMs: Array<number>(frames).fill(100), ...extra };
}

export function clipsOfAnAtlas(): Record<string, ActorClip> {
  const sockets = (frames: number): Array<[number, number, number, number, number]> =>
    Array.from({ length: frames }, (_, frame) => [10 + frame, 20, -15, frame % 2, 0]);
  return {
    walk: aClip(0, 4, { loop: true, stride: 100 }),
    run: aClip(1, 4, { loop: true, stride: 60 }),
    attack: aClip(2, 4, { impactMs: 144, sockets: sockets(4) }),
    hurt: aClip(3, 2),
    corpse: aClip(4, 3, { end: 'hold', holdFrame: 2 }),
    stand: aClip(5, 1, { end: 'hold' }),
    armedStand: aClip(5, 1, { column: 1, end: 'hold', sockets: sockets(1) }),
    charge: aClip(6, 3, { end: 'hold', holdFrame: 2, sockets: sockets(3) }),
  };
}

const HEADINGS = [
  'east', 'ese', 'southeast', 'sse', 'south', 'ssw', 'southwest', 'wsw',
  'west', 'wnw', 'northwest', 'nnw', 'north', 'nne', 'northeast', 'ene',
];

export function aLook(name: string): LookArt {
  return {
    name,
    portraits: TIER_NAMES.map((tier) => `ui/portrait/${name}/${tier}`),
    cell: 100,
    anchor: [50, 70],
    scale: 0.5,
    weapon: { item: 'sword', sourceGrip: [20, 80], uniformScale: 0.5, maskRadius: 4 },
    tiers: TIER_NAMES.map((tier) => HEADINGS.map((heading) => ({
      picture: `actor/${name}/${tier}/${heading}`, clips: clipsOfAnAtlas(),
    }))),
  };
}
