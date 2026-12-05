import type { Words } from '../i18n/words.js';
import { describe, type Subject } from './describe.js';
import { element } from './element.js';
import './tooltip.css';

// OFFSET is how far from the pointer the tooltip stands, in pixels.
const OFFSET = 16;

// Tooltip is the one tooltip of the game, in the style of the HUD, in place of every title of the
// browser: it shows at once what the pointer rests on, described in the language of the moment,
// and follows the pointer, kept inside the window.
export class Tooltip {
  private readonly root = element('div', 'tooltip');
  private shown: (() => Subject | undefined) | undefined;
  private at = { x: 0, y: 0 };

  constructor(private readonly words: Words, parent: HTMLElement = document.body) {
    this.root.hidden = true;
    this.root.setAttribute('role', 'tooltip');
    parent.append(this.root);
    // a change of language while it shows writes it again
    words.bind(() => {
      if (this.shown !== undefined) this.draw();
    });
  }

  // attach shows what subject gives while the pointer rests on the element; nothing for undefined.
  attach(target: HTMLElement, subject: () => Subject | undefined): void {
    target.addEventListener('pointerenter', (event) => this.show(subject, event.clientX, event.clientY));
    target.addEventListener('pointermove', (event) => this.move(event.clientX, event.clientY));
    target.addEventListener('pointerleave', () => this.hide());
    target.addEventListener('pointerdown', () => this.hide());
  }

  // show shows the subject at the point of the window, or hides the tooltip for none.
  show(subject: () => Subject | undefined, x: number, y: number): void {
    this.shown = subject;
    this.at = { x, y };
    this.draw();
  }

  // move takes the tooltip with the pointer.
  move(x: number, y: number): void {
    this.at = { x, y };
    if (!this.root.hidden) this.place();
  }

  // hide hides the tooltip.
  hide(): void {
    this.shown = undefined;
    this.root.hidden = true;
  }

  private draw(): void {
    const subject = this.shown?.();
    if (subject === undefined) {
      this.root.hidden = true;
      return;
    }
    const description = describe(this.words, subject);
    const title = element('strong', 'tooltip-title');
    title.textContent = description.title;
    const parts: HTMLElement[] = [title];
    if (description.description !== undefined) {
      const text = element('p', 'tooltip-description');
      text.textContent = description.description;
      parts.push(text);
    }
    if (description.lines.length > 0) {
      const lines = element('ul', 'tooltip-lines');
      for (const line of description.lines) {
        const item = document.createElement('li');
        item.textContent = line;
        lines.append(item);
      }
      parts.push(lines);
    }
    this.root.replaceChildren(...parts);
    this.root.hidden = false;
    this.place();
  }

  private place(): void {
    const { width, height } = this.root.getBoundingClientRect();
    const x = this.at.x + OFFSET + width > window.innerWidth ? this.at.x - OFFSET - width : this.at.x + OFFSET;
    const y = this.at.y + OFFSET + height > window.innerHeight ? this.at.y - OFFSET - height : this.at.y + OFFSET;
    this.root.style.left = `${Math.max(0, x)}px`;
    this.root.style.top = `${Math.max(0, y)}px`;
  }
}
