import { pickUp, type CommandSender } from '../game/commands.js';
import { inPickupReach } from '../game/items.js';
import type { Settings } from '../game/settings.js';
import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import type { Order } from './caster.js';

// PickUpOrder picks up an item that lies on the ground once the character reaches it. Whether it goes in
// the inventory waits for the server (R8), which tells the slots that changed.
export class PickUpOrder implements Order {
  constructor(
    readonly targetId: bigint,
    private readonly sender: CommandSender,
    private readonly settings: Settings,
  ) {}

  stillTarget(target: Entity): boolean {
    return target.item !== undefined;
  }

  inReach(self: Entity, target: Entity): boolean {
    return inPickupReach(self, target, this.settings.pickupRadius);
  }

  approach(_self: Entity, target: Entity): Point {
    return { x: target.x, y: target.y };
  }

  ready(): boolean {
    return true;
  }

  act(_self: Entity, target: Entity): boolean {
    this.sender.send(pickUp(target.id));
    return false;
  }
}
