import { ColorMatrixFilter, Container, Graphics, Matrix, Sprite } from 'pixi.js';
import type { Appearance, Gear } from './appearance.js';
import { BODY_CELL, bodyRegion } from './bodyLayout.js';
import type { Facing, View } from './directions.js';
import { outlineFilter } from './outline.js';
import { WALK_DEPTH, type Pose } from './pose.js';
import type { WorldArt } from './worldArt.js';

// A character is drawn from layers of the art (the rig): a body of the nine views, and the cape, the
// hat and the weapon that it wears from the sheet of gear, put together by a pose. All of it is in the pixels of the cell of the art (96 by 96), with
// the feet at the point FEET, and drawn at SCALE: a cell is a tile (64 units) wide.

export const SCALE = 64 / BODY_CELL;
const FEET = { x: 48, y: 82 };
const BODY_SIZE = 76;
const REALM_GROWTH = 4;
// LEGS_TOP is the knee: the legs are cut from here, and a foot that is put by itself is slanted from it
const LEGS_TOP = 69;
// ANKLE is how far below the knee the foot is, which a slant is taken by
const ANKLE = 16;
const LEGS_HEIGHT = BODY_CELL - LEGS_TOP;
const TORSO_HEIGHT = 75;
const HALF = BODY_CELL / 2;
const RING = { width: 31, grow: 2, height: 8 };

// GRIPS is where the hand is in each view, in the cell.
const GRIPS: Record<View, readonly [number, number]> = {
  east: [61, 54], ese: [62, 54], southeast: [64, 54], sse: [65, 57], south: [33, 58],
  north: [65, 55], nne: [65, 54], northeast: [63, 53], ene: [62, 53],
};

// BODY_PREFIX is where the atlas of the bodies of each view is in the catalog: a row for each style
// and a column for each base. GEAR is the atlas of the gear, whose cells the catalog tells for each
// kind of item that is drawn.
const BODY_PREFIX = 'character/human/body/';
const GEAR = 'character/human/gear';

// gearOf is the picture of the piece of gear with the index.
function gearOf(art: WorldArt, index: number) {
  const { columns } = art.atlas(GEAR);
  return art.cell(GEAR, Math.floor(index / columns), index % columns);
}

const tints = new Map<string, ColorMatrixFilter>();

// tintOf is the filter that turns a body to the hue of its school and makes it richer with its
// realm; one filter for each tint is shared.
function tintOf(hue: number, realm: number): ColorMatrixFilter | undefined {
  if (hue === 0 && realm === 0) return undefined;
  const key = `${hue}/${realm}`;
  let filter = tints.get(key);
  if (filter === undefined) {
    filter = new ColorMatrixFilter();
    if (hue !== 0) filter.hue(hue, true);
    if (realm !== 0) filter.saturate(realm * 0.17 * 1.5, true);
    tints.set(key, filter);
  }
  return filter;
}

export class CharacterRig {
  // root has its origin at the feet
  readonly root = new Container();
  private readonly outer = new Container();
  private readonly lean = new Container();
  private readonly content = new Container();
  private readonly body = new Container();
  private readonly capeBehind = new Sprite();
  private readonly capeFront = new Sprite();
  private readonly legLeft = new Sprite();
  private readonly legRight = new Sprite();
  private readonly torso = new Sprite();
  private readonly hat = new Sprite();
  private readonly grip = new Container();
  private readonly weapon = new Sprite();
  private readonly size: number;
  private view: View | undefined;
  private highlighted = false;
  private legLeftAt = { x: 0, y: LEGS_TOP };
  private legRightAt = { x: HALF, y: LEGS_TOP };
  private gear: Gear = { weapon: -1, hat: -1, cape: -1 };

  constructor(private readonly art: WorldArt, private readonly look: Appearance) {
    this.size = BODY_SIZE + look.realm * REALM_GROWTH;
    this.outer.scale.set(SCALE);
    this.root.addChild(this.outer);
    if (look.realm > 0) this.outer.addChild(this.ring());
    this.outer.addChild(this.lean);
    this.lean.addChild(this.content);
    const filter = tintOf(look.hue, look.realm);
    if (filter !== undefined) this.body.filters = [filter];
    this.body.addChild(this.legLeft, this.legRight, this.torso);
    this.content.addChild(this.capeBehind, this.body, this.capeFront, this.hat, this.grip);
    this.grip.addChild(this.weapon);
    this.wear(this.gear);
  }

  // wear draws the character wearing the gear, and nothing where the gear has none.
  wear(gear: Gear): void {
    this.gear = gear;
    this.capeBehind.visible = false;
    this.capeFront.visible = false;
    this.hat.visible = gear.hat >= 0;
    this.grip.visible = gear.weapon >= 0;
    if (gear.cape >= 0) {
      this.capeBehind.texture = gearOf(this.art, gear.cape);
      this.capeFront.texture = gearOf(this.art, gear.cape);
    }
    if (gear.hat >= 0) {
      this.hat.texture = gearOf(this.art, gear.hat);
      this.hat.position.set(32, -19 + (2 - this.look.realm) * 2);
      this.hat.width = 34;
      this.hat.height = 34;
    }
    if (gear.weapon >= 0) {
      this.weapon.texture = gearOf(this.art, gear.weapon);
      this.weapon.position.set(-9, -43);
      this.weapon.width = 42;
      this.weapon.height = 50;
    }
  }

  // setHighlighted puts an outline round the character, or takes it off.
  setHighlighted(on: boolean): void {
    if (on === this.highlighted) return;
    this.highlighted = on;
    this.root.filters = on ? [outlineFilter()] : [];
  }

  // show puts the character in the facing and the pose.
  show(facing: Facing, pose: Pose): void {
    const vertical = Math.abs(facing.y) === 1;
    const rear = facing.y < 0;
    if (this.view !== facing.view) {
      this.view = facing.view;
      this.setBody(facing.view);
    }
    this.outer.scale.x = facing.mirror ? -SCALE : SCALE;
    this.lean.rotation = vertical ? pose.lean * 0.45 : pose.lean;
    this.lean.scale.set(
      1 + Math.abs(pose.lean) * 0.07,
      1 - (vertical ? pose.lean * facing.y * 0.25 : Math.abs(pose.lean) * 0.08),
    );
    this.content.position.set(-FEET.x, -FEET.y + pose.lift);
    if (pose.feet === undefined) {
      const dx = vertical ? 0 : pose.sweep * 0.56;
      const dy = vertical ? pose.sweep * 0.55 : pose.sweep * 0.29;
      this.putLeg(this.legLeft, this.legLeftAt, dx, dy);
      this.putLeg(this.legRight, this.legRightAt, -dx, -dy);
    } else {
      const [left, right] = pose.feet;
      for (const [leg, at, foot] of [[this.legLeft, this.legLeftAt, left], [this.legRight, this.legRightAt, right]] as const) {
        const [stride, clearance] = foot ?? [0, 0];
        this.slantLeg(leg, at, stride * Math.abs(facing.x), stride * facing.y * WALK_DEPTH - clearance);
      }
    }
    if (this.gear.cape >= 0) {
      this.capeBehind.visible = !rear;
      this.capeFront.visible = rear;
      this.capeBehind.position.set(13 - pose.sweep / 2, 19);
      this.capeBehind.width = 69;
      this.capeBehind.height = 69;
      this.capeFront.position.set(20 - pose.sweep / 3, 21);
      this.capeFront.width = 58;
      this.capeFront.height = 59;
    }
    if (this.gear.weapon >= 0) {
      const south = facing.view === 'south';
      this.grip.position.set(...GRIPS[facing.view]);
      this.grip.rotation = pose.swing * (south ? -1 : 1);
      this.grip.scale.x = south ? -1 : 1;
    }
  }

  // putLeg puts a leg at its place moved by (dx, dy), as it was cut.
  private putLeg(leg: Sprite, at: { x: number; y: number }, dx: number, dy: number): void {
    this.slantLeg(leg, at, 0, 0, dx, dy);
  }

  // slantLeg puts a leg at its place, with the foot (dx, dy) away from where it stands: the leg is
  // slanted from the knee, so the foot goes where it should and the knee stays; (moveX, moveY) moves the
  // whole leg.
  private slantLeg(leg: Sprite, at: { x: number; y: number }, dx: number, dy: number, moveX = 0, moveY = 0): void {
    const grain = this.size / BODY_CELL;
    leg.setFromMatrix(
      new Matrix(grain, 0, (grain * dx) / ANKLE, grain * (1 + dy / ANKLE), at.x + moveX, at.y + moveY),
    );
  }

  private setBody(view: View): void {
    const place = (sprite: Sprite, x: number, y: number, width: number, height: number) => {
      const region = bodyRegion(this.size, x, y, width, height);
      sprite.texture = this.art.cell(BODY_PREFIX + view, this.look.style, this.look.base, region);
      sprite.width = (region.width * this.size) / BODY_CELL;
      sprite.height = (region.height * this.size) / BODY_CELL;
      return region;
    };
    const left = place(this.legLeft, 0, LEGS_TOP, HALF, LEGS_HEIGHT);
    this.legLeftAt = { x: left.left, y: left.top };
    const right = place(this.legRight, HALF, LEGS_TOP, HALF, LEGS_HEIGHT);
    this.legRightAt = { x: right.left, y: right.top };
    const torso = place(this.torso, 0, 0, BODY_CELL, TORSO_HEIGHT);
    this.torso.position.set(torso.left, torso.top);
  }

  private ring(): Graphics {
    const ring = new Graphics();
    const width = this.look.realm === 1 ? 1 : 2;
    ring
      .ellipse(0, 0, RING.width + this.look.realm * RING.grow, RING.height)
      .stroke({ color: this.look.realm === 1 ? this.look.color : 0xffd887, alpha: 0.7, width });
    return ring;
  }
}
