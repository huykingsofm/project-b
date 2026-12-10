import type { Cooldown } from '../game/cooldown.js';
import type { SkillDetail } from './model.js';

// What the character of the player holds, as the server tells it to the player alone: the slots of
// its inventory, of its equipment, of its skills and of the items that it uses, and when each kind
// of item can be used again. Each slot is told whole when it changes, so the client changes only
// what a slot holds and never the number of the slots.

// InventorySlot is a slot of the inventory or of the equipment: a stack of items of one kind, or
// nothing (a count of 0). inventoryItemId names the stack, and stays when it moves to another slot.
export interface InventorySlot {
  inventoryItemId: bigint;
  itemId: number;
  count: number;
}

// SkillSlot is a slot of the skills: the stack that taught the skill, and the skill; an empty slot
// has no skill and the ID 0.
export interface SkillSlot {
  inventoryItemId: bigint;
  skill: SkillDetail | undefined;
}

export const EMPTY_INVENTORY_SLOT: InventorySlot = { inventoryItemId: 0n, itemId: 0, count: 0 };
export const EMPTY_SKILL_SLOT: SkillSlot = { inventoryItemId: 0n, skill: undefined };

export class OwnItems {
  inventory: InventorySlot[] = [];
  // equipment is in the order of the server: the weapon, the hat, the cape, the outfit, the
  // necklace, the bracers, the boots and the belt
  equipment: InventorySlot[] = [];
  // skillSlots are the slots on Q to Y
  skillSlots: SkillSlot[] = [];
  // usableItemSlots are the kinds of item that the slots on 1 to 6 name, 0 for none
  usableItemSlots: number[] = [];
  // itemCooldowns are the kinds of item that cannot be used yet, and skillCooldowns the skills of
  // the character that cannot be used yet, as the server told them
  readonly itemCooldowns = new Map<number, Cooldown>();
  readonly skillCooldowns = new Map<number, Cooldown>();
  // breakthroughCooldown is how long the character cannot try a breakthrough yet, and lastBreakthrough
  // what the last one that it tried came to, as the server told them
  breakthroughCooldown: Cooldown | undefined;
  // respawnCooldown is how long the character that died waits to come back, as the server told it
  respawnCooldown: Cooldown | undefined;
  lastBreakthrough: { success: boolean; at: number } | undefined;
  // version goes up with each change, so a reader knows to look again
  version = 0;

  // setSlot puts what a slot now holds in the list, when the slot is one of it.
  setSlot<T>(slots: T[], index: number, value: T): void {
    if (index < 0 || index >= slots.length) return;
    slots[index] = value;
    this.version++;
  }
}
