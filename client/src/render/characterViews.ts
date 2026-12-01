import { Container, Graphics, Text } from 'pixi.js';
import { steadyFacing } from '../game/facing.js';
import type { Point } from '../world/geometry.js';
import type { Entity } from '../world/model.js';
import { appearanceOf } from './appearance.js';
import type { Art } from './assets.js';
import { CharacterRig } from './characterRig.js';
import { facingOf } from './directions.js';
import type { Effects } from './effects.js';
import type { Placer } from './placer.js';
import { poseOf } from './pose.js';
import type { Projection } from './projection.js';

interface EntityView {
  root: Container;
  rig: CharacterRig;
  shadow: Graphics;
  name: Text;
  bar: Graphics;
  lastHit: object | undefined;
  lastStruck: number | undefined;
  // travel is how far the character has gone in all, in units, and last where it was drawn
  travel: number;
  last: Point;
  // facing is the way the player's own character looks while it walks on what the player did: the way of
  // the stretch of the walk, held by `steadyFacing`
  facing: number;
}

// CharacterViews are the drawn characters: one for each character of the zonelayer, put together from
// the layers of the art, with its name and its health, in the pose that what it does says.
export class CharacterViews {
  private readonly views = new Map<bigint, EntityView>();
  // highlighted is the character whose outline is on, if any
  private highlighted: bigint | undefined;
  // selfRunning is whether the player holds the key of the run: their own character is drawn running
  selfRunning = false;

  constructor(
    // things is where the views are put, sorted with the props by how far down the screen they are
    private readonly things: Container,
    private readonly art: Art,
    private readonly placer: Placer,
    private readonly effects: Effects,
    private readonly projection: Projection,
  ) {}

  // show draws a character at the time, and makes its view when it has none.
  show(entity: Entity, isSelf: boolean, now: number): void {
    const detail = entity.character;
    if (detail === undefined) return;
    const view = this.views.get(entity.id) ?? this.make(entity, isSelf, now);
    const at = this.placer.screenOf(entity, isSelf, now);
    view.root.position.set(at.x, at.y);
    view.root.zIndex = at.y;
    const dx = at.x - view.last.x;
    const dy = (at.y - view.last.y) / this.projection.ratio;
    if (at.moving) view.travel += Math.hypot(dx, dy);
    view.last = { x: at.x, y: at.y };
    // the server tells the facing of the player's own character a round trip late, so while it walks
    // on what the player did, it looks the way that the stretch of its walk goes, and not the way
    // each frame moved it, which is a little different each time
    const predicted = isSelf && this.placer.predicted(now);
    if (predicted && at.moving) {
      if (at.heading !== undefined) view.facing = steadyFacing(view.facing, at.heading.x, at.heading.y);
    } else {
      view.facing = entity.facing;
    }
    const facing = view.facing;
    const castAge = entity.swungAt === undefined ? undefined : now - entity.swungAt;
    const pose = poseOf({
      travel: view.travel,
      moving: at.moving,
      running: isSelf && this.selfRunning,
      castAge,
      seconds: now / 1000,
      phase: Number(detail.id % 7n) / 7,
    });
    view.rig.show(facingOf(facing), pose);
    view.rig.root.alpha = entity.dead ? 0.35 : 1;
    view.name.text = detail.name;
    view.name.alpha = entity.dead ? 0.5 : 1;
    drawBar(view.bar, detail.health, detail.maxHealth, entity.dead);
    if (entity.hit !== undefined && entity.hit !== view.lastHit) {
      view.lastHit = entity.hit;
      if (this.effects.isFresh(entity.hit.at, now)) this.effects.damage(at.x, at.y, entity.hit.change, now);
    }
    if (entity.struckAt !== undefined && entity.struckAt !== view.lastStruck) {
      view.lastStruck = entity.struckAt;
      if (this.effects.isFresh(entity.struckAt, now)) this.effects.hit(at.x, at.y, now);
    }
  }

  // keepOnly drops the views of the characters that are not among the entities any more.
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
  }

  // setHighlighted outlines the character with the id, and no other; nothing takes the outline off.
  setHighlighted(id: bigint | undefined): void {
    if (this.highlighted !== undefined && id !== this.highlighted) {
      this.views.get(this.highlighted)?.rig.setHighlighted(false);
    }
    this.highlighted = id;
    if (id !== undefined) this.views.get(id)?.rig.setHighlighted(true);
  }

  // footOf is where on the screen the view of an entity stands, or nothing when it has none.
  footOf(id: bigint): Point | undefined {
    const view = this.views.get(id);
    return view === undefined ? undefined : { x: view.root.x, y: view.root.y };
  }

  private make(entity: Entity, isSelf: boolean, now: number): EntityView {
    const root = new Container();
    const shadow = new Graphics();
    shadow.ellipse(0, 0, 18, 7).fill({ color: 0x000000, alpha: 0.28 });
    if (isSelf) shadow.ellipse(0, 0, 22, 9).stroke({ color: 0xfff1a8, alpha: 0.9, width: 2 });
    const rig = new CharacterRig(this.art, appearanceOf(entity.character?.id ?? 0n));
    const name = new Text({
      text: '',
      style: { fontSize: 12, fill: isSelf ? 0xfff1a8 : 0xffffff, stroke: { color: 0x000000, width: 3 } },
    });
    name.anchor.set(0.5, 1);
    name.position.set(0, -62);
    const bar = new Graphics();
    bar.position.set(-20, -60);
    root.addChild(shadow, rig.root, name, bar);
    this.things.addChild(root);
    const at = this.placer.screenOf(entity, isSelf, now);
    const view: EntityView = {
      root, rig, shadow, name, bar, lastHit: undefined, lastStruck: undefined, travel: 0, last: at, facing: entity.facing,
    };
    this.views.set(entity.id, view);
    return view;
  }
}

function drawBar(bar: Graphics, health: number, maxHealth: number, dead: boolean): void {
  const ratio = maxHealth > 0 ? Math.max(0, Math.min(1, health / maxHealth)) : 0;
  bar.clear().rect(0, 0, 40, 5).fill(0x000000);
  if (!dead) bar.rect(1, 1, 38 * ratio, 3).fill(ratio > 0.4 ? 0x6ed16e : 0xe0664f);
}
