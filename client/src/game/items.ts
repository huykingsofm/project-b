import type { Entity, ItemGroup, ItemKind } from '../world/model.js';
import type { InventorySlot, OwnItems } from '../world/ownItems.js';

// What the character of the player can do with what it holds, worked out from what the server told:
// the client offers only that and does not send what the server would refuse.

// ItemAction is what the player can ask of a stack of the inventory.
export type ItemAction = 'equip' | 'learn' | 'unlearn' | 'use' | 'split' | 'delete';

// NEAREST_ITEM_UNITS is how far from the character, in units, the key of the pick-up looks for an
// item.
export const NEAREST_ITEM_UNITS = 400;

// ACTIONS_OF_GROUP is what a stack of each group can be asked, before what the character allows
// (R0: a new group is a new entry).
const ACTIONS_OF_GROUP: Readonly<Record<ItemGroup, readonly ItemAction[]>> = {
  equipment: ['equip', 'delete'],
  activeSkill: ['learn', 'delete'],
  passiveSkill: ['learn', 'delete'],
  usable: ['use', 'split', 'delete'],
  material: ['split', 'delete'],
  breakthroughPill: ['split', 'delete'],
};

// itemActionsOf is what the player can ask of a stack of the inventory now: a learned item can be
// unlearned and not deleted; an item is learned only into an empty slot, and not when a skill of its
// kind is learned; a stack is split only when it holds more than one and a slot is empty.
export function itemActionsOf(
  slot: InventorySlot, own: OwnItems, kinds: ReadonlyMap<number, ItemKind>,
): ItemAction[] {
  const kind = kinds.get(slot.itemId);
  if (kind === undefined || slot.count === 0) return [];
  const learned = isLearned(own, slot.inventoryItemId);
  const allowed: Record<ItemAction, boolean> = {
    equip: true,
    learn: !learned && canLearn(own, kind),
    unlearn: learned,
    use: true,
    split: slot.count > 1 && firstEmptyInventorySlotIndex(own) >= 0,
    delete: !learned,
  };
  const offered = [...ACTIONS_OF_GROUP[kind.group]];
  if (learned) offered.splice(offered.indexOf('learn'), 1, 'unlearn');
  return offered.filter((action) => allowed[action]);
}

// isLearned says whether the stack taught a skill that is in a slot of the skills.
export function isLearned(own: OwnItems, inventoryItemId: bigint): boolean {
  return inventoryItemId !== 0n && own.skillSlots.some((slot) => slot.inventoryItemId === inventoryItemId);
}

// canLearn says whether the skill of the kind can be learned: a slot of the skills is empty and no
// slot holds a skill of its kind.
export function canLearn(own: OwnItems, kind: ItemKind): boolean {
  return own.skillSlots.some((slot) => slot.skill === undefined) &&
    !own.skillSlots.some((slot) => slot.skill?.skillId === kind.skillId);
}

// firstEmptyInventorySlotIndex is the first slot of the inventory that holds nothing, or -1: where
// what is taken off goes, so nothing is taken off when it is -1.
export function firstEmptyInventorySlotIndex(own: OwnItems): number {
  return own.inventory.findIndex((slot) => slot.count === 0);
}

// countOfItem is how many items of the kind the inventory holds, over all its stacks.
export function countOfItem(own: OwnItems, itemId: number): number {
  return own.inventory.reduce((sum, slot) => (slot.itemId === itemId ? sum + slot.count : sum), 0);
}

// firstStackOfItem is the first stack of the kind in the inventory, which a slot of the items that
// are used takes one from.
export function firstStackOfItem(own: OwnItems, itemId: number): InventorySlot | undefined {
  return own.inventory.find((slot) => slot.itemId === itemId && slot.count > 0);
}

// stackToUseFromSlot is the stack that a slot of the items that are used takes an item from at the
// time: the first stack of the kind that it names, when the kind is ready; nothing otherwise.
export function stackToUseFromSlot(
  own: OwnItems, slotIndex: number, now: number,
): InventorySlot | undefined {
  const itemId = own.usableItemSlots[slotIndex] ?? 0;
  if (itemId === 0 || !itemReady(own, itemId, now)) return undefined;
  return firstStackOfItem(own, itemId);
}

// itemReady says whether an item of the kind can be used at the time, in milliseconds of the clock
// of the client.
export function itemReady(own: OwnItems, itemId: number, now: number): boolean {
  return now >= (own.itemCooldowns.get(itemId)?.readyAt ?? 0);
}

// inPickupReach says whether the body of the character reaches the item, as the server checks it:
// the square of the body meets the square of the item grown by the radius of the pick-up.
export function inPickupReach(self: Entity, item: Entity, pickupRadius: number): boolean {
  const reach = self.radius + item.radius + pickupRadius;
  return Math.abs(self.x - item.x) <= reach && Math.abs(self.y - item.y) <= reach;
}

// ITEM_FALL_MS is how long an item of loot flies, in milliseconds, from where its monster died to
// where it lies.
export const ITEM_FALL_MS = 450;

// itemLanded says whether an item lies on the ground at the time: it is not flying from where its
// monster died. The server lets it be picked up a tick after it came; the client only once it lies,
// so an item is never picked up in the air.
export function itemLanded(item: Entity, now: number): boolean {
  return item.appeared === undefined || now - item.appeared.at >= ITEM_FALL_MS;
}

// nearestItem is the item lying on the ground at the time nearest to the point, within maxUnits of
// it, or nothing.
export function nearestItem(
  entities: Iterable<Entity>, from: { x: number; y: number }, maxUnits: number, now: number,
): Entity | undefined {
  let nearest: Entity | undefined;
  let best = maxUnits;
  for (const entity of entities) {
    if (entity.item === undefined || !itemLanded(entity, now)) continue;
    const distance = Math.hypot(entity.x - from.x, entity.y - from.y);
    if (distance <= best) {
      best = distance;
      nearest = entity;
    }
  }
  return nearest;
}
