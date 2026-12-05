import type { Catalog } from '../render/catalog.js';

// MenuButton is a button of the menu: the ID of its picture in the catalog, the name that a screen
// reader says, and what a click does.
export interface MenuButton {
  picture: string;
  name: string;
  press: () => void;
}

// MenuButtons is the row of square buttons at the bottom right corner, side by side, each shown by
// its picture alone, with no text.
export class MenuButtons {
  constructor(root: HTMLElement, catalog: Catalog, buttons: readonly MenuButton[]) {
    root.classList.add('menu-buttons');
    for (const button of buttons) {
      const element = document.createElement('button');
      element.type = 'button';
      element.setAttribute('aria-label', button.name);
      const picture = document.createElement('img');
      picture.alt = '';
      picture.draggable = false;
      picture.src = catalog.url(button.picture);
      element.append(picture);
      element.addEventListener('click', button.press);
      root.append(element);
    }
  }
}
