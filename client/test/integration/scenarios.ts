import type { MapFacts } from './map.js';
import { random } from '../helpers.js';
import type { Player } from './player.js';
import type { Point } from '../../src/world/geometry.js';

// A Scenario is a series of clicks of one player, and the kind of what it tests. The clicks are
// chosen from a seed, so the same seed makes the same scenarios on the same map.

export type Category =
  | 'near' | 'far' | 'on-prop' | 'by-prop' | 'on-water' | 'edge' | 'tiny' | 'place' | 'bridge'
  | 'reclick' | 'chain';

export interface Step {
  // target is the point clicked, from where the player is when it clicks
  target: (player: Player) => Point;
  // afterTicks is how long after the step before it this one is clicked, in ticks, when the move
  // before it has not ended; without it the step waits for the character to stop
  afterTicks?: number;
}

export interface Scenario {
  id: number;
  category: Category;
  steps: Step[];
}

const CATEGORIES: readonly Category[] = [
  'near', 'far', 'on-prop', 'by-prop', 'near', 'on-water', 'edge', 'place', 'tiny', 'near',
  'bridge', 'reclick', 'far', 'by-prop', 'chain', 'place', 'reclick', 'on-prop', 'chain', 'edge',
];

export function makeScenarios(count: number, map: MapFacts, seed: number): Scenario[] {
  const next = random(seed);
  const pick = <T>(list: readonly T[]): T => list[Math.floor(next() * list.length)] as T;
  const clamp = (p: Point): Point => ({
    x: Math.round(Math.max(0, Math.min(map.size - 1, p.x))),
    y: Math.round(Math.max(0, Math.min(map.size - 1, p.y))),
  });
  const around = (distance: number, angle: number) => (player: Player): Point => {
    const at = player.position();
    return clamp({ x: at.x + Math.cos(angle) * distance, y: at.y + Math.sin(angle) * distance });
  };
  const anywhere = (): Point => clamp({ x: next() * map.size, y: next() * map.size });
  const places = Object.values(map.places);
  const out: Scenario[] = [];
  for (let id = 0; id < count; id++) {
    const category = CATEGORIES[id % CATEGORIES.length] as Category;
    const steps: Step[] = [];
    switch (category) {
      case 'near':
        steps.push({ target: around(100 + next() * 700, next() * 2 * Math.PI) });
        break;
      case 'tiny':
        steps.push({ target: around(2 + next() * 40, next() * 2 * Math.PI) });
        break;
      case 'far': {
        const target = anywhere();
        steps.push({ target: () => target });
        break;
      }
      case 'on-prop': {
        const prop = pick(map.props);
        const target = clamp({ x: prop.x + (next() - 0.5) * 20, y: prop.y + (next() - 0.5) * 20 });
        steps.push({ target: () => target });
        break;
      }
      case 'by-prop': {
        const prop = pick(map.props);
        const angle = next() * 2 * Math.PI;
        const distance = 20 + next() * 60;
        const target = clamp({ x: prop.x + Math.cos(angle) * distance, y: prop.y + Math.sin(angle) * distance });
        steps.push({ target: () => target });
        break;
      }
      case 'on-water': {
        const water = pick(map.deepWater);
        const target = clamp({ x: water.x + (next() - 0.5) * 60, y: water.y + (next() - 0.5) * 60 });
        steps.push({ target: () => target });
        break;
      }
      case 'edge': {
        const side = Math.floor(next() * 4);
        const along = next() * map.size;
        const inset = Math.floor(next() * 40) - 10;
        const target = clamp(
          side === 0 ? { x: inset, y: along } : side === 1 ? { x: map.size - inset, y: along }
            : side === 2 ? { x: along, y: inset } : { x: along, y: map.size - inset },
        );
        steps.push({ target: () => target });
        break;
      }
      case 'place': {
        const target = pick(places);
        steps.push({ target: () => target });
        break;
      }
      case 'bridge': {
        const [west, east] = pick(map.bridges);
        steps.push({ target: () => west }, { target: () => east });
        break;
      }
      case 'reclick': {
        const first = around(300 + next() * 600, next() * 2 * Math.PI);
        const second = around(100 + next() * 500, next() * 2 * Math.PI);
        steps.push({ target: first }, { target: second, afterTicks: 3 + Math.floor(next() * 40) });
        break;
      }
      case 'chain': {
        for (let i = 0; i < 3; i++) {
          steps.push({
            target: around(100 + next() * 400, next() * 2 * Math.PI),
            ...(i > 0 ? { afterTicks: 4 + Math.floor(next() * 12) } : {}),
          });
        }
        break;
      }
    }
    out.push({ id, category, steps });
  }
  return out;
}
