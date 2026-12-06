import { clientSkillOf } from '../skills/index.js';
import { moveSkillSlot, setUsableItemSlot, type CommandSender } from '../game/commands.js';
import { type Cooldown, cooldownLeft, cooldownPassed, secondsLeftLabel } from '../game/cooldown.js';
import { countOfItem } from '../game/items.js';
import { DEFAULT_KEYS, keyLabel, type SlotKeys } from '../game/keyBindings.js';
import type { Catalog } from '../render/catalog.js';
import type { ItemKind, SkillDetail } from '../world/model.js';
import type { OwnItems } from '../world/ownItems.js';
import { element, toggleData } from './element.js';
import type { ItemDrag } from './itemDrag.js';
import type { Tooltip } from './tooltip.js';

// SlotRows are the two rows of slots of the HUD: the items that are used, on the keys 1 to 6, and
// the skills, on the keys Q to Y, or the keys that the player set, which each slot shows. A slot of
// the items names a kind of item, shows how many the inventory holds and is dimmed when none is
// left; a stack of the inventory that is used is dropped on it to name its kind, and the right mouse
// empties it. A skill is dragged to another slot of the skills. While the kind or the skill of a
// slot cools down, the slot is darkened over the part of the turn that is left, light over the
// part that has passed, with the seconds that are left in the middle.
export class SlotRows {
  readonly root = element('div', 'hud-slot-rows');
  private readonly usableCells: HTMLElement[];
  private readonly skillCells: HTMLElement[];
  private own: OwnItems | undefined;
  private kinds: ReadonlyMap<number, ItemKind> = new Map();
  private shown = '';
  private pointedSlot: number | undefined;

  constructor(
    private readonly catalog: Catalog,
    tooltip: Tooltip,
    private readonly sender: CommandSender,
    private readonly drag: ItemDrag,
    useSlot: (slotIndex: number) => void,
    private readonly skillCooldownOf: (skillId: number) => Cooldown | undefined,
    private readonly skillInactive: (skillId: number, now: number) => boolean,
  ) {
    this.usableCells = DEFAULT_KEYS.usable.map((key, index) => {
      const cell = slotCell(keyLabel(key));
      tooltip.attach(cell, () => {
        const itemId = this.own?.usableItemSlots[index] ?? 0;
        return itemId === 0 ? undefined : { of: 'thing', kind: 'item', number: itemId };
      });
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
      tooltip.attach(cell, () => {
        const skill = this.own?.skillSlots[index]?.skill;
        return skill === undefined ? undefined : { of: 'thing', kind: 'skill', number: skill.skillId };
      });
      cell.addEventListener('pointerenter', () => { this.pointedSlot = index; });
      cell.addEventListener('pointerleave', () => {
        if (this.pointedSlot === index) this.pointedSlot = undefined;
      });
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

  // pointedSkill is the skill that is cast in the slot that the mouse is on, for the screen to show
  // its range, or nothing.
  get pointedSkill(): SkillDetail | undefined {
    if (this.pointedSlot === undefined) return undefined;
    const skill = this.own?.skillSlots[this.pointedSlot]?.skill;
    return skill !== undefined && clientSkillOf(skill.skillId) !== undefined ? skill : undefined;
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
    this.usableCells.forEach((cell, index) => {
      const itemId = own.usableItemSlots[index] ?? 0;
      showCooldown(cell, itemId === 0 ? undefined : own.itemCooldowns.get(itemId), now);
    });
    this.skillCells.forEach((cell, index) => {
      const skill = own.skillSlots[index]?.skill;
      showCooldown(cell, skill === undefined ? undefined : this.skillCooldownOf(skill.skillId), now);
      // a skill that cannot be used now is dimmed
      toggleData(cell, 'dimmed', skill !== undefined && this.skillInactive(skill.skillId, now));
    });
    const key = String(own.version);
    if (key === this.shown) return;
    this.shown = key;
    this.usableCells.forEach((cell, index) => {
      const itemId = own.usableItemSlots[index] ?? 0;
      if (itemId === 0) {
        fillSlot(cell, undefined, '');
        return;
      }
      const count = countOfItem(own, itemId);
      fillSlot(cell, this.catalog.url(this.catalog.itemArt(itemId).icon), String(count));
      toggleData(cell, 'dimmed', count === 0);
    });
    this.skillCells.forEach((cell, index) => {
      const skill = own.skillSlots[index]?.skill;
      const icon = skill === undefined ? undefined : this.catalog.skillIcon(skill.skillId);
      fillSlot(cell, icon === undefined ? undefined : this.catalog.url(icon), '');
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
  const cooldown = element('span', 'hud-cooldown');
  cooldown.hidden = true;
  cell.append(icon, cooldown, element('span', 'hud-qty'), label);
  return cell;
}

// fillSlot shows the picture in the slot with the count, or empties it with no picture.
function fillSlot(cell: HTMLElement, url: string | undefined, count: string): void {
  const icon = cell.querySelector('img');
  const quantity = cell.querySelector('.hud-qty');
  toggleData(cell, 'filled', url !== undefined);
  toggleData(cell, 'dimmed', false);
  if (icon !== null) {
    icon.hidden = url === undefined;
    if (url !== undefined) icon.src = url;
  }
  if (quantity !== null) quantity.textContent = count;
}

// showCooldown darkens the slot over the part of the cooldown that is left at the time, from the top
// and round, with the seconds that are left, or shows nothing of it when there is none.
function showCooldown(cell: HTMLElement, cooldown: Cooldown | undefined, now: number): void {
  const shade = cell.querySelector<HTMLElement>('.hud-cooldown');
  if (shade === null) return;
  const left = cooldownLeft(cooldown, now);
  shade.hidden = left === 0;
  if (left === 0) return;
  shade.style.setProperty('--cooldown-passed', `${cooldownPassed(cooldown, now) * 360}deg`);
  const label = secondsLeftLabel(left);
  if (shade.textContent !== label) shade.textContent = label;
}
