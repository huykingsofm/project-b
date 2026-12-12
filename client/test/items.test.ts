import { describe, expect, it } from 'vitest';
import {
  inPickupReach, ITEM_FALL_MS, itemActionsOf, itemLanded, nearestItem, stackToUseFromSlot,
} from '../src/game/items.js';
import type { Entity, ItemKind } from '../src/world/model.js';
import { OwnItems, type InventorySlot } from '../src/world/ownItems.js';

const SWORD = 1;
const DRAGON_FLIGHT = 2;
const PILL = 3;
const FUR = 4;
const PILL_OF_BREAKTHROUGH = 5;

const KINDS = new Map<number, ItemKind>([
  [SWORD, { itemId: SWORD, group: 'equipment', equipmentSlotIndex: 0, skillId: 0, pillLevel: 0 }],
  [DRAGON_FLIGHT, { itemId: DRAGON_FLIGHT, group: 'activeSkill', equipmentSlotIndex: 0, skillId: 5, pillLevel: 0 }],
  [PILL, { itemId: PILL, group: 'usable', equipmentSlotIndex: 0, skillId: 0, pillLevel: 0 }],
  [FUR, { itemId: FUR, group: 'material', equipmentSlotIndex: 0, skillId: 0, pillLevel: 0 }],
  [PILL_OF_BREAKTHROUGH, { itemId: PILL_OF_BREAKTHROUGH, group: 'breakthroughPill', equipmentSlotIndex: 0, skillId: 0, pillLevel: 1 }],
]);

const stack = (inventoryItemId: bigint, itemId: number, count: number): InventorySlot =>
  ({ inventoryItemId, itemId, count });
const empty = stack(0n, 0, 0);

// ownWith is a character whose inventory holds the stacks, with an empty slot after them, and two
// empty slots of the skills.
function ownWith(...stacks: InventorySlot[]): OwnItems {
  const own = new OwnItems();
  own.inventory = [...stacks, empty];
  own.skillSlots = [{ inventoryItemId: 0n, skill: undefined }, { inventoryItemId: 0n, skill: undefined }];
  own.usableItemSlots = [0, 0];
  return own;
}

const anItem = (id: bigint, x: number, y: number): Entity =>
  ({ id, x, y, radius: 8, facing: 0, dead: false, item: { itemId: FUR, count: 1 } });

describe('itemActionsOf', () => {
  it('offers what each group of item can be asked', () => {
    const own = ownWith(stack(1n, SWORD, 1), stack(2n, DRAGON_FLIGHT, 1), stack(3n, PILL, 5), stack(4n, FUR, 1));

    expect(own.inventory.slice(0, 4).map((slot) => itemActionsOf(slot, own, KINDS))).toEqual([
      ['equip', 'delete'], ['learn', 'delete'], ['use', 'split', 'delete'], ['delete'],
    ]);
  });

  it('offers to unlearn a learned item and not to delete it, and no learning of a skill already learned', () => {
    const own = ownWith(stack(2n, DRAGON_FLIGHT, 1), stack(6n, DRAGON_FLIGHT, 1));
    own.skillSlots[0] = { inventoryItemId: 2n, skill: { skillId: 5 } };

    expect(itemActionsOf(own.inventory[0] ?? empty, own, KINDS)).toEqual(['unlearn']);
    expect(itemActionsOf(own.inventory[1] ?? empty, own, KINDS)).toEqual(['delete']);
  });

  it('splits no stack when no slot is empty, and offers nothing for an empty slot or an unknown kind', () => {
    const own = ownWith(stack(3n, PILL, 5));
    own.inventory.pop();

    expect(itemActionsOf(own.inventory[0] ?? empty, own, KINDS)).toEqual(['use', 'delete']);
    expect(itemActionsOf(empty, own, KINDS)).toEqual([]);
    expect(itemActionsOf(stack(9n, 99, 1), own, KINDS)).toEqual([]);
  });
});

describe('itemActionsOf for a breakthrough pill', () => {
  it('can be split and deleted but not used, as only a breakthrough uses it', () => {
    const own = ownWith(stack(5n, PILL_OF_BREAKTHROUGH, 3));

    expect(itemActionsOf(own.inventory[0] ?? empty, own, KINDS)).toEqual(['split', 'delete']);
  });
});

describe('stackToUseFromSlot', () => {
  it('takes from the first stack of the kind that the slot names, once the kind is ready', () => {
    const own = ownWith(stack(4n, FUR, 1), stack(3n, PILL, 2), stack(7n, PILL, 9));
    own.usableItemSlots[1] = PILL;
    own.itemCooldowns.set(PILL, { readyAt: 1000, milliseconds: 1000 });

    expect(stackToUseFromSlot(own, 0, 2000)).toBeUndefined();
    expect(stackToUseFromSlot(own, 1, 999)).toBeUndefined();
    expect(stackToUseFromSlot(own, 1, 1000)?.inventoryItemId).toBe(3n);
  });
});

describe('inPickupReach', () => {
  it('reaches an item whose square, grown by the radius, meets the square of the body', () => {
    const self: Entity = { id: 1n, x: 100, y: 100, radius: 12, facing: 0, dead: false };

    expect(inPickupReach(self, anItem(2n, 100 + 12 + 8 + 128, 100 + 148), 128)).toBe(true);
    expect(inPickupReach(self, anItem(2n, 100 + 149, 100), 128)).toBe(false);
  });
});

describe('nearestItem', () => {
  it('finds the nearest item within the distance, and no character', () => {
    const body: Entity = { id: 9n, x: 1, y: 0, radius: 12, facing: 0, dead: false };
    const near = anItem(2n, 30, 0);
    const far = anItem(3n, 500, 0);

    expect(nearestItem([body, far, near], { x: 0, y: 0 }, 400, 0)).toBe(near);
    expect(nearestItem([body, far], { x: 0, y: 0 }, 400, 0)).toBeUndefined();
  });

  it('skips an item that is still flying from where its monster died', () => {
    const flying = { ...anItem(2n, 30, 0), appeared: { from: { x: 0, y: 0 }, at: 1000 } };
    const lying = anItem(3n, 60, 0);

    expect(nearestItem([flying, lying], { x: 0, y: 0 }, 400, 1000 + ITEM_FALL_MS - 1)).toBe(lying);
    expect(nearestItem([flying, lying], { x: 0, y: 0 }, 400, 1000 + ITEM_FALL_MS)).toBe(flying);
  });
});

describe('itemLanded', () => {
  it('lands an item of loot once it has flown, and one that came into sight at once', () => {
    const flying = { ...anItem(2n, 30, 0), appeared: { from: { x: 0, y: 0 }, at: 1000 } };

    expect(itemLanded(flying, 1000)).toBe(false);
    expect(itemLanded(flying, 1000 + ITEM_FALL_MS)).toBe(true);
    expect(itemLanded(anItem(3n, 60, 0), 0)).toBe(true);
  });
});
