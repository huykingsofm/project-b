import { KEY_FACTOR } from '../render/zoom.js';
import { element } from './element.js';
import type { Words } from '../i18n/words.js';
import type { ChatLine } from '../world/model.js';

// The DOM around the canvas: the login, the line of status and the chat. It changes
// what it shows and tells whoever listens what the player typed; it holds no state of the game.
// Every word is drawn again when the language changes.

const CHAT_LINES = 8;

// LoginChoice is what a player gives at the login: a name, the group that they type, and whether
// they chose a temporary account.
export interface LoginChoice {
  name: string;
  group: string;
  temporary: boolean;
}

export class Ui {
  private readonly status = element('div', 'status');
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
    root.append(this.status, this.chat);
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

  // askLogin shows the login and returns the name that the player gives, the group that they type
  // (a number, or nothing: the game works out what group it is), and whether they chose a
  // temporary account, which a button offers when withTemporary is true.
  askLogin(withTemporary: boolean): Promise<LoginChoice> {
    return new Promise((resolve) => {
      const form = element('form', 'login');
      const title = element('h1', '');
      const input = element('input', '');
      input.maxLength = 24;
      input.required = true;
      const group = element('input', '');
      group.maxLength = 20;
      group.inputMode = 'numeric';
      const button = element('button', '');
      const temporary = element('button', 'secondary');
      temporary.type = 'button';
      this.words.bind(() => {
        title.textContent = this.words.t('ui.login.title');
        input.placeholder = this.words.t('ui.login.name');
        group.placeholder = this.words.t('ui.login.group');
        button.textContent = this.words.t('ui.login.enter');
        temporary.textContent = this.words.t('ui.login.temporary');
      });
      form.append(title, input, group, button);
      if (withTemporary) form.append(temporary);
      const choose = (isTemporary: boolean) => {
        const name = input.value.trim();
        if (name === '') {
          input.reportValidity();
          return;
        }
        form.remove();
        resolve({ name, group: group.value, temporary: isTemporary });
      };
      form.addEventListener('submit', (event) => {
        event.preventDefault();
        choose(false);
      });
      temporary.addEventListener('click', () => choose(true));
      this.root.append(form);
      input.focus();
    });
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
