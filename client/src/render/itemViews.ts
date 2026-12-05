import { Container, Sprite, Text } from 'pixi.js';
import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import { outlineFilter } from './outline.js';
import type { Placer } from './placer.js';
import type { WorldArt } from './worldArt.js';

// ITEM_SIZE is how wide and high an item on the ground is drawn, in pixels of the ground.
const ITEM_SIZE = 28;
// PICK_REACH is how far from the middle of an item, in pixels of the ground, a point still picks it.
const PICK_REACH = 24;

interface ItemView {
  root: Container;
  count: Text;
}

// ItemViews are the items that lie on the ground: the picture of the kind on the ground from the
// catalog, with how many there are when there is more than one.
export class ItemViews {
  private readonly views = new Map<bigint, ItemView>();
  // highlighted is the item whose outline is on, if any
  private highlighted: bigint | undefined;

  constructor(
    // things is where the views are put, sorted with the characters by how far down the screen they are
    private readonly things: Container,
    private readonly art: WorldArt,
    private readonly placer: Placer,
  ) {}

  // show draws an item at the time, and makes its view when it has none.
  show(entity: Entity, now: number): void {
    const detail = entity.item;
    if (detail === undefined) return;
    const view = this.views.get(entity.id) ?? this.make(entity.id, detail.itemId);
    const at = this.placer.screenOf(entity, false, now);
    view.root.position.set(at.x, at.y);
    // under whoever stands on the same line
    view.root.zIndex = at.y - ITEM_SIZE;
    view.count.text = detail.count > 1 ? String(detail.count) : '';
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

  // idAt is the entity of the item that is drawn nearest to a point of the ground, in its pixels,
  // within PICK_REACH, or nothing.
  idAt(at: Point): bigint | undefined {
    let nearest: bigint | undefined;
    let best = PICK_REACH;
    for (const [id, view] of this.views) {
      const distance = Math.hypot(view.root.x - at.x, view.root.y - at.y);
      if (distance <= best) {
        best = distance;
        nearest = id;
      }
    }
    return nearest;
  }

  private make(id: bigint, itemId: number): ItemView {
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
    root.addChild(sprite, count);
    this.things.addChild(root);
    const view = { root, count };
    this.views.set(id, view);
    return view;
  }
}
