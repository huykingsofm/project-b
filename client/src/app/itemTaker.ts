import { pickUp, type CommandSender } from '../game/commands.js';
import { inPickupReach, nearestItem, NEAREST_ITEM_UNITS } from '../game/items.js';
import type { Settings } from '../game/settings.js';
import type { Point } from '../world/geometry.js';
import type { Entity, WorldModel } from '../world/model.js';
import type { Mover } from './mover.js';

// ItemTaker picks up an item on the ground: at once when the character reaches it, or it walks to
// the item and picks it up when it does. Whether the item goes in the inventory waits for the server
// (R8), which tells the slots that changed.
export class ItemTaker {
  // the item that the character walks to, to pick up
  private targetId: bigint | undefined;

  constructor(
    private readonly world: WorldModel,
    private readonly sender: CommandSender,
    private readonly mover: Mover,
    private readonly settings: Settings,
  ) {}

  // take picks up the item, or walks to it to pick it up.
  take(item: Entity, now: number): void {
    const self = this.world.selfEntity();
    this.targetId = undefined;
    if (self === undefined || item.item === undefined) return;
    if (inPickupReach(self, item, this.settings.pickupRadius)) {
      this.sender.send(pickUp(item.id));
      return;
    }
    this.mover.goTo(self, { x: item.x, y: item.y }, now);
    this.targetId = item.id;
  }

  // takeNearest takes the item nearest to where the character is drawn, within
  // NEAREST_ITEM_UNITS, among the ones that the client sees.
  takeNearest(drawnAt: Point | undefined, now: number): void {
    const layer = this.world.zoneLayerOfSelf();
    const self = this.world.selfEntity();
    if (layer === undefined || self === undefined) return;
    const item = nearestItem(layer.entities.values(), drawnAt ?? self, NEAREST_ITEM_UNITS);
    if (item !== undefined) this.take(item, now);
  }

  // giveUp forgets the item that the character walks to, since another order replaces it.
  giveUp(): void {
    this.targetId = undefined;
  }

  // update picks up the item that the character walks to once it reaches it, and forgets it when it
  // is gone.
  update(): void {
    if (this.targetId === undefined) return;
    const item = this.world.zoneLayerOfSelf()?.entities.get(this.targetId);
    const self = this.world.selfEntity();
    if (item === undefined || self === undefined) {
      this.targetId = undefined;
      return;
    }
    if (inPickupReach(self, item, this.settings.pickupRadius)) {
      this.targetId = undefined;
      this.sender.send(pickUp(item.id));
    }
  }
}
