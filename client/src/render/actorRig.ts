import { Container, Sprite } from 'pixi.js';
import { playOf, type ActorState } from './actorClip.js';
import type { LookArt } from './catalog.js';
import { Flash } from './flash.js';
import { outlineFilter } from './outline.js';
import { ringOf } from './realmRing.js';
import type { WorldArt } from './worldArt.js';

// ActorRig is a person drawn from the atlas of an action of its look: the cell of the heading and
// the frame that its state plays, from the atlas of the body holding the sword when it wears the
// sword, and from the atlas of the body alone when it does not. The foot stays where it is when the
// heading or the action changes.
export class ActorRig {
  // root has its origin at the feet
  readonly root = new Container();
  // content is in the pixels of a cell of the atlas, with its origin at the foot
  private readonly content = new Container();
  private readonly body = new Sprite();
  private readonly flash = new Flash(this.body);
  private highlighted = false;
  private realm = -1;
  private ring: Container | undefined;
  private armed = false;

  constructor(private readonly art: WorldArt, readonly look: LookArt, realm: number) {
    this.body.anchor.set(look.anchor[0] / look.cell, look.anchor[1] / look.cell);
    this.content.addChild(this.body);
    this.content.scale.set(look.scale);
    this.body.visible = false;
    this.root.addChild(this.content);
    this.setRealm(realm);
  }

  // setRealm draws the person with the ring of the realm.
  setRealm(realm: number): void {
    if (realm === this.realm) return;
    this.realm = realm;
    this.ring?.destroy();
    this.ring = ringOf(realm);
    if (this.ring !== undefined) this.root.addChildAt(this.ring, 0);
  }

  // wear draws the person holding the sword, or without it.
  wear(armed: boolean): void {
    this.armed = armed;
  }

  // setHighlighted puts an outline round the person, or takes it off.
  setHighlighted(on: boolean): void {
    if (on === this.highlighted) return;
    this.highlighted = on;
    this.root.filters = on ? [outlineFilter()] : [];
  }

  // setStruck whitens the person by an amount, from 0 to 1, and moves it by a few pixels from where it stands.
  setStruck(flash: number, dx: number, dy: number): void {
    this.flash.set(flash);
    this.root.position.set(dx, dy);
  }

  // show puts the person in the heading, 0 to 15, in the action and the frame that its state plays.
  show(heading: number, state: ActorState): void {
    const play = playOf(this.look.actions, state);
    const { cell } = this.look;
    const picture = this.armed ? play.action.equippedPicture : play.action.picture;
    this.body.texture = this.art.frame(picture, play.frame * cell, heading * cell, cell, cell);
    this.body.visible = true;
  }
}
