import { describe, expect, it } from 'vitest';
import type { WorldMapDocument } from '../src/render/catalog.js';
import { worldMapGraphOf } from '../src/ui/worldMapGraph.js';

const threeZones: WorldMapDocument = {
  width: 1000,
  height: 600,
  zones: [
    { zone: 1, name: 'qingyun_village', x: 560, y: 400 },
    { zone: 2, name: 'tianji_pavilion', x: 380, y: 180 },
    { zone: 3, name: 'east_hills', x: 820, y: 160 },
  ],
  links: [{ a: 1, b: 2 }, { a: 2, b: 3 }],
};

describe('the graph of the world map', () => {
  it('has a point for each zone, named by its key, and marks the zone of the character', () => {
    const graph = worldMapGraphOf(threeZones, 2);
    expect(graph.width).toBe(1000);
    expect(graph.height).toBe(600);
    expect(graph.points).toEqual([
      { zone: 1, nameKey: 'zone.qingyun_village.name', x: 560, y: 400, here: false },
      { zone: 2, nameKey: 'zone.tianji_pavilion.name', x: 380, y: 180, here: true },
      { zone: 3, nameKey: 'zone.east_hills.name', x: 820, y: 160, here: false },
    ]);
  });

  it('draws each link between the points of its zones, and says which touch the zone of the character', () => {
    const graph = worldMapGraphOf(threeZones, 3);
    expect(graph.lines).toEqual([
      { from: { x: 560, y: 400 }, to: { x: 380, y: 180 }, touchesHere: false },
      { from: { x: 380, y: 180 }, to: { x: 820, y: 160 }, touchesHere: true },
    ]);
  });

  it('marks no point while the character is in no zone, and draws no line to a zone with no point', () => {
    const graph = worldMapGraphOf({ ...threeZones, links: [{ a: 1, b: 9 }] }, undefined);
    expect(graph.points.some((point) => point.here)).toBe(false);
    expect(graph.lines).toEqual([]);
  });
});
