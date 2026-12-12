import type { Words } from '../i18n/words.js';
import { element } from './element.js';
import './talkPanel.css';

// TalkPanel is what a townsfolk says to the player who talks to it: a box low in the middle of the
// screen with the name of its role and its words, which the button of goodbye closes, and the
// player's character walking away from it (TalkPanel.keepOpen). The words are those of its role in
// the text of the world (`townsfolk.<name>.talk`): nothing of a talk goes to the server.
export class TalkPanel {
  readonly root = element('section', 'talk-panel');
  private readonly name = element('h2', 'talk-name');
  private readonly words = element('p', 'talk-words');
  private readonly goodbye = element('button', 'talk-goodbye');
  // townsfolkId is the body of the townsfolk that the panel is open for, and role the word of its
  // role, so the words follow a change of the language
  private townsfolkId: bigint | undefined;
  private role = '';

  constructor(private readonly language: Words) {
    this.root.hidden = true;
    this.root.setAttribute('role', 'dialog');
    this.goodbye.type = 'button';
    this.goodbye.addEventListener('click', () => this.close());
    this.root.append(this.name, this.words, this.goodbye);
    language.bind(() => this.write());
  }

  // isOpen says whether the panel is shown.
  get isOpen(): boolean {
    return !this.root.hidden;
  }

  // talkTo opens the panel with the words of the townsfolk with the body and the role.
  talkTo(townsfolkId: bigint, role: string): void {
    this.townsfolkId = townsfolkId;
    this.role = role;
    this.write();
    this.root.hidden = false;
  }

  // open shows the panel again with the words that it had; Overlays opens it only through talkTo.
  open(): void {
    if (this.townsfolkId !== undefined) this.root.hidden = false;
  }

  close(): void {
    this.root.hidden = true;
    this.townsfolkId = undefined;
  }

  // keepOpen closes the panel when the townsfolk that it is open for is not one that the player
  // stands near any more: gone, or farther than the distance from the player's character.
  keepOpen(near: (townsfolkId: bigint) => boolean): void {
    if (this.townsfolkId !== undefined && this.isOpen && !near(this.townsfolkId)) this.close();
  }

  private write(): void {
    this.goodbye.textContent = this.language.t('ui.talk.goodbye');
    if (this.role === '') return;
    this.name.textContent = this.language.thingName('townsfolk', this.role);
    this.words.textContent = this.language.message(`townsfolk.${this.role}.talk`);
  }
}
