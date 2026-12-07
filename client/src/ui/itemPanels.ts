import {
  deleteItem, equipItem, learnSkill, moveItem, resetPotential, spendPotential, splitItem, unequipItem,
  unlearnSkill, useItem,
  type CommandSender,
} from '../game/commands.js';
import {
  firstEmptyInventorySlotIndex, isLearned, itemActionsOf, type ItemAction,
} from '../game/items.js';
import type { Cultivation } from '../game/cultivation.js';
import type { Catalog } from '../render/catalog.js';
import type { ItemKind } from '../world/model.js';
import type { InventorySlot, OwnItems } from '../world/ownItems.js';
import { element, toggleData } from './element.js';
import type { Words } from '../i18n/words.js';
import type { ItemDrag } from './itemDrag.js';
import type { Tooltip } from './tooltip.js';

// The slots of the equipment on each side of the panel, top to bottom, by their index on the
// server: the weapon, the outfit, the hat and the cape on the left; the necklace, the bracers, the
// boots and the belt on the right.
const LEFT_EQUIPMENT_SLOTS: readonly number[] = [0, 3, 1, 2];
const RIGHT_EQUIPMENT_SLOTS: readonly number[] = [4, 5, 6, 7];

// INVENTORY_COLUMNS is how many slots of the inventory are in a row of the grid.
const INVENTORY_COLUMNS = 5;

// The first action of an item that a double click does; deleting and splitting ask first, so they
// are never the action of a double click.
const DOUBLE_CLICK_ACTIONS: ReadonlySet<ItemAction> = new Set(['equip', 'learn', 'unlearn', 'use']);

// ItemPanels are the panels of the equipment and of the inventory of the player's character: a grid
// of a fixed size whose slots change only what they hold, from what the server tells. A stack is
// dragged to another slot, to its slot of the equipment or to a slot of the items that are used;
// the right mouse on it gives what it can be asked, and a double click does the first of them.
export class ItemPanels {
  readonly root = element('section', 'hud-panels');
  // bars are the bars of the titles, by which the player drags the panels together
  readonly bars: HTMLElement[] = [];
  private readonly equipmentCells = new Map<number, HTMLElement>();
  private readonly grid = element('div', 'hud-items');
  private readonly potentialWindow = element('section', 'hud-potential-window');
  private inventoryCells: HTMLElement[] = [];
  private readonly menu = element('div', 'hud-menu');
  private readonly dialog = element('div', 'hud-dialog');
  private own: OwnItems | undefined;
  private kinds: ReadonlyMap<number, ItemKind> = new Map();
  private shownVersion = -1;
  private readonly potentialPoints = element('span', 'hud-potential-points');
  private readonly potentialButtons: HTMLButtonElement[] = [];
  private unspentPotential = 0;

  constructor(
    private readonly catalog: Catalog,
    private readonly words: Words,
    private readonly tooltip: Tooltip,
    private readonly sender: CommandSender,
    private readonly drag: ItemDrag,
    private readonly cultivation: Cultivation,
  ) {
    this.root.hidden = true;
    this.menu.hidden = true;
    this.dialog.hidden = true;
    this.menu.setAttribute('role', 'menu');
    this.dialog.setAttribute('role', 'dialog');
    this.potentialWindow.hidden = true;
    this.root.append(
      this.makeEquipment(), this.makeInventory(), this.makePotentialWindow(), this.menu, this.dialog,
    );
    document.addEventListener('pointerdown', (event) => {
      if (!this.menu.contains(event.target as Node)) this.menu.hidden = true;
    });
    // the names in the slots are drawn again in the new language at the next frame; a menu or a
    // question that is open closes
    words.bind(() => {
      this.shownVersion = -1;
      this.menu.hidden = true;
      this.dialog.hidden = true;
    });
  }

  // isOpen says whether the panels are shown.
  get isOpen(): boolean {
    return !this.root.hidden;
  }

  // open shows the panels.
  open(): void {
    this.root.hidden = false;
  }

  // close hides the panels, with the menu and the question of an item.
  close(): void {
    this.root.hidden = true;
    this.potentialWindow.hidden = true;
    this.menu.hidden = true;
    this.dialog.hidden = true;
  }

  // show puts in the slots what the character holds, when it changed since the last time.
  show(own: OwnItems, kinds: ReadonlyMap<number, ItemKind>): void {
    this.kinds = kinds;
    if (own === this.own && own.version === this.shownVersion) return;
    this.own = own;
    this.shownVersion = own.version;
    if (this.inventoryCells.length !== own.inventory.length) this.makeInventoryCells(own.inventory.length);
    own.inventory.forEach((slot, index) => {
      const cell = this.inventoryCells[index];
      if (cell !== undefined) this.fillInventoryCell(cell, slot, isLearned(own, slot.inventoryItemId));
    });
    for (const [index, cell] of this.equipmentCells) {
      this.fillEquipmentCell(cell, index, own.equipment[index]);
    }
  }

  private makeEquipment(): HTMLElement {
    const panel = element('section', 'hud-equipment');
    const title = element('header', 'hud-title');
    const name = element('h2', '');
    name.id = 'hud-equipment-name';
    this.words.bind(() => {
      name.textContent = this.words.t('ui.equipment');
    });
    const opener = element('button', 'hud-open');
    opener.type = 'button';
    this.words.bind(() => {
      opener.textContent = this.words.t('ui.potential');
    });
    opener.addEventListener('click', () => {
      this.potentialWindow.hidden = !this.potentialWindow.hidden;
    });
    title.append(name, opener);
    this.bars.push(title);
    const fitting = element('div', 'hud-fitting');
    const column = (indexes: readonly number[]) => {
      const cells = element('div', 'hud-equip-column');
      for (const index of indexes) cells.append(this.makeEquipmentCell(index));
      return cells;
    };
    fitting.append(column(LEFT_EQUIPMENT_SLOTS), element('div', 'hud-avatar'), column(RIGHT_EQUIPMENT_SLOTS));
    panel.append(title, fitting);
    return panel;
  }

  // showPotential puts the points of potential that the character has to spend and the ones that it
  // spent, and lets the buttons act only where there is something to do.
  showPotential(unspent: number, spent: number): void {
    this.unspentPotential = unspent;
    this.potentialPoints.textContent = this.words.t('ui.potential.points', { points: unspent });
    this.potentialButtons.forEach((button, index) => {
      button.disabled = index === 0 ? spent === 0 : unspent === 0;
    });
  }

  // makePotentialWindow is the window of the potential: its own frame, standing at the left of the
  // equipment, opened by the button in the title of the equipment and closed by its own ×; it
  // closes with the panels. Dragging its title moves the panels with it.
  private makePotentialWindow(): HTMLElement {
    const title = element('header', 'hud-title');
    const name = element('h2', 'hud-potential-title');
    this.words.bind(() => {
      name.textContent = this.words.t('ui.potential');
    });
    const close = element('button', 'hud-close');
    close.type = 'button';
    close.textContent = '×';
    this.words.bind(() => {
      close.setAttribute('aria-label', this.words.t('ui.close'));
    });
    this.tooltip.attach(close, () => ({ of: 'word', title: 'ui.close' }));
    close.addEventListener('click', () => {
      this.potentialWindow.hidden = true;
    });
    title.append(name, close);
    this.bars.push(title);
    this.potentialWindow.append(title, this.makePotentialPanel());
    return this.potentialWindow;
  }

  // makePotentialPanel is the points of potential with a button to put them in each group, and one
  // to take them back.
  private makePotentialPanel(): HTMLElement {
    const panel = element('div', 'hud-potential');
    const head = element('div', 'hud-potential-head');
    const reset = element('button', 'hud-potential-button');
    reset.type = 'button';
    reset.addEventListener('click', () => this.sender.send(resetPotential()));
    this.potentialButtons.push(reset);
    head.append(this.potentialPoints, reset);
    panel.append(head);
    for (const group of this.cultivation.groups) {
      const row = element('div', 'hud-potential-group');
      const name = element('span', 'hud-potential-name');
      const one = element('button', 'hud-potential-button');
      const all = element('button', 'hud-potential-button');
      one.type = all.type = 'button';
      one.addEventListener('click', () => this.sender.send(spendPotential(group.name, 1)));
      all.addEventListener('click', () => {
        if (this.unspentPotential > 0) this.sender.send(spendPotential(group.name, this.unspentPotential));
      });
      this.potentialButtons.push(one, all);
      this.words.bind(() => {
        name.textContent = this.words.thingName('potential_group', group.name);
        one.textContent = this.words.t('ui.potential.spend_one');
        all.textContent = this.words.t('ui.potential.spend_all');
      });
      row.append(name, one, all);
      panel.append(row);
    }
    this.words.bind(() => {
      reset.textContent = this.words.t('ui.potential.reset');
    });
    return panel;
  }

  private makeEquipmentCell(index: number): HTMLElement {
    const cell = element('div', 'hud-equip-cell');
    cell.draggable = true;
    const icon = document.createElement('img');
    icon.alt = '';
    icon.draggable = false;
    const label = element('span', '');
    this.words.bind(() => {
      label.textContent = this.words.nameOf('equipment_slot', index);
    });
    cell.append(icon, label);
    this.tooltip.attach(cell, () => {
      const slot = this.own?.equipment[index];
      return slot !== undefined && slot.count > 0
        ? { of: 'thing', kind: 'item', number: slot.itemId }
        : { of: 'thing', kind: 'equipment_slot', number: index };
    });
    this.drag.watch(cell, () => (cell.dataset.filled === undefined ? undefined : { from: 'equipment', slotIndex: index }));
    this.drag.takeDrops(cell, (dragged) => {
      if (dragged.from !== 'inventory') return false;
      const kind = this.kinds.get(dragged.slot.itemId);
      if (kind?.group !== 'equipment' || kind.equipmentSlotIndex !== index) return false;
      this.sender.send(equipItem(dragged.slot.inventoryItemId));
      return true;
    });
    const takeOff = (event: Event) => {
      event.preventDefault();
      this.unequip(index);
    };
    cell.addEventListener('dblclick', takeOff);
    cell.addEventListener('contextmenu', takeOff);
    this.equipmentCells.set(index, cell);
    return cell;
  }

  private makeInventory(): HTMLElement {
    const panel = element('section', 'hud-bag');
    const title = element('header', 'hud-title');
    const name = element('h2', '');
    name.id = 'hud-bag-name';
    this.words.bind(() => {
      name.textContent = this.words.t('ui.inventory');
    });
    // the two panels are one overlay, closed by the × of the inventory
    title.append(name, this.closeButton());
    this.bars.push(title);
    const scroll = element('div', 'hud-scroll');
    this.grid.style.gridTemplateColumns = `repeat(${INVENTORY_COLUMNS},minmax(0,1fr))`;
    scroll.append(this.grid);
    panel.append(title, scroll);
    return panel;
  }

  private makeInventoryCells(count: number): void {
    this.inventoryCells = Array.from({ length: count }, (_, index) => {
      const cell = element('div', 'hud-item');
      cell.draggable = true;
      const icon = document.createElement('img');
      icon.alt = '';
      icon.draggable = false;
      cell.append(icon, element('span', 'hud-qty'));
      this.tooltip.attach(cell, () => {
        const own = this.own;
        const slot = own?.inventory[index];
        if (own === undefined || slot === undefined || slot.count === 0) return undefined;
        return {
          of: 'thing', kind: 'item', number: slot.itemId,
          lines: isLearned(own, slot.inventoryItemId) ? ['ui.describe.learned'] : [],
        };
      });
      this.drag.watch(cell, () => {
        const slot = this.own?.inventory[index];
        return slot === undefined || slot.count === 0 ? undefined : { from: 'inventory', slot };
      });
      this.drag.takeDrops(cell, (dragged) => this.dropOnInventory(index, dragged.from === 'inventory'
        ? { stack: dragged.slot } : dragged.from === 'equipment' ? { equipmentSlot: dragged.slotIndex } : {}));
      cell.addEventListener('contextmenu', (event) => {
        event.preventDefault();
        this.openMenu(index, event.clientX, event.clientY);
      });
      cell.addEventListener('dblclick', () => {
        const action = this.actionsOf(index).find((each) => DOUBLE_CLICK_ACTIONS.has(each));
        if (action !== undefined) this.act(index, action);
      });
      return cell;
    });
    this.grid.replaceChildren(...this.inventoryCells);
  }

  private fillInventoryCell(cell: HTMLElement, slot: InventorySlot, learned: boolean): void {
    const icon = cell.querySelector('img');
    const count = cell.querySelector('.hud-qty');
    const filled = slot.count > 0;
    toggleData(cell, 'filled', filled);
    toggleData(cell, 'learned', learned);
    if (icon !== null) {
      icon.hidden = !filled;
      if (filled) icon.src = this.catalog.url(this.catalog.itemArt(slot.itemId).icon);
    }
    if (count !== null) count.textContent = slot.count > 1 ? String(slot.count) : '';
  }

  private fillEquipmentCell(cell: HTMLElement, index: number, slot: InventorySlot | undefined): void {
    const icon = cell.querySelector('img');
    const filled = slot !== undefined && slot.count > 0;
    toggleData(cell, 'filled', filled);
    if (icon !== null) {
      icon.hidden = !filled;
      if (filled) icon.src = this.catalog.url(this.catalog.itemArt(slot.itemId).icon);
    }
  }

  // dropOnInventory moves a stack to the slot, or takes off what a slot of the equipment holds.
  private dropOnInventory(index: number, dropped: { stack?: InventorySlot; equipmentSlot?: number }): boolean {
    if (dropped.stack !== undefined) {
      if (this.own?.inventory[index]?.inventoryItemId === dropped.stack.inventoryItemId) return false;
      this.sender.send(moveItem(dropped.stack.inventoryItemId, index));
      return true;
    }
    if (dropped.equipmentSlot !== undefined) return this.unequip(dropped.equipmentSlot);
    return false;
  }

  // unequip takes off what the slot of the equipment holds, when the inventory has an empty slot for
  // it: the server would refuse it otherwise.
  private unequip(index: number): boolean {
    const own = this.own;
    if (own === undefined || (own.equipment[index]?.count ?? 0) === 0) return false;
    if (firstEmptyInventorySlotIndex(own) < 0) return false;
    this.sender.send(unequipItem(index));
    return true;
  }

  private actionsOf(index: number): ItemAction[] {
    const own = this.own;
    const slot = own?.inventory[index];
    return own === undefined || slot === undefined ? [] : itemActionsOf(slot, own, this.kinds);
  }

  private openMenu(index: number, x: number, y: number): void {
    const actions = this.actionsOf(index);
    if (actions.length === 0) return;
    this.menu.replaceChildren(...actions.map((action) => {
      const button = element('button', 'hud-menu-item');
      button.type = 'button';
      button.setAttribute('role', 'menuitem');
      button.textContent = this.words.t(`ui.item.action.${action}`);
      button.addEventListener('click', () => {
        this.menu.hidden = true;
        this.act(index, action);
      });
      return button;
    }));
    const box = this.root.getBoundingClientRect();
    this.menu.style.left = `${x - box.left}px`;
    this.menu.style.top = `${y - box.top}px`;
    this.menu.hidden = false;
  }

  // act does what the player asked of the stack of the slot; deleting and splitting ask first.
  private act(index: number, action: ItemAction): void {
    const own = this.own;
    const slot = own?.inventory[index];
    if (own === undefined || slot === undefined || slot.count === 0) return;
    const id = slot.inventoryItemId;
    const name = this.nameOf(slot.itemId);
    const orders: Record<ItemAction, () => void> = {
      equip: () => this.sender.send(equipItem(id)),
      learn: () => this.sender.send(learnSkill(id)),
      unlearn: () => this.sender.send(unlearnSkill(id)),
      use: () => this.sender.send(useItem(id)),
      delete: () => this.ask(this.words.t('ui.item.delete_question', { count: slot.count, name }), undefined, () => {
        this.sender.send(deleteItem(id));
      }),
      split: () => this.ask(this.words.t('ui.item.split_question', { name }), { max: slot.count - 1 }, (count) => {
        const to = firstEmptyInventorySlotIndex(own);
        if (to >= 0 && count !== undefined) this.sender.send(splitItem(id, count, to));
      }),
    };
    orders[action]();
  }

  // ask shows a question, with a number from 1 to `max` when it asks for one, and does what was
  // asked when the player agrees.
  private ask(question: string, number: { max: number } | undefined, agreed: (count?: number) => void): void {
    const text = element('p', '');
    text.textContent = question;
    const input = document.createElement('input');
    input.type = 'number';
    input.min = '1';
    input.max = String(number?.max ?? 1);
    input.value = String(Math.max(1, Math.floor((number?.max ?? 1) / 2)));
    input.hidden = number === undefined;
    const yes = element('button', 'hud-open');
    yes.type = 'button';
    yes.textContent = this.words.t('ui.confirm');
    const no = element('button', 'hud-open');
    no.type = 'button';
    no.textContent = this.words.t('ui.cancel');
    yes.addEventListener('click', () => {
      this.dialog.hidden = true;
      if (number === undefined) {
        agreed();
        return;
      }
      const count = Math.floor(Number(input.value));
      if (Number.isInteger(count) && count >= 1 && count <= number.max) agreed(count);
    });
    no.addEventListener('click', () => {
      this.dialog.hidden = true;
    });
    const buttons = element('div', 'hud-dialog-buttons');
    buttons.append(yes, no);
    this.dialog.replaceChildren(text, input, buttons);
    this.dialog.hidden = false;
  }

  private closeButton(): HTMLButtonElement {
    const button = element('button', 'hud-close');
    button.type = 'button';
    button.textContent = '×';
    this.words.bind(() => {
      button.setAttribute('aria-label', this.words.t('ui.close'));
    });
    this.tooltip.attach(button, () => ({ of: 'word', title: 'ui.close' }));
    button.addEventListener('click', () => this.close());
    return button;
  }

  private nameOf(itemId: number): string {
    return this.words.nameOf('item', itemId);
  }
}
