import type { ClientKey } from '../i18n/clientWords.js';
import type { Words } from '../i18n/words.js';
import type { Catalog } from '../render/catalog.js';
import type { Tooltip } from './tooltip.js';
import { element } from './element.js';

// A mode as the button shows it: the name that names its pictures, `ui/auto/<name>` when the auto
// is on and `ui/auto/<name>-off` when it is off, and the key of its label.
export interface ShownAutoMode {
  readonly name: string;
  readonly label: ClientKey;
}

// AutoButton is the square button at the middle of the right edge: its face shows the picture of
// the mode, on or off, and turns the auto on and off; the ▾ in its corner opens a menu down the
// button with the picture of each mode, in order, and a pick closes it. It writes nothing but the
// pictures and the ▾.
export class AutoButton {
  private readonly face = document.createElement('img');
  private readonly menu = element('div', 'auto-menu');
  private clicked: (() => void) | undefined;
  private chosen: ((index: number) => void) | undefined;
  private shown: { on: boolean; mode: ShownAutoMode } | undefined;

  constructor(
    private readonly root: HTMLElement,
    private readonly catalog: Catalog,
    words: Words,
    tooltip: Tooltip,
    modes: readonly ShownAutoMode[],
  ) {
    root.classList.add('auto-button');
    this.face.alt = '';
    this.face.draggable = false;
    const faceButton = element('button', 'auto-face');

    faceButton.append(this.face);
    faceButton.addEventListener('click', () => this.clicked?.());
    tooltip.attach(faceButton, () => (this.shown === undefined ? undefined : { of: 'word', title: this.shown.mode.label }));
    const opener = element('button', 'auto-opener');
    opener.textContent = '▾';
    words.bind(() => {
      faceButton.setAttribute('aria-label', words.t('ui.auto'));
      opener.setAttribute('aria-label', words.t('ui.auto.menu'));
    });
    opener.setAttribute('aria-haspopup', 'menu');
    opener.addEventListener('click', (event) => {
      event.stopPropagation();
      this.menu.hidden = !this.menu.hidden;
    });
    this.menu.hidden = true;
    this.menu.setAttribute('role', 'menu');
    modes.forEach((mode, index) => {
      const item = element('button', 'auto-menu-item');
      item.setAttribute('role', 'menuitem');
      words.bind(() => {
        item.setAttribute('aria-label', words.t(mode.label));
      });
      tooltip.attach(item, () => ({ of: 'word', title: mode.label }));
      const picture = document.createElement('img');
      picture.alt = '';
      picture.draggable = false;
      picture.src = catalog.url(`ui/auto/${mode.name}`);
      item.append(picture);
      item.addEventListener('click', () => {
        this.menu.hidden = true;
        this.chosen?.(index);
      });
      this.menu.append(item);
    });
    root.append(faceButton, opener, this.menu);
    document.addEventListener('click', (event) => {
      if (!root.contains(event.target as Node)) this.menu.hidden = true;
    });
  }

  // onClick is told when the face is pressed.
  onClick(listener: () => void): void {
    this.clicked = listener;
  }

  // onChoose is told the index of the mode picked in the menu.
  onChoose(listener: (index: number) => void): void {
    this.chosen = listener;
  }

  // show puts the picture of the mode, on or off.
  show(on: boolean, mode: ShownAutoMode): void {
    this.face.src = this.catalog.url(`ui/auto/${mode.name}${on ? '' : '-off'}`);
    this.face.parentElement?.setAttribute('aria-pressed', String(on));
    this.shown = { on, mode };
  }
}
