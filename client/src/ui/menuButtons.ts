import type { ClientKey } from '../i18n/clientWords.js';
import type { Words } from '../i18n/words.js';
import type { Catalog } from '../render/catalog.js';
import type { Tooltip } from './tooltip.js';

// MenuButton is a button of the menu: the ID of its picture in the catalog, the key of the name
// that a screen reader says, the key that does the same, as it is written under the picture, and
// what a click does.
export interface MenuButton {
  picture: string;
  name: ClientKey;
  key: string;
  press: () => void;
}

// MenuButtons is the row of square buttons at the bottom right corner, side by side, each shown by
// its picture with its key under it.
export class MenuButtons {
  private readonly elements = new Map<ClientKey, HTMLButtonElement>();

  constructor(
    root: HTMLElement, catalog: Catalog, words: Words, tooltip: Tooltip, buttons: readonly MenuButton[],
  ) {
    root.classList.add('menu-buttons');
    for (const button of buttons) {
      const element = document.createElement('button');
      element.type = 'button';
      words.bind(() => {
        element.setAttribute('aria-label', words.t(button.name));
      });
      tooltip.attach(element, () => ({ of: 'word', title: button.name, key: button.key }));
      const picture = document.createElement('img');
      picture.alt = '';
      picture.draggable = false;
      picture.src = catalog.url(button.picture);
      const key = document.createElement('kbd');
      key.textContent = button.key;
      element.append(picture, key);
      element.addEventListener('click', button.press);
      element.addEventListener('animationend', () => element.classList.remove('warn'));
      root.append(element);
      this.elements.set(button.name, element);
    }
  }

  // warn makes the button of the name turn red and shake for a moment, again if it already does.
  warn(name: ClientKey): void {
    const element = this.elements.get(name);
    if (element === undefined) return;
    element.classList.remove('warn');
    void element.offsetWidth;
    element.classList.add('warn');
  }
}
