import { Container, Graphics, Sprite, Text } from 'pixi.js';
import { ITEM_FALL_MS, itemLanded } from '../game/items.js';
import type { Point } from '../world/geometry.js';
import type { Entity, PickedUpItem } from '../world/model.js';
import { outlineFilter } from './outline.js';
import type { Placer } from './placer.js';
import type { WorldArt } from './worldArt.js';

// ITEM_SIZE is how wide and high an item on the ground is drawn, in pixels of the ground.
const ITEM_SIZE = 28;
// PICK_REACH is how far from the middle of an item, in pixels of the ground, a point still picks it.
const PICK_REACH = 24;
// ITEM_FALL_HEIGHT is how high an item of loot flies at the top of its arc, in pixels of the ground.
const ITEM_FALL_HEIGHT = 40;

// ITEM_FLY_IN_MS is how long a picked up item flies into the character that picked it, and
// ITEM_FLY_IN_LIFT is how high above the feet of the character it ends, in pixels of the ground.
const ITEM_FLY_IN_MS = 260;
const ITEM_FLY_IN_LIFT = 28;

interface ItemView {
  root: Container;
  // body is the picture and the count, lifted off the ground while the item flies
  body: Container;
  // shadow is where on the ground a flying item is over
  shadow: Graphics;
  count: Text;
  // landed is whether the item lies on the ground: only then can it be picked
  landed: boolean;
}

// ItemViews are the items that lie on the ground: the picture of the kind on the ground from the
// catalog, with how many there are when there is more than one. An item of loot first flies in an
// arc from where its monster died, over its shadow, and is not picked until it lands.
export class ItemViews {
  private readonly views = new Map<bigint, ItemView>();
  // flying are the views of the items that were picked up, which fly into the character, by the
  // record of the model
  private readonly flying = new Map<PickedUpItem, ItemView>();
  // highlighted is the item whose outline is on, if any
  private highlighted: bigint | undefined;

  constructor(
    // layer is where the views are put, over the characters, sorted by how far down the screen they are
    private readonly layer: Container,
    private readonly art: WorldArt,
    private readonly placer: Placer,
  ) {}

  // show draws an item at the time, and makes its view when it has none.
  show(entity: Entity, now: number): void {
    const detail = entity.item;
    if (detail === undefined) return;
    const view = this.views.get(entity.id) ?? this.make(entity.id, detail.itemId);
    const at = this.placer.screenOf(entity, false, now);
    view.landed = itemLanded(entity, now);
    let lift = 0;
    if (!view.landed && entity.appeared !== undefined) {
      const from = this.placer.screenOfGround(entity.appeared.from);
      const part = Math.max(now - entity.appeared.at, 0) / ITEM_FALL_MS;
      at.x = from.x + (at.x - from.x) * part;
      at.y = from.y + (at.y - from.y) * part;
      lift = ITEM_FALL_HEIGHT * 4 * part * (1 - part);
    }
    view.root.position.set(at.x, at.y);
    view.root.zIndex = at.y;
    view.body.y = -lift;
    view.shadow.visible = !view.landed;
    view.count.text = detail.count > 1 ? String(detail.count) : '';
  }

  // flyIn draws the items that were picked up flying into the character that picked them, from where
  // they lay, smaller as they go, and takes each out of the list, and its view away, when it got
  // there or when the character is not drawn any more.
  flyIn(
    picked: PickedUpItem[], entities: ReadonlyMap<bigint, Entity>, viewerEntityId: bigint, now: number,
  ): void {
    for (let index = picked.length - 1; index >= 0; index--) {
      const item = picked[index];
      if (item === undefined) continue;
      const into = entities.get(item.intoEntityId);
      const part = (now - item.at) / ITEM_FLY_IN_MS;
      if (into === undefined || part >= 1) {
        this.flying.get(item)?.root.destroy({ children: true });
        this.flying.delete(item);
        picked.splice(index, 1);
        continue;
      }
      const view = this.flying.get(item) ?? this.makeFlying(item);
      const from = this.placer.screenOfGround(item.from);
      const to = this.placer.screenOf(into, into.id === viewerEntityId, now);
      const eased = part * part;
      const at = { x: from.x + (to.x - from.x) * eased, y: from.y + (to.y - from.y) * eased };
      view.root.position.set(at.x, at.y);
      view.root.zIndex = Math.max(from.y, to.y) + 1;
      view.body.y = -ITEM_FLY_IN_LIFT * eased;
      view.body.scale.set(1 - 0.5 * eased);
    }
  }

  // keepOnly drops the views of the items that are not among the entities any more.
  keepOnly(entities: ReadonlyMap<bigint, Entity>): void {
    for (const [id, view] of this.views) {
      if (!entities.has(id)) {
        view.root.destroy({ children: true });
        this.views.delete(id);
      }
    }
  }

  // clear forgets every view, when what they were put in is made again.
  clear(): void {
    this.views.clear();
    this.flying.clear();
    this.highlighted = undefined;
  }

  // setHighlighted outlines the item with the id, and no other.
  setHighlighted(id: bigint | undefined): void {
    if (id === this.highlighted) return;
    const was = this.highlighted === undefined ? undefined : this.views.get(this.highlighted);
    if (was !== undefined) was.root.filters = [];
    this.highlighted = id;
    const view = id === undefined ? undefined : this.views.get(id);
    if (view !== undefined) view.root.filters = [outlineFilter()];
  }

  // idAt is the entity of the item lying on the ground that is drawn nearest to a point of the
  // ground, in its pixels, within PICK_REACH, or nothing.
  idAt(at: Point): bigint | undefined {
    let nearest: bigint | undefined;
    let best = PICK_REACH;
    for (const [id, view] of this.views) {
      if (!view.landed) continue;
      const distance = Math.hypot(view.root.x - at.x, view.root.y - at.y);
      if (distance <= best) {
        best = distance;
        nearest = id;
      }
    }
    return nearest;
  }

  private make(id: bigint, itemId: number): ItemView {
    const view = this.build(itemId);
    this.views.set(id, view);
    return view;
  }

  // makeFlying makes the view of an item that was picked up.
  private makeFlying(item: PickedUpItem): ItemView {
    const view = this.build(item.itemId);
    view.landed = false;
    view.shadow.visible = false;
    view.count.text = item.count > 1 ? String(item.count) : '';
    this.flying.set(item, view);
    return view;
  }

  private build(itemId: number): ItemView {
    const root = new Container();
    const sprite = new Sprite(this.art.texture(this.art.catalog.itemArt(itemId).ground));
    sprite.anchor.set(0.5);
    sprite.width = ITEM_SIZE;
    sprite.height = ITEM_SIZE;
    const count = new Text({
      text: '',
      style: { fontSize: 11, fill: 0xffffff, stroke: { color: 0x000000, width: 3 } },
    });
    count.anchor.set(0, 0);
    count.position.set(ITEM_SIZE / 4, ITEM_SIZE / 6);
    const shadow = new Graphics();
    shadow.ellipse(0, ITEM_SIZE / 3, ITEM_SIZE / 3, ITEM_SIZE / 8).fill({ color: 0x000000, alpha: 0.28 });
    const body = new Container();
    body.addChild(sprite, count);
    root.addChild(shadow, body);
    this.layer.addChild(root);
    return { root, body, shadow, count, landed: true };
  }
}
