import { KeyBindings, type KeyedSlot, type KeyRefusal, type SlotKeys } from '../game/keyBindings.js';
import { isLanguage } from '../i18n/languages.js';
import { PAN_PIXELS_PER_SECOND, PAN_SPEED } from '../render/cameraFocus.js';
import { NO_OFFSET, type OverlayOffset } from '../ui/overlayPlacement.js';

// SoundPreferences are how loud the game is: the volume of all of it, of the music and of the sound
// effects, each from 0 to 1 (what is heard is the product of all and of its own), and whether it is
// muted.
export interface SoundPreferences {
  masterVolume: number;
  musicVolume: number;
  soundEffectsVolume: number;
  muted: boolean;
}

// DEFAULT_SOUND is the sound of the start.
export const DEFAULT_SOUND: Readonly<SoundPreferences> = {
  masterVolume: 0.8, musicVolume: 0.6, soundEffectsVolume: 0.7, muted: false,
};

// KeptPreferences are the preferences as the browser keeps them.
export interface KeptPreferences {
  language: string;
  panPixelsPerSecond: number;
  keys: SlotKeys;
  sound: SoundPreferences;
  // showBubbles is whether the bubbles with the lines that characters say are shown
  showBubbles: boolean;
  // overlays are how far each overlay was moved from its middle, by its name
  overlays: Readonly<Record<string, OverlayOffset>>;
}

// PreferenceMemory keeps the preferences of the player between visits: what it loads is checked, so
// it may hold anything, or nothing.
export interface PreferenceMemory {
  load(): unknown;
  save(preferences: KeptPreferences): void;
}

// Preferences are what the player sets for this browser: the language, how fast the camera pans
// while it is not locked on the character, the keys of the slots, the sound, and where each overlay
// was moved to. Each change is kept at once and told.
export class Preferences {
  readonly keys: KeyBindings;
  private chosenLanguage: string;
  private pan: number;
  private soundPreferences: SoundPreferences;
  private bubbles: boolean;
  private overlays: Record<string, OverlayOffset>;
  private readonly listeners: Array<() => void> = [];

  // firstLanguage is the language of a player who has chosen none (languages.ts).
  constructor(private readonly memory: PreferenceMemory, firstLanguage: string) {
    const kept = memory.load();
    const fields = typeof kept === 'object' && kept !== null ? kept as Record<string, unknown> : {};
    this.chosenLanguage = isLanguage(fields['language']) ? fields['language'] : firstLanguage;
    this.keys = new KeyBindings(fields['keys']);
    this.pan = typeof fields['panPixelsPerSecond'] === 'number'
      ? panSpeedWithin(fields['panPixelsPerSecond'])
      : PAN_PIXELS_PER_SECOND;
    this.soundPreferences = soundOf(fields['sound']);
    this.bubbles = typeof fields['showBubbles'] === 'boolean' ? fields['showBubbles'] : true;
    this.overlays = overlaysOf(fields['overlays']);
  }

  // language is the code of the language of every word.
  get language(): string {
    return this.chosenLanguage;
  }

  // setLanguage chooses the language of the code; a code that is no language changes nothing.
  setLanguage(code: string): void {
    if (!isLanguage(code) || code === this.chosenLanguage) return;
    this.chosenLanguage = code;
    this.changed();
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

  // sound is how loud the game is.
  get sound(): SoundPreferences {
    return { ...this.soundPreferences };
  }

  // setSound sets how loud the game is: a volume is held from 0 to 1.
  setSound(sound: SoundPreferences): void {
    this.soundPreferences = soundOf(sound);
    this.changed();
  }

  // showBubbles is whether the bubbles over the characters, with the lines that they say, are shown.
  get showBubbles(): boolean {
    return this.bubbles;
  }

  // setShowBubbles shows the bubbles or hides them.
  setShowBubbles(show: boolean): void {
    this.bubbles = show;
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

  // overlayOffset is how far the overlay of the name was moved from its middle; none at first.
  overlayOffset(name: string): OverlayOffset {
    return this.overlays[name] ?? NO_OFFSET;
  }

  // setOverlayOffset keeps how far the overlay of the name was moved from its middle.
  setOverlayOffset(name: string, offset: OverlayOffset): void {
    this.overlays = { ...this.overlays, [name]: { x: offset.x, y: offset.y } };
    this.changed();
  }

  // onChange calls the listener after each change.
  onChange(listener: () => void): void {
    this.listeners.push(listener);
  }

  private changed(): void {
    this.memory.save({
      language: this.chosenLanguage, panPixelsPerSecond: this.pan, keys: this.keys.current, sound: this.sound,
      showBubbles: this.bubbles, overlays: this.overlays,
    });
    for (const listener of this.listeners) listener();
  }
}

// panSpeedWithin is the speed held in PAN_SPEED, the speed of the start for one that is no number.
function panSpeedWithin(pixelsPerSecond: number): number {
  if (!Number.isFinite(pixelsPerSecond)) return PAN_PIXELS_PER_SECOND;
  return Math.min(PAN_SPEED.max, Math.max(PAN_SPEED.min, pixelsPerSecond));
}

// soundOf is the sound that was kept, each value that is wrong or missing taken from the start, and a
// volume held from 0 to 1.
function soundOf(kept: unknown): SoundPreferences {
  const fields = typeof kept === 'object' && kept !== null ? kept as Record<string, unknown> : {};
  return {
    masterVolume: volumeOf(fields['masterVolume'], DEFAULT_SOUND.masterVolume),
    musicVolume: volumeOf(fields['musicVolume'], DEFAULT_SOUND.musicVolume),
    soundEffectsVolume: volumeOf(fields['soundEffectsVolume'], DEFAULT_SOUND.soundEffectsVolume),
    muted: typeof fields['muted'] === 'boolean' ? fields['muted'] : DEFAULT_SOUND.muted,
  };
}

// volumeOf is the volume held from 0 to 1, or the one of the start for one that is no number.
function volumeOf(kept: unknown, start: number): number {
  if (typeof kept !== 'number' || !Number.isFinite(kept)) return start;
  return Math.min(1, Math.max(0, kept));
}

// overlaysOf is the offsets of the overlays that were kept, by name: one that is not two finite
// numbers is left out, so that overlay stands in its middle.
function overlaysOf(kept: unknown): Record<string, OverlayOffset> {
  const fields = typeof kept === 'object' && kept !== null ? kept as Record<string, unknown> : {};
  const overlays: Record<string, OverlayOffset> = {};
  for (const [name, value] of Object.entries(fields)) {
    const offset = typeof value === 'object' && value !== null ? value as Record<string, unknown> : {};
    const { x, y } = offset;
    if (typeof x === 'number' && Number.isFinite(x) && typeof y === 'number' && Number.isFinite(y)) {
      overlays[name] = { x, y };
    }
  }
  return overlays;
}
