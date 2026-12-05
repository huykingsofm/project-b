import { KeyBindings, type KeyedSlot, type KeyRefusal, type SlotKeys } from '../game/keyBindings.js';
import { PAN_PIXELS_PER_SECOND, PAN_SPEED } from '../render/cameraFocus.js';

// KeptPreferences are the preferences as the browser keeps them.
export interface KeptPreferences {
  panPixelsPerSecond: number;
  keys: SlotKeys;
}

// PreferenceMemory keeps the preferences of the player between visits: what it loads is checked, so
// it may hold anything, or nothing.
export interface PreferenceMemory {
  load(): unknown;
  save(preferences: KeptPreferences): void;
}

// Preferences are what the player sets for this browser: how fast the camera pans while it is not
// locked on the character, and the keys of the slots. Each change is kept at once and told.
export class Preferences {
  readonly keys: KeyBindings;
  private pan: number;
  private readonly listeners: Array<() => void> = [];

  constructor(private readonly memory: PreferenceMemory) {
    const kept = memory.load();
    const fields = typeof kept === 'object' && kept !== null ? kept as Record<string, unknown> : {};
    this.keys = new KeyBindings(fields['keys']);
    this.pan = typeof fields['panPixelsPerSecond'] === 'number'
      ? panSpeedWithin(fields['panPixelsPerSecond'])
      : PAN_PIXELS_PER_SECOND;
  }

  // panPixelsPerSecond is how fast the camera pans, in pixels of the screen a second.
  get panPixelsPerSecond(): number {
    return this.pan;
  }

  // setPanSpeed sets how fast the camera pans, held in PAN_SPEED.
  setPanSpeed(pixelsPerSecond: number): void {
    this.pan = panSpeedWithin(pixelsPerSecond);
    this.changed();
  }

  // bindKey gives the key to the slot, or says why it does not and changes nothing.
  bindKey(slot: KeyedSlot, key: string): KeyRefusal | undefined {
    const refusal = this.keys.bind(slot, key);
    if (refusal === undefined) this.changed();
    return refusal;
  }

  // clearKey leaves the slot with no key.
  clearKey(slot: KeyedSlot): void {
    this.keys.clear(slot);
    this.changed();
  }

  // resetKeys gives every slot its key of the start.
  resetKeys(): void {
    this.keys.reset();
    this.changed();
  }

  // onChange calls the listener after each change.
  onChange(listener: () => void): void {
    this.listeners.push(listener);
  }

  private changed(): void {
    this.memory.save({ panPixelsPerSecond: this.pan, keys: this.keys.current });
    for (const listener of this.listeners) listener();
  }
}

// panSpeedWithin is the speed held in PAN_SPEED, the speed of the start for one that is no number.
function panSpeedWithin(pixelsPerSecond: number): number {
  if (!Number.isFinite(pixelsPerSecond)) return PAN_PIXELS_PER_SECOND;
  return Math.min(PAN_SPEED.max, Math.max(PAN_SPEED.min, pixelsPerSecond));
}
