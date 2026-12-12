// The keys of the game, as KeyboardEvent.key says them in lower case. The keys of the slots of the
// skills and of the items that are used are the player's to change; the others are fixed.

// NORMAL_ATTACK_KEY aims the normal attack, which is not in a slot.
export const NORMAL_ATTACK_KEY = 'a';
// PICK_UP_KEY picks up the nearest item.
export const PICK_UP_KEY = 'f';
// PANELS_KEY opens the book of the equipment, the inventory, the potential and the stats, or closes it.
export const PANELS_KEY = 'b';
// MEDITATE_KEY begins the seclusion, or ends it.
export const MEDITATE_KEY = 'm';
// WORLD_MAP_KEY opens the world map, or closes it.
export const WORLD_MAP_KEY = 'n';
// CAMERA_KEY takes the camera back to the character, and twice locks or unlocks it.
export const CAMERA_KEY = ' ';
// SETTINGS_KEY opens the settings, or closes them.
export const SETTINGS_KEY = 'escape';

// FIXED_KEYS are the keys that no slot can take: the ones above, Enter of the chat and the keys of
// the zoom.
const FIXED_KEYS: ReadonlySet<string> = new Set([
  NORMAL_ATTACK_KEY, PICK_UP_KEY, PANELS_KEY, MEDITATE_KEY, WORLD_MAP_KEY, CAMERA_KEY, SETTINGS_KEY, 'enter', '+',
  '=', '-',
]);

// DEFAULT_KEYS are the rows of slots that have keys: the skills (Q to Y at first) and the items that
// are used (1 to 6 at first), with the keys that each row has at first.
export const DEFAULT_KEYS = {
  skill: ['q', 'w', 'e', 'r', 't', 'y'],
  usable: ['1', '2', '3', '4', '5', '6'],
} as const satisfies Record<string, readonly string[]>;

// SlotRow is a row of slots that have keys.
export type SlotRow = keyof typeof DEFAULT_KEYS;

// KeyedSlot is a slot that has a key: its row and its index in the row.
export interface KeyedSlot {
  row: SlotRow;
  index: number;
}

// SlotKeys are the keys of each row of slots, in the order of the slots.
export type SlotKeys = Record<SlotRow, readonly string[]>;

// KeyRefusal is why a key cannot be given to a slot: it is one of the fixed keys, another slot has
// it, or it is not a single sign (a letter, a digit or a mark).
export type KeyRefusal =
  | { reason: 'fixed' }
  | { reason: 'taken'; by: KeyedSlot }
  | { reason: 'unusable' };

// NO_KEY is the key of a slot that the player left with none: no key reaches it until one is set.
export const NO_KEY = '';

// KeyBindings are the keys of the slots: each slot has a key of its own, which is no fixed key, or
// none (NO_KEY).
export class KeyBindings {
  private keys: Record<SlotRow, string[]>;

  // the keys that were kept are taken when they are all of a usable form or none, and different,
  // and the keys of the start otherwise
  constructor(kept?: unknown) {
    this.keys = validKeys(kept) ?? defaultKeys();
  }

  // current is the keys of each row, as they are kept.
  get current(): SlotKeys {
    return { skill: [...this.keys.skill], usable: [...this.keys.usable] };
  }

  // slotOf is the slot that has the key, or nothing; no slot has NO_KEY.
  slotOf(key: string): KeyedSlot | undefined {
    if (key === NO_KEY) return undefined;
    for (const row of slotRows()) {
      const index = this.keys[row].indexOf(key);
      if (index >= 0) return { row, index };
    }
    return undefined;
  }

  // keyOf is the key of the slot, NO_KEY when it has none.
  keyOf(slot: KeyedSlot): string {
    return this.keys[slot.row][slot.index] ?? NO_KEY;
  }

  // bind gives the key to the slot, or says why it does not: a key that another slot has is refused,
  // and the slot keeps the key it had.
  bind(slot: KeyedSlot, key: string): KeyRefusal | undefined {
    if (FIXED_KEYS.has(key)) return { reason: 'fixed' };
    if (!isUsableKey(key)) return { reason: 'unusable' };
    const holder = this.slotOf(key);
    if (holder !== undefined && (holder.row !== slot.row || holder.index !== slot.index)) {
      return { reason: 'taken', by: holder };
    }
    this.keys[slot.row][slot.index] = key;
    return undefined;
  }

  // clear leaves the slot with no key.
  clear(slot: KeyedSlot): void {
    this.keys[slot.row][slot.index] = NO_KEY;
  }

  // reset gives every slot its key of the start.
  reset(): void {
    this.keys = defaultKeys();
  }
}

// keyLabel is how a key is written to the player: a letter in upper case, Esc, Space, and nothing
// for NO_KEY.
export function keyLabel(key: string): string {
  if (key === SETTINGS_KEY) return 'Esc';
  if (key === CAMERA_KEY) return 'Space';
  return key.toUpperCase();
}

// isUsableKey says whether a key can be given to a slot: one sign, not a space.
function isUsableKey(key: string): boolean {
  return [...key].length === 1 && key.trim() === key;
}

function slotRows(): SlotRow[] {
  return Object.keys(DEFAULT_KEYS) as SlotRow[];
}

function defaultKeys(): Record<SlotRow, string[]> {
  return { skill: [...DEFAULT_KEYS.skill], usable: [...DEFAULT_KEYS.usable] };
}

// validKeys is the keys that were kept, when each row has as many keys as its slots, each of a
// usable form or NO_KEY, none fixed and all but NO_KEY different; otherwise nothing.
function validKeys(kept: unknown): Record<SlotRow, string[]> | undefined {
  if (typeof kept !== 'object' || kept === null) return undefined;
  const keys = defaultKeys();
  const seen = new Set<string>();
  for (const row of slotRows()) {
    const given: unknown = (kept as Record<string, unknown>)[row];
    if (!Array.isArray(given) || given.length !== DEFAULT_KEYS[row].length) return undefined;
    for (const key of given) {
      if (key === NO_KEY) continue;
      if (typeof key !== 'string' || !isUsableKey(key) || FIXED_KEYS.has(key) || seen.has(key)) {
        return undefined;
      }
      seen.add(key);
    }
    keys[row] = [...(given as string[])];
  }
  return keys;
}
