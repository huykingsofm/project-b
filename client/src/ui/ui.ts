import { KEY_FACTOR } from '../render/zoom.js';
import { askToConfirm } from './confirmQuestion.js';
import { element } from './element.js';
import type { LookChoice, ShownBody } from './lookChoices.js';
import type { StartChoice } from './startChoices.js';
import type { Words } from '../i18n/words.js';
import type { ChatLine } from '../world/model.js';

// The DOM around the canvas: the login, the line of status and the chat. It changes
// what it shows and tells whoever listens what the player typed; it holds no state of the game.
// Every word is drawn again when the language changes.

const CHAT_LINES = 8;

// LoginChoice is what a player chose at the login: to go on with the guest that the browser keeps
// (continue), or a name, the group that they typed, the look and the zone to start in that they
// chose for a new guest or a temporary account.
export type LoginChoice =
  | { kind: 'continue' }
  | { kind: 'guest' | 'temporary'; name: string; group: string; lookId: number; startZone: number };

// LoginOptions say what the login offers besides a new guest: a temporary account (development
// only), and going on with the guest that the browser keeps, after the player logged out; and the
// looks that a new character is made with and the zones that it starts in, the first of each
// chosen at the start.
export interface LoginOptions {
  withTemporary: boolean;
  keptGuest: boolean;
  looks: readonly LookChoice[];
  starts: readonly StartChoice[];
}

export class Ui {
  private readonly status = element('div', 'status');
  private readonly respawnNotice = element('div', 'respawn-notice');
  private readonly chatLog = element('div', 'chat-log');
  private readonly chatInput = element('input', 'chat-input');
  private readonly chat = element('div', 'chat');
  private chatListener: ((text: string) => void) | undefined;
  private zoomListener: ((factor: number) => void) | undefined;
  private shown = 0;
  private lines: readonly ChatLine[] = [];
  private statusText: (() => string) | undefined;

  constructor(private readonly root: HTMLElement, private readonly words: Words) {
    words.bind(() => {
      this.chatInput.placeholder = words.t('ui.chat.placeholder');
      this.status.textContent = this.statusText?.() ?? '';
      this.shown = -1;
      this.showChat(this.lines);
    });
    this.chat.hidden = true;
    this.chat.append(this.chatLog, this.chatInput);
    this.respawnNotice.hidden = true;
    root.append(this.status, this.respawnNotice, this.chat);
    window.addEventListener('keydown', (event) => {
      if (document.activeElement !== this.chatInput && (event.key === '+' || event.key === '=')) {
        this.zoomListener?.(KEY_FACTOR);
      } else if (document.activeElement !== this.chatInput && event.key === '-') {
        this.zoomListener?.(1 / KEY_FACTOR);
      }
      if (event.key === 'Enter' && !this.chat.hidden && document.activeElement !== this.chatInput) {
        this.chatInput.focus();
        event.preventDefault();
      }
    });
    this.chatInput.addEventListener('keydown', (event) => {
      if (event.key === 'Escape') this.chatInput.blur();
      // an Enter that ends a word of an input method (Japanese, Chinese) does not send the chat
      if (event.key !== 'Enter' || event.isComposing) return;
      const text = this.chatInput.value.trim();
      this.chatInput.value = '';
      this.chatInput.blur();
      if (text !== '') this.chatListener?.(text);
    });
  }

  // showChatBox shows the chat, which the login does not have.
  showChatBox(): void {
    this.chat.hidden = false;
  }

  // askLogin shows the login and returns what the player chose: the name that they give, the group
  // that they type (a number, or nothing: the game works out what group it is), and the kind of
  // account. With a kept guest, the form leads with going on with it, and a new guest is made only
  // once the player confirms that the character of the kept one is lost for good.
  askLogin(options: LoginOptions): Promise<LoginChoice> {
    return new Promise((resolve) => {
      const form = element('form', 'login');
      const title = element('h1', '');
      const goOn = element('button', '');
      goOn.type = 'button';
      const note = element('p', 'login-note');
      const input = element('input', '');
      input.maxLength = 24;
      input.required = true;
      const group = element('input', '');
      group.maxLength = 20;
      group.inputMode = 'numeric';
      const button = element('button', options.keptGuest ? 'secondary' : '');
      const temporary = element('button', 'secondary');
      temporary.type = 'button';
      this.words.bind(() => {
        title.textContent = this.words.t('ui.login.title');
        goOn.textContent = this.words.t('ui.login.continue');
        note.textContent = this.words.t('ui.login.new_guest_note');
        input.placeholder = this.words.t('ui.login.name');
        group.placeholder = this.words.t('ui.login.group');
        button.textContent = this.words.t(options.keptGuest ? 'ui.login.new_guest' : 'ui.login.enter');
        temporary.textContent = this.words.t('ui.login.temporary');
      });
      form.append(title);
      if (options.keptGuest) form.append(goOn, note);
      const looks = this.lookPicker(options.looks);
      const starts = this.startPicker(options.starts);
      form.append(input, group, looks.root, starts.root, button);
      if (options.withTemporary) form.append(temporary);
      let asking = false;
      const choose = async (kind: 'guest' | 'temporary') => {
        const name = input.value.trim();
        if (name === '') {
          input.reportValidity();
          return;
        }
        if (kind === 'guest' && options.keptGuest) {
          if (asking) return;
          asking = true;
          const confirmed = await askToConfirm(form, this.words, 'ui.login.new_guest_question', 'secondary');
          asking = false;
          if (!confirmed) return;
        }
        form.remove();
        resolve({ kind, name, group: group.value, lookId: looks.chosen(), startZone: starts.chosen() });
      };
      form.addEventListener('submit', (event) => {
        event.preventDefault();
        void choose('guest');
      });
      temporary.addEventListener('click', () => void choose('temporary'));
      goOn.addEventListener('click', () => {
        form.remove();
        resolve({ kind: 'continue' });
      });
      this.root.append(form);
      (options.keptGuest ? goOn : input).focus();
    });
  }

  // lookPicker is the part of the login that shows the looks, each as its portrait, and the one that
  // is chosen large, with its standing body; chosen is its number.
  private lookPicker(looks: readonly LookChoice[]): { root: HTMLElement; chosen: () => number } {
    const root = element('div', 'login-looks');
    const preview = element('div', 'login-look-preview');
    const portrait = document.createElement('img');
    portrait.alt = '';
    portrait.className = 'login-look-portrait';
    const bodies = element('div', 'login-look-bodies');
    const name = element('div', 'login-look-name');
    const grid = element('div', 'login-look-grid');
    preview.append(portrait, bodies);
    root.append(preview, name, grid);
    let chosen = looks[0];
    const show = () => {
      if (chosen === undefined) return;
      portrait.src = chosen.portraitUrl;
      bodies.replaceChildren(bodyElement(chosen.body));
      name.textContent = this.words.thingName('look', chosen.name);
      for (const button of grid.children) {
        button.setAttribute('aria-pressed', String(button.getAttribute('data-look') === String(chosen.lookId)));
      }
    };
    grid.append(...looks.map((look) => {
      const button = element('button', 'login-look');
      button.type = 'button';
      button.setAttribute('data-look', String(look.lookId));
      const icon = document.createElement('img');
      icon.alt = '';
      icon.src = look.portraitUrl;
      button.append(icon);
      button.addEventListener('click', () => {
        chosen = look;
        show();
      });
      return button;
    }));
    this.words.bind(show);
    root.hidden = looks.length === 0;
    return { root, chosen: () => chosen?.lookId ?? 0 };
  }

  // startPicker is the part of the login that shows the zones to start in, each as a button with its
  // name, the chosen one pressed; chosen is its number.
  private startPicker(starts: readonly StartChoice[]): { root: HTMLElement; chosen: () => number } {
    const root = element('fieldset', 'login-starts');
    const legend = element('legend', '');
    const grid = element('div', 'login-start-grid');
    root.append(legend, grid);
    let chosen = starts[0];
    const buttons = starts.map((start) => {
      const button = element('button', 'login-start');
      button.type = 'button';
      button.addEventListener('click', () => {
        chosen = start;
        show();
      });
      return { start, button };
    });
    const show = () => {
      legend.textContent = this.words.t('ui.login.start');
      for (const { start, button } of buttons) {
        button.textContent = start.nameKey === undefined
          ? this.words.t('ui.login.zone', { number: start.zone })
          : this.words.message(start.nameKey);
        button.setAttribute('aria-pressed', String(start === chosen));
      }
    };
    grid.append(...buttons.map(({ button }) => button));
    this.words.bind(show);
    root.hidden = starts.length === 0;
    return { root, chosen: () => chosen?.zone ?? 0 };
  }

  onChat(listener: (text: string) => void): void {
    this.chatListener = listener;
  }

  onZoom(listener: (factor: number) => void): void {
    this.zoomListener = listener;
  }

  // limitChat keeps a line of chat to the length that the server tells, as a hint: the server
  // refuses a longer one, and a server that tells none leaves the line as long as it is typed.
  limitChat(maxLength: number | undefined): void {
    if (maxLength === undefined) this.chatInput.removeAttribute('maxlength');
    else this.chatInput.maxLength = maxLength;
  }

  // setStatus shows the words that text writes, in the language of the moment, or none.
  setStatus(text?: () => string): void {
    this.statusText = text;
    this.status.textContent = text?.() ?? '';
  }

  // showRespawn says how long the character that died waits to come back, as the text of the seconds,
  // or hides the notice with none.
  showRespawn(secondsLeft: string | undefined): void {
    this.respawnNotice.hidden = secondsLeft === undefined;
    if (secondsLeft !== undefined) this.respawnNotice.textContent = this.words.t('ui.respawn.in', { seconds: secondsLeft });
  }

  // showChat shows the last lines of the chat, and does it again only when there is a new one.
  showChat(lines: readonly ChatLine[]): void {
    this.lines = lines;
    if (lines.length === this.shown) return;
    this.shown = lines.length;
    this.chatLog.replaceChildren(
      ...lines.slice(-CHAT_LINES).map((line) => {
        const row = element('div', line.scope === 'zone' ? 'zone' : '');
        row.textContent = this.words.t(line.scope === 'zone' ? 'ui.chat.zone_line' : 'ui.chat.line',
          { name: line.fromName, text: line.text });
        return row;
      }),
    );
  }
}

// bodyElement is the body of the login: its frame of the atlas.
function bodyElement(body: ShownBody): HTMLElement {
  const shown = element('div', 'login-look-body');
  const frame = element('div', 'login-look-frame');
  frame.style.width = `${body.cellPixels}px`;
  frame.style.height = `${body.cellPixels}px`;
  frame.style.backgroundImage = `url(${body.pictureUrl})`;
  frame.style.backgroundPosition = `-${body.column * body.cellPixels}px -${body.row * body.cellPixels}px`;
  shown.append(frame);
  return shown;
}
