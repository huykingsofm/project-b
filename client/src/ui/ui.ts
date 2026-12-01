import { BUTTON_FACTOR } from '../render/zoom.js';
import type { ChatLine } from '../world/model.js';

// The DOM around the canvas: the login, the line of status, the chat and the hint. It changes
// what it shows and tells whoever listens what the player typed; it holds no state of the game.

const CHAT_LINES = 8;

export class Ui {
  private readonly status = element('div', 'status');
  private readonly chatLog = element('div', 'chat-log');
  private readonly chatInput = element('input', 'chat-input');
  private readonly hint = element('div', 'hint');
  private chatListener: ((text: string) => void) | undefined;
  private zoomListener: ((factor: number) => void) | undefined;
  private shown = 0;

  constructor(private readonly root: HTMLElement) {
    this.chatInput.placeholder = 'Enter to chat · /z for the zone';
    this.hint.textContent = 'Right click: move, or attack a character · A, then click a character: attack · Esc: cancel · Wheel, + and -: zoom · Space twice: free camera, or back to the character · Space: centre a free camera';
    const chat = element('div', 'chat');
    chat.append(this.chatLog, this.chatInput);
    const zoom = element('div', 'zoom');
    for (const [label, factor] of [['−', 1 / BUTTON_FACTOR], ['+', BUTTON_FACTOR]] as const) {
      const button = element('button', '');
      button.textContent = label;
      button.setAttribute('aria-label', factor > 1 ? 'Zoom in' : 'Zoom out');
      button.addEventListener('click', () => this.zoomListener?.(factor));
      zoom.append(button);
    }
    root.append(this.status, chat, this.hint, zoom);
    window.addEventListener('keydown', (event) => {
      if (document.activeElement !== this.chatInput && (event.key === '+' || event.key === '=')) {
        this.zoomListener?.(BUTTON_FACTOR);
      } else if (document.activeElement !== this.chatInput && event.key === '-') {
        this.zoomListener?.(1 / BUTTON_FACTOR);
      }
      if (event.key === 'Enter' && document.activeElement !== this.chatInput) {
        this.chatInput.focus();
        event.preventDefault();
      }
    });
    this.chatInput.addEventListener('keydown', (event) => {
      if (event.key === 'Escape') this.chatInput.blur();
      if (event.key !== 'Enter') return;
      const text = this.chatInput.value.trim();
      this.chatInput.value = '';
      this.chatInput.blur();
      if (text !== '') this.chatListener?.(text);
    });
  }

  // askLogin shows the login and returns the name that the player gives, and the group that they
  // type (a number, or nothing): the game works out what group it is.
  askLogin(): Promise<{ name: string; group: string }> {
    return new Promise((resolve) => {
      const form = element('form', 'login');
      const title = element('h1', '');
      title.textContent = 'Enter the world';
      const input = element('input', '');
      input.placeholder = 'Your name';
      input.maxLength = 24;
      input.required = true;
      const group = element('input', '');
      group.placeholder = 'Group (a number, or none)';
      group.maxLength = 20;
      group.inputMode = 'numeric';
      const button = element('button', '');
      button.textContent = 'Enter';
      form.append(title, input, group, button);
      form.addEventListener('submit', (event) => {
        event.preventDefault();
        const name = input.value.trim();
        if (name === '') return;
        form.remove();
        resolve({ name, group: group.value });
      });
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

  setStatus(text: string): void {
    this.status.textContent = text;
  }

  // showChat shows the last lines of the chat, and does it again only when there is a new one.
  showChat(lines: readonly ChatLine[]): void {
    if (lines.length === this.shown) return;
    this.shown = lines.length;
    this.chatLog.replaceChildren(
      ...lines.slice(-CHAT_LINES).map((line) => {
        const row = element('div', line.scope === 'zone' ? 'zone' : '');
        row.textContent = `${line.scope === 'zone' ? '[zone] ' : ''}${line.fromName}: ${line.text}`;
        return row;
      }),
    );
  }
}

function element<K extends keyof HTMLElementTagNameMap>(tag: K, className: string): HTMLElementTagNameMap[K] {
  const made = document.createElement(tag);
  if (className !== '') made.className = className;
  return made;
}
