import { element } from './element.js';
import type { ClientKey } from '../i18n/clientWords.js';
import type { Words } from '../i18n/words.js';

// askToConfirm shows the question at the end of the parent, with a button to confirm and one to
// cancel, each of the class; it resolves true when the player confirms, and is gone once answered.
export function askToConfirm(
  parent: HTMLElement, words: Words, question: ClientKey, buttonClass: string,
): Promise<boolean> {
  return new Promise((resolve) => {
    const box = element('div', 'confirm-question');
    const text = element('p', '');
    const yes = element('button', buttonClass);
    yes.type = 'button';
    const no = element('button', buttonClass);
    no.type = 'button';
    words.bind(() => {
      text.textContent = words.t(question);
      yes.textContent = words.t('ui.confirm');
      no.textContent = words.t('ui.cancel');
    });
    const answer = (confirmed: boolean) => {
      box.remove();
      resolve(confirmed);
    };
    yes.addEventListener('click', () => answer(true));
    no.addEventListener('click', () => answer(false));
    const buttons = element('div', 'confirm-buttons');
    buttons.append(yes, no);
    box.append(text, buttons);
    parent.append(box);
    no.focus();
  });
}
