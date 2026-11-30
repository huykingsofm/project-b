import type { WorldModel, ZoneModel } from '../world/model.js';
import { ZoneGrid } from '../world/zoneGrid.js';

// ZoneReady makes what the way finder needs of a zone when the player's character is in it, once
// for each zone: the grid of the zone and the pieces of the map for the body of the character
// take about 150 ms, and it is better that they are made as the zone is loaded than as the first
// click is worked out.
export class ZoneReady {
  private readonly made = new WeakSet<ZoneModel>();

  // prepare makes it for the zone of the player's character, and says whether it did: it does
  // nothing when the character or its zone is not known yet, or when the zone is ready.
  prepare(world: WorldModel): boolean {
    const zone = world.zoneOfSelf();
    const self = world.selfEntity();
    if (zone === undefined || self === undefined || this.made.has(zone)) return false;
    this.made.add(zone);
    ZoneGrid.of(zone).prepare(self.radius);
    return true;
  }
}
