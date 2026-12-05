import type { InventorySlot } from '../world/ownItems.js';

// Dragged is what the player drags in the HUD: a stack of the inventory, what a slot of the
// equipment holds, or the skill of a slot of the skills.
export type Dragged =
  | { from: 'inventory'; slot: InventorySlot }
  | { from: 'equipment'; slotIndex: number }
  | { from: 'skill'; inventoryItemId: bigint };

// ItemDrag holds what is dragged between the panels and the slots of the HUD, from the start of a
// drag to its drop.
export class ItemDrag {
  dragged: Dragged | undefined;

  // watch makes the element the start of a drag of what `of` says, at the time it starts; nothing
  // is dragged when it says nothing.
  watch(target: HTMLElement, of: () => Dragged | undefined): void {
    target.addEventListener('dragstart', (event) => {
      this.dragged = of();
      if (this.dragged === undefined) event.preventDefault();
    });
    target.addEventListener('dragend', () => {
      this.dragged = undefined;
    });
  }

  // takeDrops makes the element take a drop, which `drop` is given; it says whether it takes it.
  takeDrops(target: HTMLElement, drop: (dragged: Dragged) => boolean): void {
    target.addEventListener('dragover', (event) => {
      if (this.dragged !== undefined) event.preventDefault();
    });
    target.addEventListener('drop', (event) => {
      event.preventDefault();
      const dragged = this.dragged;
      this.dragged = undefined;
      if (dragged !== undefined) drop(dragged);
    });
  }
}
