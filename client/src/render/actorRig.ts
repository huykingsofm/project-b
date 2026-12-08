import { Container, Matrix, Sprite } from 'pixi.js';
import { playOf, type ActorState } from './actorClip.js';
import { WEAPON_COLUMNS, WEAPON_UNDER_BODY, type LookArt } from './catalog.js';
import { outlineFilter } from './outline.js';
import { ringOf } from './realmRing.js';
import type { WorldArt } from './worldArt.js';

// ActorRig is a person drawn from the atlas of an action of its look: the cell of the heading and
// the frame that its state plays, and, when it holds the sword, the cell of the sword of that
// heading put by the transform of the frame, under the body or over it as the frame says. The foot
// stays where it is when the heading or the action changes.
export class ActorRig {
  // root has its origin at the feet
  readonly root = new Container();
  // content is in the pixels of a cell of the atlas, with its origin at the foot
  private readonly content = new Container();
  private readonly body = new Sprite();
  private readonly weapon = new Sprite();
  private highlighted = false;
  private realm = -1;
  private ring: Container | undefined;
  private armed = false;

  constructor(private readonly art: WorldArt, private readonly look: LookArt, realm: number) {
    this.body.anchor.set(look.anchor[0] / look.cell, look.anchor[1] / look.cell);
    this.content.addChild(this.weapon, this.body);
    this.weapon.visible = false;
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

  // show puts the person in the heading, 0 to 15, in the action and the frame that its state plays.
  show(heading: number, state: ActorState): void {
    const play = playOf(this.look.actions, state);
    const { cell, anchor } = this.look;
    this.body.texture = this.art.frame(play.action.picture, play.frame * cell, heading * cell, cell, cell);
    this.body.visible = true;
    const place = this.armed ? play.action.weapons[heading]?.[play.frame] : undefined;
    this.weapon.visible = place !== undefined;
    if (place === undefined) return;
    const [layer, a, b, c, d, tx, ty] = place;
    const [width, height] = this.look.weapon.cell;
    this.weapon.texture = this.art.frame(
      this.look.weapon.picture, (heading % WEAPON_COLUMNS) * width,
      Math.floor(heading / WEAPON_COLUMNS) * height, width, height,
    );
    // the transform is in the pixels of the cell, and the content has its origin at the foot
    this.weapon.setFromMatrix(new Matrix(a, b, c, d, tx - anchor[0], ty - anchor[1]));
    this.content.setChildIndex(this.weapon, layer === WEAPON_UNDER_BODY ? 0 : 1);
  }
}
