import { Container, Graphics, Sprite, type Texture } from 'pixi.js';
import { playOf, type ActorState } from './actorClip.js';
import type { ActorClip, LookArt } from './catalog.js';
import { outlineFilter } from './outline.js';
import { ringOf } from './realmRing.js';
import type { WorldArt } from './worldArt.js';

// ActorRig is a person drawn from the atlas of its look, tier and heading: one cell for the clip
// and the frame that its state plays, and, over it, the sword at the socket of that frame when the
// person holds it. The foot stays where it is when the heading, the tier or the clip changes.

// GEAR is the atlas of the gear, whose cell the sword is drawn from, and GEAR_CELL_PIXELS how wide
// and high a cell of it is (the picture of the sword is in the pixels of that cell).
const GEAR = 'character/human/gear';
const GEAR_CELL_PIXELS = 96;

export class ActorRig {
  // root has its origin at the feet
  readonly root = new Container();
  // content is in the pixels of a cell of the atlas, with its origin at the foot, and drawn at the
  // scale of the look
  private readonly content = new Container();
  private readonly body = new Sprite();
  private readonly weapon = new Sprite();
  private readonly hand = new Sprite();
  private readonly handMask = new Graphics();
  private highlighted = false;
  private tier = -1;
  private realm = -1;
  private ring: Container | undefined;
  // weaponCell is the cell of the gear of the sword that it holds, or -1 for none
  private weaponCell = -1;

  constructor(private readonly art: WorldArt, private readonly look: LookArt, tier: number, realm: number) {
    this.body.anchor.set(look.anchor[0] / look.cell, look.anchor[1] / look.cell);
    this.hand.anchor.copyFrom(this.body.anchor);
    this.weapon.anchor.set(
      look.weapon.sourceGrip[0] / GEAR_CELL_PIXELS, look.weapon.sourceGrip[1] / GEAR_CELL_PIXELS,
    );
    this.handMask.circle(0, 0, look.weapon.maskRadius).fill(0xffffff);
    this.hand.mask = this.handMask;
    this.content.scale.set(look.scale);
    this.content.addChild(this.body, this.weapon, this.hand, this.handMask);
    this.weapon.visible = false;
    this.hand.visible = false;
    this.body.visible = false;
    this.root.addChild(this.content);
    this.setTier(tier, realm);
  }

  // setTier draws the person at the tier, with the ring of its realm.
  setTier(tier: number, realm: number): void {
    if (tier === this.tier && realm === this.realm) return;
    this.tier = tier;
    this.realm = realm;
    this.ring?.destroy();
    this.ring = ringOf(realm);
    if (this.ring !== undefined) this.root.addChildAt(this.ring, 0);
  }

  // wear draws the person holding the sword of the cell of the gear, or none for -1.
  wear(weaponCell: number): void {
    this.weaponCell = weaponCell;
    if (weaponCell < 0) return;
    const { columns } = this.art.atlas(GEAR);
    this.weapon.texture = this.art.cell(GEAR, Math.floor(weaponCell / columns), weaponCell % columns);
  }

  // setHighlighted puts an outline round the person, or takes it off.
  setHighlighted(on: boolean): void {
    if (on === this.highlighted) return;
    this.highlighted = on;
    this.root.filters = on ? [outlineFilter()] : [];
  }

  // show puts the person in the heading, 0 to 15, in the clip and the frame that its state plays.
  // While the atlas of the heading is loading, the person stays as it was drawn.
  show(heading: number, state: ActorState): void {
    const atlas = this.look.tiers[this.tier]?.[heading];
    if (atlas === undefined) return;
    const play = playOf(atlas.clips, state);
    const { cell } = this.look;
    const texture = this.art.actorFrame(
      atlas.picture, (play.clip.column + play.frame) * cell, play.clip.row * cell, cell,
    );
    if (texture === undefined) {
      // an atlas that was let go leaves its frame destroyed: nothing is drawn until it loads again
      if (this.body.texture.destroyed) this.hideAll();
      return;
    }
    this.body.texture = texture;
    this.body.visible = true;
    this.putWeapon(play.clip, play.frame, texture);
  }

  private hideAll(): void {
    this.body.visible = false;
    this.weapon.visible = false;
    this.hand.visible = false;
  }

  // putWeapon draws the sword at the socket of the frame, with the front hand over it, or hides
  // it when the clip has no socket or the person holds no sword.
  private putWeapon(clip: ActorClip, frame: number, bodyTexture: Texture): void {
    const socket = this.weaponCell >= 0 ? clip.sockets?.[frame] : undefined;
    this.weapon.visible = socket !== undefined;
    this.hand.visible = socket !== undefined && socket[4] === 0;
    if (socket === undefined) return;
    const [gripX, gripY, degrees, flip, behind] = socket;
    const x = gripX - this.look.anchor[0];
    const y = gripY - this.look.anchor[1];
    const scale = this.look.weapon.uniformScale;
    this.content.setChildIndex(this.weapon, behind === 1 ? 0 : 1);
    this.weapon.position.set(x, y);
    this.weapon.rotation = (degrees * Math.PI) / 180;
    this.weapon.scale.set(flip === 1 ? -scale : scale, scale);
    this.hand.texture = bodyTexture;
    this.handMask.position.set(x, y);
  }
}
