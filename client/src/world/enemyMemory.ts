import { relationOf } from './relation.js';
import type { Entity, ZoneLayerModel } from './model.js';
import type { Point } from './geometry.js';

// EnemyMemory is where the enemies that the player lost sight of were last seen. An enemy is held
// while it is in sight; when it leaves sight, the place where it was last held is remembered, until
// it is in sight again, or the player's character comes within its own sight of the place and finds
// nobody there, or the player is in another zonelayer.
export class EnemyMemory {
  private layer: ZoneLayerModel | undefined;
  private readonly seen = new Map<bigint, Point>();
  private readonly lost = new Map<bigint, Point>();

  // update takes what the zonelayer holds now; it is called once for each frame.
  update(layer: ZoneLayerModel | undefined): void {
    if (layer !== this.layer) {
      this.layer = layer;
      this.seen.clear();
      this.lost.clear();
    }
    const self = layer?.entities.get(layer.viewerEntityId);
    if (layer === undefined || self === undefined) return;
    const inSight = new Map<bigint, Point>();
    for (const entity of layer.entities.values()) {
      if (relationOf(self, entity) === 'enemy') inSight.set(entity.id, point(entity));
    }
    for (const [id, place] of this.seen) {
      if (!inSight.has(id)) this.lost.set(id, place);
    }
    for (const id of inSight.keys()) this.lost.delete(id);
    if (layer.sight > 0) {
      for (const [id, place] of this.lost) {
        if (Math.hypot(place.x - self.x, place.y - self.y) <= layer.sight) this.lost.delete(id);
      }
    }
    this.seen.clear();
    for (const [id, place] of inSight) this.seen.set(id, place);
  }

  // places is where the enemies out of sight were last seen.
  places(): IterableIterator<Point> {
    return this.lost.values();
  }
}

function point(entity: Entity): Point {
  return { x: entity.x, y: entity.y };
}
