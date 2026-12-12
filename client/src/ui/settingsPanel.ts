import {
  DEFAULT_KEYS, keyLabel, NO_KEY, type KeyedSlot, type KeyRefusal, type SlotKeys, type SlotRow,
} from '../game/keyBindings.js';
import { AUTO_PICKUP_BITS, AUTO_TARGET_BITS, type Auto } from '../app/auto.js';
import type { AutoChoices } from '../game/commands.js';
import type { SoundPreferences } from '../app/preferences.js';
import { PAN_SPEED } from '../render/cameraFocus.js';
import { askToConfirm } from './confirmQuestion.js';
import { element } from './element.js';
import { logOutIcon } from './logOutIcon.js';
import type { ClientKey } from '../i18n/clientWords.js';
import { LANGUAGES } from '../i18n/languages.js';
import type { Words } from '../i18n/words.js';
import type { Tooltip } from './tooltip.js';
import './settings.css';

// SettingsChoices are what the panel shows and changes: the language, how fast the camera pans, the
// keys of the slots and the sound, each change kept by the owner.
export interface SettingsChoices {
  readonly language: string;
  readonly panPixelsPerSecond: number;
  readonly keys: { readonly current: SlotKeys };
  readonly sound: SoundPreferences;
  readonly showBubbles: boolean;
  setLanguage(code: string): void;
  setPanSpeed(pixelsPerSecond: number): void;
  setSound(sound: SoundPreferences): void;
  setShowBubbles(show: boolean): void;
  bindKey(slot: KeyedSlot, key: string): KeyRefusal | undefined;
  clearKey(slot: KeyedSlot): void;
  resetKeys(): void;
}

// SETTINGS_TABS are the tabs of the panel, in order: the general ones (the language), the control
// of the camera, the auto, the keys of the slots, and the sound.
const SETTINGS_TABS = ['general', 'control', 'auto', 'keys', 'sound'] as const;

// SettingsTab is a tab of the panel.
type SettingsTab = (typeof SETTINGS_TABS)[number];

// RefusalText writes why a slot does not take a key, shown as its label.
type RefusalText<Refusal extends KeyRefusal> = (
  words: Words, refusal: Refusal, key: string, slotName: (slot: KeyedSlot) => string,
) => string;

// REFUSAL_TEXT is what the player is told of a key that a slot cannot take, by why (R0: a new
// reason is a new entry).
const REFUSAL_TEXT: { [Reason in KeyRefusal['reason']]: RefusalText<Extract<KeyRefusal, { reason: Reason }>> } = {
  fixed: (words, _refusal, key) => words.t('ui.keys.fixed', { key }),
  taken: (words, refusal, key, slotName) => words.t('ui.keys.taken', { key, slot: slotName(refusal.by) }),
  unusable: (words) => words.t('ui.keys.unusable'),
};

// VOLUME_KEYS are the words of each volume of the sound.
const VOLUME_KEYS = {
  masterVolume: 'ui.settings.master_volume',
  musicVolume: 'ui.settings.music_volume',
  soundEffectsVolume: 'ui.settings.sound_effects_volume',
} as const satisfies Record<string, ClientKey>;

// SettingsPanel is the panel of the settings, in the middle of the screen, with four tabs: the
// language, each written in itself, which changes every word at once, and the red button of the log
// out, which asks first; how fast the camera pans while
// it is not locked; the keys of the slots of the skills and of the items that are used; and the
// sound (the volume of all of it, of the music, of the sound effects, and the mute), heard at once.
// A key is set by pressing its button and then the key; while it waits, no other key reaches the
// game, and Esc stops it. A key that is fixed or that another slot has is refused, with why. The ×
// beside a key leaves its slot with none, until one is set. Its words, the names of the tabs too,
// are drawn again when the language changes.
export class SettingsPanel {
  readonly root = element('section', 'settings-panel');
  // bar is the bar of the title, by which the player drags the panel
  readonly bar = element('header', 'settings-title');
  private readonly tabButtons = new Map<SettingsTab, HTMLButtonElement>();
  private readonly pages = new Map<SettingsTab, HTMLElement>();
  private readonly speed = document.createElement('input');
  private readonly speedValue = element('output', 'settings-value');
  private readonly volumes = {
    masterVolume: document.createElement('input'),
    musicVolume: document.createElement('input'),
    soundEffectsVolume: document.createElement('input'),
  };
  private readonly volumeValues = {
    masterVolume: element('output', 'settings-value'),
    musicVolume: element('output', 'settings-value'),
    soundEffectsVolume: element('output', 'settings-value'),
  };
  private readonly mute = document.createElement('input');
  private readonly showBubbles = document.createElement('input');
  private readonly languageButtons = new Map<string, HTMLButtonElement>();
  private readonly keyButtons = new Map<string, HTMLButtonElement>();
  private readonly autoBoxes: Array<() => void> = [];
  private readonly message = element('p', 'settings-message');
  private waiting: { slot: KeyedSlot; stop: () => void } | undefined;

  constructor(
    private readonly choices: SettingsChoices,
    private readonly words: Words,
    private readonly tooltip: Tooltip,
    private readonly logOut: () => void,
    private readonly auto: Pick<Auto, 'choices' | 'choose'>,
  ) {
    this.root.hidden = true;
    this.root.setAttribute('role', 'dialog');
    const title = this.bar;
    const name = element('h2', '');
    const close = element('button', 'settings-close');
    close.type = 'button';
    close.textContent = '×';
    close.addEventListener('click', () => this.close());
    tooltip.attach(close, () => ({ of: 'word', title: 'ui.close' }));
    title.append(name, close);
    const tabs = element('nav', 'settings-tabs');
    tabs.setAttribute('role', 'tablist');
    for (const tab of SETTINGS_TABS) {
      const button = element('button', 'settings-tab');
      button.type = 'button';
      button.setAttribute('role', 'tab');
      words.bind(() => {
        button.textContent = words.t(`ui.settings.tab.${tab}`);
      });
      button.addEventListener('click', () => this.showTab(tab));
      this.tabButtons.set(tab, button);
      tabs.append(button);
    }
    words.bind(() => {
      name.textContent = words.t('ui.settings');
      this.root.setAttribute('aria-label', name.textContent);
      close.setAttribute('aria-label', words.t('ui.close'));
      this.refresh();
    });
    this.pages.set('general', this.makeGeneral());
    this.pages.set('control', this.makeControl());
    this.pages.set('auto', this.makeAuto());
    this.pages.set('keys', this.makeKeys());
    this.pages.set('sound', this.makeSound());
    this.root.append(title, tabs, ...this.pages.values());
    this.showTab('general');
  }

  // isOpen says whether the panel is shown.
  get isOpen(): boolean {
    return !this.root.hidden;
  }

  // open shows the panel, as the settings are.
  open(): void {
    this.root.hidden = false;
    this.refresh();
  }

  // close hides the panel, and stops waiting for a key.
  close(): void {
    this.stopWaiting();
    this.root.hidden = true;
  }

  private showTab(tab: SettingsTab): void {
    this.stopWaiting();
    for (const [each, button] of this.tabButtons) {
      button.setAttribute('aria-selected', String(each === tab));
      const page = this.pages.get(each);
      if (page !== undefined) page.hidden = each !== tab;
    }
  }

  private makeGeneral(): HTMLElement {
    const page = element('div', 'settings-page');
    const name = element('h3', 'settings-heading');
    const list = element('div', 'settings-languages');
    this.words.bind(() => {
      name.textContent = this.words.t('ui.settings.language');
      list.setAttribute('aria-label', name.textContent);
    });
    list.setAttribute('role', 'radiogroup');
    for (const language of LANGUAGES) {
      const button = element('button', 'settings-language');
      button.type = 'button';
      button.setAttribute('role', 'radio');
      button.lang = language.code;
      button.textContent = language.nativeName;
      button.addEventListener('click', () => {
        this.choices.setLanguage(language.code);
        this.refresh();
      });
      this.languageButtons.set(language.code, button);
      list.append(button);
    }
    page.append(name, list, this.makeShowBubbles(), this.makeLogOut());
    return page;
  }

  // makeShowBubbles is the box that shows or hides the bubbles with the lines that characters say.
  private makeShowBubbles(): HTMLElement {
    const label = element('label', 'settings-row');
    const name = element('span', '');
    this.words.bind(() => {
      name.textContent = this.words.t('ui.settings.show_bubbles');
    });
    this.showBubbles.type = 'checkbox';
    this.showBubbles.addEventListener('change', () => {
      this.choices.setShowBubbles(this.showBubbles.checked);
    });
    label.append(name, this.showBubbles);
    return label;
  }

  // makeLogOut is the red button of the log out, which asks first.
  private makeLogOut(): HTMLElement {
    const box = element('div', 'settings-log-out-box');
    const button = element('button', 'settings-log-out');
    button.type = 'button';
    const label = element('span', '');
    button.append(logOutIcon(), label);
    this.words.bind(() => {
      label.textContent = this.words.t('ui.settings.log_out');
    });
    button.addEventListener('click', async () => {
      button.hidden = true;
      const confirmed = await askToConfirm(box, this.words, 'ui.settings.log_out_question', 'settings-key');
      button.hidden = false;
      if (confirmed) this.logOut();
    });
    box.append(button);
    return box;
  }

  private makeControl(): HTMLElement {
    const page = element('div', 'settings-page');
    const label = element('label', 'settings-row');
    const name = element('span', '');
    this.speed.type = 'range';
    this.speed.min = String(PAN_SPEED.min);
    this.speed.max = String(PAN_SPEED.max);
    this.speed.step = String(PAN_SPEED.step);
    this.speed.addEventListener('input', () => {
      this.choices.setPanSpeed(Number(this.speed.value));
      this.speedValue.textContent = String(this.choices.panPixelsPerSecond);
    });
    label.append(name, this.speed, this.speedValue);
    const note = element('p', 'settings-note');
    this.words.bind(() => {
      name.textContent = this.words.t('ui.settings.pan_speed');
      note.textContent = this.words.t('ui.settings.pan_speed_note');
    });
    page.append(label, note);
    return page;
  }

  // makeAuto is the tab of the auto: whom it goes after and what it picks up, boxes that change the
  // choices at once, and whether items come first.
  private makeAuto(): HTMLElement {
    const page = element('div', 'settings-page');
    const heading = (key: ClientKey) => {
      const name = element('h3', 'settings-heading');
      this.words.bind(() => {
        name.textContent = this.words.t(key);
      });
      page.append(name);
    };
    const box = (key: ClientKey, isOn: () => boolean, change: (on: boolean) => AutoChoices) => {
      const label = element('label', 'settings-row');
      const name = element('span', '');
      this.words.bind(() => {
        name.textContent = this.words.t(key);
      });
      const input = document.createElement('input');
      input.type = 'checkbox';
      input.addEventListener('change', () => this.auto.choose(change(input.checked)));
      this.autoBoxes.push(() => {
        input.checked = isOn();
      });
      label.append(input, name);
      page.append(label);
    };
    const bitBox = (
      key: ClientKey, field: 'targetKinds' | 'pickupGroups', bit: number,
    ) => box(
      key,
      () => (this.auto.choices[field] & bit) !== 0,
      (on) => ({ ...this.auto.choices, [field]: on ? this.auto.choices[field] | bit : this.auto.choices[field] & ~bit }),
    );
    heading('ui.settings.auto.targets');
    bitBox('ui.settings.auto.target.monsters', 'targetKinds', AUTO_TARGET_BITS.monsters);
    bitBox('ui.settings.auto.target.other_group_players', 'targetKinds', AUTO_TARGET_BITS.otherGroupPlayers);
    bitBox('ui.settings.auto.target.own_group_players', 'targetKinds', AUTO_TARGET_BITS.ownGroupPlayers);
    heading('ui.settings.auto.pickup');
    bitBox('ui.settings.auto.pickup.equipment', 'pickupGroups', AUTO_PICKUP_BITS.equipment);
    bitBox('ui.settings.auto.pickup.skill_books', 'pickupGroups', AUTO_PICKUP_BITS.skillBooks);
    bitBox('ui.settings.auto.pickup.usable', 'pickupGroups', AUTO_PICKUP_BITS.usable);
    bitBox('ui.settings.auto.pickup.material', 'pickupGroups', AUTO_PICKUP_BITS.material);
    box(
      'ui.settings.auto.skip_owned_skill_books',
      () => this.auto.choices.skipOwnedSkillBooks,
      (on) => ({ ...this.auto.choices, skipOwnedSkillBooks: on }),
    );
    box(
      'ui.settings.auto.items_first',
      () => this.auto.choices.itemsFirst,
      (on) => ({ ...this.auto.choices, itemsFirst: on }),
    );
    return page;
  }

  private makeKeys(): HTMLElement {
    const page = element('div', 'settings-page');
    for (const row of Object.keys(DEFAULT_KEYS) as SlotRow[]) {
      const group = element('div', 'settings-keys');
      DEFAULT_KEYS[row].forEach((_key, index) => {
        const label = element('span', '');
        const button = element('button', 'settings-key');
        button.type = 'button';
        button.addEventListener('click', () => this.waitForKey({ row, index }));
        this.keyButtons.set(slotKey({ row, index }), button);
        const clear = element('button', 'settings-clear');
        clear.type = 'button';
        clear.textContent = '×';
        this.words.bind(() => {
          label.textContent = this.slotName({ row, index });
          clear.setAttribute('aria-label', this.words.t('ui.keys.clear_of', { slot: label.textContent }));
        });
        this.tooltip.attach(clear, () => ({ of: 'word', title: 'ui.keys.clear' }));
        clear.addEventListener('click', () => {
          this.stopWaiting();
          this.message.textContent = '';
          this.choices.clearKey({ row, index });
          this.refresh();
        });
        group.append(label, button, clear);
      });
      page.append(group);
    }
    const reset = element('button', 'settings-reset');
    reset.type = 'button';
    this.words.bind(() => {
      reset.textContent = this.words.t('ui.keys.reset');
    });
    reset.addEventListener('click', () => {
      this.stopWaiting();
      this.choices.resetKeys();
      this.message.textContent = '';
      this.refresh();
    });
    page.append(this.message, reset);
    return page;
  }

  private makeSound(): HTMLElement {
    const page = element('div', 'settings-page');
    for (const volume of Object.keys(this.volumes) as Array<keyof typeof this.volumes>) {
      const label = element('label', 'settings-row');
      const name = element('span', '');
      this.words.bind(() => {
        name.textContent = this.words.t(VOLUME_KEYS[volume]);
      });
      const input = this.volumes[volume];
      input.type = 'range';
      input.min = '0';
      input.max = '100';
      input.step = '1';
      input.addEventListener('input', () => {
        this.choices.setSound({ ...this.choices.sound, [volume]: Number(input.value) / 100 });
        this.refresh();
      });
      label.append(name, input, this.volumeValues[volume]);
      page.append(label);
    }
    const label = element('label', 'settings-row');
    const name = element('span', '');
    this.words.bind(() => {
      name.textContent = this.words.t('ui.settings.mute');
    });
    this.mute.type = 'checkbox';
    this.mute.addEventListener('change', () => {
      this.choices.setSound({ ...this.choices.sound, muted: this.mute.checked });
    });
    label.append(name, this.mute);
    page.append(label);
    return page;
  }

  // waitForKey takes the next key that is pressed for the slot, before the game sees it.
  private waitForKey(slot: KeyedSlot): void {
    this.stopWaiting();
    this.message.textContent = '';
    const button = this.keyButtons.get(slotKey(slot));
    if (button !== undefined) button.textContent = this.words.t('ui.keys.press');
    const onKey = (event: KeyboardEvent): void => {
      if (event.repeat) return;
      event.preventDefault();
      event.stopPropagation();
      this.stopWaiting();
      const key = event.key.toLowerCase();
      if (key === 'escape') return;
      const refusal = this.choices.bindKey(slot, key);
      this.message.textContent = refusal === undefined ? '' : this.refusalText(refusal, key);
      this.refresh();
    };
    window.addEventListener('keydown', onKey, { capture: true });
    this.waiting = {
      slot,
      stop: () => window.removeEventListener('keydown', onKey, { capture: true }),
    };
  }

  // slotName is the name of the slot for the player: its row and its number from 1.
  private slotName(slot: KeyedSlot): string {
    return this.words.t(`ui.slot_row.${slot.row}`, { number: slot.index + 1 });
  }

  // refusalText says why the slot does not take the key.
  private refusalText(refusal: KeyRefusal, key: string): string {
    const text = REFUSAL_TEXT[refusal.reason] as RefusalText<KeyRefusal>;
    return text(this.words, refusal, keyLabel(key), (slot) => this.slotName(slot));
  }

  private stopWaiting(): void {
    if (this.waiting === undefined) return;
    this.waiting.stop();
    this.waiting = undefined;
    this.refresh();
  }

  // refresh shows the settings as they are.
  private refresh(): void {
    for (const [code, button] of this.languageButtons) {
      button.setAttribute('aria-checked', String(code === this.choices.language));
    }
    this.speed.value = String(this.choices.panPixelsPerSecond);
    this.speedValue.textContent = String(this.choices.panPixelsPerSecond);
    const sound = this.choices.sound;
    for (const volume of Object.keys(this.volumes) as Array<keyof typeof this.volumes>) {
      const percent = Math.round(sound[volume] * 100);
      this.volumes[volume].value = String(percent);
      this.volumeValues[volume].textContent = `${percent} %`;
    }
    this.mute.checked = sound.muted;
    this.showBubbles.checked = this.choices.showBubbles;
    for (const show of this.autoBoxes) show();
    const keys = this.choices.keys.current;
    for (const row of Object.keys(DEFAULT_KEYS) as SlotRow[]) {
      keys[row].forEach((key, index) => {
        const button = this.keyButtons.get(slotKey({ row, index }));
        if (button !== undefined) button.textContent = key === NO_KEY ? this.words.t('ui.keys.none') : keyLabel(key);
      });
    }
  }
}

function slotKey(slot: KeyedSlot): string {
  return `${slot.row}-${slot.index}`;
}
