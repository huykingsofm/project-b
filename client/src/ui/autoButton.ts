import type { Words } from '../i18n/words.js';
import type { Catalog } from '../render/catalog.js';
import type { Tooltip } from './tooltip.js';
import { element } from './element.js';

// The pictures of the button: `ui/auto/peaceful` when the auto is on and `ui/auto/peaceful-off`
// when it is off.
const PICTURE = 'ui/auto/peaceful';

// AutoButton is the square button at the middle of the right edge: its face shows the picture of
// the auto, on or off, and turns the auto on and off. What the auto does is chosen in the tab of
// the settings. It writes nothing but the picture.
export class AutoButton {
  private readonly face = document.createElement('img');
  private clicked: (() => void) | undefined;

  constructor(
    root: HTMLElement,
    private readonly catalog: Catalog,
    words: Words,
    tooltip: Tooltip,
  ) {
    root.classList.add('auto-button');
    this.face.alt = '';
    this.face.draggable = false;
    const faceButton = element('button', 'auto-face');
    faceButton.append(this.face);
    faceButton.addEventListener('click', () => this.clicked?.());
    tooltip.attach(faceButton, () => ({ of: 'word', title: 'ui.auto' }));
    words.bind(() => {
      faceButton.setAttribute('aria-label', words.t('ui.auto'));
    });
    root.append(faceButton);
    this.show(false);
  }

  // onClick is told when the face is pressed.
  onClick(listener: () => void): void {
    this.clicked = listener;
  }

  // show puts the picture, on or off.
  show(on: boolean): void {
    this.face.src = this.catalog.url(on ? PICTURE : `${PICTURE}-off`);
    this.face.parentElement?.setAttribute('aria-pressed', String(on));
  }
}
