import type { Catalog } from '../render/catalog.js';

// AutoButton is the square button at the middle of the right edge that turns the auto mode on and
// off, with the picture of each state. It writes nothing but the picture.
export class AutoButton {
  private readonly picture = document.createElement('img');
  private clicked: (() => void) | undefined;

  constructor(private readonly root: HTMLElement, private readonly catalog: Catalog) {
    root.classList.add('auto-button');
    this.picture.alt = '';
    this.picture.draggable = false;
    root.setAttribute('role', 'button');
    root.setAttribute('aria-label', 'Auto');
    root.append(this.picture);
    root.addEventListener('click', () => this.clicked?.());
    this.show(false);
  }

  onClick(listener: () => void): void {
    this.clicked = listener;
  }

  // show puts the picture of the mode, on or off.
  show(on: boolean): void {
    this.picture.src = this.catalog.url(on ? 'ui/auto/on' : 'ui/auto/off');
    this.root.setAttribute('aria-pressed', String(on));
  }
}
