import type { WorldMapDocument } from '../render/catalog.js';

// WorldMapPoint is a zone as the world map draws it: its number, the key of its name, where it is on
// the plane, and whether the player's character is in it.
export interface WorldMapPoint {
  zone: number;
  nameKey: string;
  x: number;
  y: number;
  here: boolean;
}

// WorldMapLine is a link between two zones as the world map draws it: its two ends on the plane, and
// whether one of them is the zone of the player's character.
export interface WorldMapLine {
  from: { x: number; y: number };
  to: { x: number; y: number };
  touchesHere: boolean;
}

// WorldMapGraph is what the world map draws, on a plane of the size of the world map.
export interface WorldMapGraph {
  width: number;
  height: number;
  points: WorldMapPoint[];
  lines: WorldMapLine[];
}

// worldMapGraphOf is the graph of the world map with the zone of the player's character (its number,
// or nothing while it is in none): a point for each zone and a line for each link, between the
// points of its zones. A link to a zone with no point has no line.
export function worldMapGraphOf(worldMap: WorldMapDocument, hereZone: number | undefined): WorldMapGraph {
  const points = worldMap.zones.map((place) => ({
    zone: place.zone, nameKey: `zone.${place.name}.name`, x: place.x, y: place.y, here: place.zone === hereZone,
  }));
  const pointOf = new Map(points.map((point) => [point.zone, point]));
  const lines: WorldMapLine[] = [];
  for (const link of worldMap.links) {
    const a = pointOf.get(link.a);
    const b = pointOf.get(link.b);
    if (a === undefined || b === undefined) continue;
    lines.push({ from: { x: a.x, y: a.y }, to: { x: b.x, y: b.y }, touchesHere: a.here || b.here });
  }
  return { width: worldMap.width, height: worldMap.height, points, lines };
}
