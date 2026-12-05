import { moveSkillSlot, setUsableItemSlot, type CommandSender } from '../game/commands.js';
import { countOfItem, itemReady } from '../game/items.js';
import { DEFAULT_KEYS, keyLabel, type SlotKeys } from '../game/keyBindings.js';
import type { Catalog } from '../render/catalog.js';
import type { ItemKind } from '../world/model.js';
import type { OwnItems } from '../world/ownItems.js';
import { element, toggleData } from './element.js';
import { HUD_LABELS } from './hudLabels.js';
import type { ItemDrag } from './itemDrag.js';

// SlotRows are the two rows of slots of the HUD: the items that are used, on the keys 1 to 6, and
// the skills, on the keys Q to Y, or the keys that the player set, which each slot shows. A slot of the items names a kind of item, shows how many the
// inventory holds and is dimmed while the kind cools down or none is left; a stack of the inventory
// that is used is dropped on it to name its kind, and the right mouse empties it. A skill is dragged
// to another slot of the skills, and is dimmed while it cools down.
export class SlotRows {
  readonly root = element('div', 'hud-slot-rows');
  private readonly usableCells: HTMLElement[];
  private readonly skillCells: HTMLElement[];
  private own: OwnItems | undefined;
  private kinds: ReadonlyMap<number, ItemKind> = new Map();
  private shown = '';

  constructor(
    private readonly catalog: Catalog,
    private readonly sender: CommandSender,
    private readonly drag: ItemDrag,
    useSlot: (slotIndex: number) => void,
    private readonly skillReadyAt: (skillId: number) => number,
  ) {
    this.usableCells = DEFAULT_KEYS.usable.map((key, index) => {
      const cell = slotCell(keyLabel(key));
      cell.addEventListener('click', () => useSlot(index));
      cell.addEventListener('contextmenu', (event) => {
        event.preventDefault();
        if ((this.own?.usableItemSlots[index] ?? 0) !== 0) this.sender.send(setUsableItemSlot(index, 0));
      });
      this.drag.takeDrops(cell, (dragged) => {
        if (dragged.from !== 'inventory') return false;
        if (this.kinds.get(dragged.slot.itemId)?.group !== 'usable') return false;
        this.sender.send(setUsableItemSlot(index, dragged.slot.itemId));
        return true;
      });
      return cell;
    });
    this.skillCells = DEFAULT_KEYS.skill.map((key, index) => {
      const cell = slotCell(keyLabel(key));
      cell.draggable = true;
      this.drag.watch(cell, () => {
        const slot = this.own?.skillSlots[index];
        return slot?.skill === undefined ? undefined : { from: 'skill', inventoryItemId: slot.inventoryItemId };
      });
      this.drag.takeDrops(cell, (dragged) => {
        if (dragged.from !== 'skill') return false;
        if (this.own?.skillSlots[index]?.inventoryItemId === dragged.inventoryItemId) return false;
        this.sender.send(moveSkillSlot(dragged.inventoryItemId, index));
        return true;
      });
      return cell;
    });
    for (const cells of [this.usableCells, this.skillCells]) {
      const row = element('div', 'hud-skill-row');
      row.append(...cells);
      this.root.append(row);
    }
  }

  // showKeys writes on each slot the key that it has.
  showKeys(keys: SlotKeys): void {
    const label = (cell: HTMLElement, key: string | undefined) => {
      const kbd = cell.querySelector('kbd');
      if (kbd !== null) kbd.textContent = key === undefined ? '' : keyLabel(key);
    };
    this.usableCells.forEach((cell, index) => label(cell, keys.usable[index]));
    this.skillCells.forEach((cell, index) => label(cell, keys.skill[index]));
  }

  // show puts in the slots what the character holds at the time, in milliseconds of the clock of
  // the client, when it changed since the last time.
  show(own: OwnItems, kinds: ReadonlyMap<number, ItemKind>, now: number): void {
    this.own = own;
    this.kinds = kinds;
    const ready = own.usableItemSlots.map((itemId) => itemId === 0 || itemReady(own, itemId, now));
    const skillsReady = own.skillSlots.map(
      (slot) => slot.skill === undefined || this.skillReadyAt(slot.skill.skillId) <= now,
    );
    const key = `${own.version}|${ready.join()}|${skillsReady.join()}`;
    if (key === this.shown) return;
    this.shown = key;
    this.usableCells.forEach((cell, index) => {
      const itemId = own.usableItemSlots[index] ?? 0;
      if (itemId === 0) {
        fillSlot(cell, undefined, '', '');
        return;
      }
      const count = countOfItem(own, itemId);
      fillSlot(cell, this.catalog.url(this.catalog.itemArt(itemId).icon), String(count),
        HUD_LABELS.items[this.catalog.itemArt(itemId).name] ?? '');
      toggleData(cell, 'dimmed', count === 0 || ready[index] === false);
    });
    this.skillCells.forEach((cell, index) => {
      const skill = own.skillSlots[index]?.skill;
      const icon = skill === undefined ? undefined : this.catalog.skillIcon(skill.skillId);
      fillSlot(cell, icon === undefined ? undefined : this.catalog.url(icon), '', '');
      toggleData(cell, 'dimmed', skillsReady[index] === false);
    });
  }
}

// slotCell is an empty slot with the label of its key.
function slotCell(key: string): HTMLElement {
  const cell = element('div', 'hud-skill');
  const icon = document.createElement('img');
  icon.alt = '';
  icon.draggable = false;
  icon.hidden = true;
  const label = document.createElement('kbd');
  label.textContent = key;
  cell.append(icon, element('span', 'hud-qty'), label);
  return cell;
}

// fillSlot shows the picture in the slot with the count and the name, or empties it with no picture.
function fillSlot(cell: HTMLElement, url: string | undefined, count: string, name: string): void {
  const icon = cell.querySelector('img');
  const quantity = cell.querySelector('.hud-qty');
  toggleData(cell, 'filled', url !== undefined);
  toggleData(cell, 'dimmed', false);
  if (icon !== null) {
    icon.hidden = url === undefined;
    if (url !== undefined) icon.src = url;
  }
  if (quantity !== null) quantity.textContent = count;
  cell.title = name;
}
