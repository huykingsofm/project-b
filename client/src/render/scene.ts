import { Container, Graphics, Sprite, Text, type Application, type Texture } from 'pixi.js';
import type { Entity, WorldModel, ZoneModel } from '../world/model.js';
import { motionAt } from '../world/motion.js';
import { appearanceOf } from './appearance.js';
import type { Art } from './assets.js';
import { CharacterRig } from './characterRig.js';
import { facingOfMove } from '../game/facing.js';
import { facingOf } from './directions.js';
import { MAGIC_FRAMES } from './magic.js';
import type { MapArt } from './mapArt.js';
import { poseOf } from './pose.js';
import { Projection } from './projection.js';
import { ZOOM_DEFAULT, zoomedBy } from './zoom.js';

// The scene draws the model: what is in the zonelayer of the player, as the player's camera sees
// it. It is a function of the model and the time; it changes nothing of the model.

// TILE is the length of a tile of the ground, in units.
const TILE = 64;
const EFFECT_MS = 460;
const FLOATER_MS = 900;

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
  last: { x: number; y: number };
}

interface Timed {
  display: Sprite | Text;
  born: number;
}

export interface SceneOptions {
  // tickMs is the length of a tick of the server: a move is shown over one tick
  tickMs: number;
  // presentedSelf is where the player's own character is drawn at a time, with what the player did
  // over what the server told; nothing when it is not known, and the scene then draws the move that
  // the server told
  presentedSelf?: (now: number) => { x: number; y: number; moving: boolean } | undefined;
}

export class Scene {
  private readonly camera = new Container();
  private readonly ground = new Container();
  private readonly things = new Container();
  private readonly effects = new Container();
  private readonly aimRing = new Graphics();
  private selfEntityId = 0n;
  private readonly views = new Map<bigint, EntityView>();
  private readonly timed: Timed[] = [];
  private zone: ZoneModel | undefined;
  private zoom = ZOOM_DEFAULT;
  readonly projection: Projection;

  constructor(
    private readonly app: Application,
    private readonly art: Art,
    private readonly mapArt: MapArt,
    private readonly magic: readonly Texture[],
    private readonly options: SceneOptions,
  ) {
    this.projection = new Projection(1);
    this.things.sortableChildren = true;
    this.camera.addChild(this.ground, this.things, this.aimRing, this.effects);
    app.stage.addChild(this.camera);
  }

  // draw shows the model at the time, in milliseconds of the clock of the client.
  // aimRange is the radius, in units, of the circle shown around the player's character, or
  // undefined when no skill is aimed.
  draw(world: WorldModel, now: number, aimRange?: number): void {
    const layer = world.zoneLayerOfSelf();
    const zone = world.zoneOfSelf();
    if (layer === undefined || zone === undefined) return;
    this.useZone(zone);
    this.selfEntityId = layer.viewerEntityId;
    this.camera.scale.set(this.zoom);
    const self = layer.entities.get(layer.viewerEntityId);
    if (self !== undefined) {
      const at = this.screenOf(self, now);
      this.camera.position.set(
        this.app.screen.width / 2 - at.x * this.zoom,
        this.app.screen.height / 2 - at.y * this.zoom,
      );
    }
    for (const [id, view] of this.views) {
      if (!layer.entities.has(id)) {
        view.root.destroy({ children: true });
        this.views.delete(id);
      }
    }
    for (const entity of layer.entities.values()) {
      if (entity.character === undefined) continue;
      this.showCharacter(entity, entity.id === layer.viewerEntityId, now);
    }
    this.showAim(self, aimRange, now);
    this.animate(now);
  }

  // zoomBy changes the zoom by a factor, within its limits.
  zoomBy(factor: number): void {
    this.zoom = zoomedBy(this.zoom, factor);
  }

  // groundAt is the place of the ground that a point of the screen shows, in units.
  groundAt(screenX: number, screenY: number): { x: number; y: number } {
    return this.projection.toGround(
      (screenX - this.camera.x) / this.zoom,
      (screenY - this.camera.y) / this.zoom,
    );
  }

  // characterAt is the character other than the player's own that is drawn at a point of the
  // screen, if there is one.
  characterAt(world: WorldModel, screenX: number, screenY: number): Entity | undefined {
    const layer = world.zoneLayerOfSelf();
    if (layer === undefined) return undefined;
    const x = (screenX - this.camera.x) / this.zoom;
    const y = (screenY - this.camera.y) / this.zoom;
    let nearest: Entity | undefined;
    let best = 32;
    for (const entity of layer.entities.values()) {
      const view = this.views.get(entity.id);
      if (view === undefined || entity.character === undefined || entity.dead) continue;
      if (entity.id === layer.viewerEntityId) continue;
      const distance = Math.hypot(view.root.x - x, view.root.y - 28 - y);
      if (distance < best) {
        best = distance;
        nearest = entity;
      }
    }
    return nearest;
  }

  // useZone makes the ground of the zone: the tiles of each layer, and the props. A prop that
  // characters walk over (a bridge) is part of the ground; any other is sorted with the characters
  // by the foot of it.
  private useZone(zone: ZoneModel): void {
    if (this.zone === zone) return;
    this.zone = zone;
    for (const child of this.ground.removeChildren()) child.destroy();
    for (const child of this.things.removeChildren()) child.destroy({ children: true });
    this.views.clear();
    const map = this.mapArt.document;
    const ratio = this.projection.ratio;
    for (const layer of map.layers) {
      for (let ty = 0; ty < layer.length; ty++) {
        const row = layer[ty] ?? [];
        for (let tx = 0; tx < row.length; tx++) {
          const index = row[tx] ?? -1;
          if (index < 0) continue;
          const tile = new Sprite(this.mapArt.tile(index));
          const at = this.projection.toScreen(tx * map.tileSize, ty * map.tileSize);
          tile.position.set(at.x, at.y);
          tile.scale.set(1, ratio);
          tile.cullable = true;
          this.ground.addChild(tile);
        }
      }
    }
    for (const [name, x, y, scale, anchorX, anchorY, behind] of map.objects) {
      const prop = new Sprite(this.mapArt.prop(name));
      const art = map.props[name];
      if (art === undefined) continue;
      prop.anchor.set(anchorX / art.width, anchorY / art.height);
      prop.scale.set(scale);
      const at = this.projection.toScreen(x, y);
      prop.position.set(at.x, at.y);
      prop.cullable = true;
      if (behind === 1) {
        this.ground.addChild(prop);
      } else {
        prop.zIndex = at.y;
        this.things.addChild(prop);
      }
    }
  }

  private screenOf(entity: Entity, now: number): { x: number; y: number; moving: boolean } {
    const presented = entity.id === this.selfEntityId ? this.options.presentedSelf?.(now) : undefined;
    if (presented !== undefined) {
      return { ...this.projection.toScreen(presented.x, presented.y), moving: presented.moving };
    }
    const motion = entity.motion;
    if (motion === undefined) return { ...this.projection.toScreen(entity.x, entity.y), moving: false };
    const t = (now - motion.startedAt) / this.options.tickMs;
    const k = Math.min(Math.max(t, 0), 1);
    const at = motionAt(motion, k);
    return { ...this.projection.toScreen(at.x, at.y), moving: t < 1.6 };
  }

  private showCharacter(entity: Entity, isSelf: boolean, now: number): void {
    const detail = entity.character;
    if (detail === undefined) return;
    const view = this.views.get(entity.id) ?? this.makeView(entity, isSelf, now);
    const at = this.screenOf(entity, now);
    view.root.position.set(at.x, at.y);
    view.root.zIndex = at.y;
    const dx = at.x - view.last.x;
    const dy = (at.y - view.last.y) / this.projection.ratio;
    if (at.moving) view.travel += Math.hypot(dx, dy);
    view.last = { x: at.x, y: at.y };
    // the server tells the facing of the player's own character a round trip late, so while it walks
    // on what the player did, it looks the way it goes
    const predicted = isSelf && this.options.presentedSelf?.(now) !== undefined;
    const facing = predicted && at.moving ? (facingOfMove(dx, dy) ?? entity.facing) : entity.facing;
    const castAge = entity.swungAt === undefined ? undefined : now - entity.swungAt;
    const pose = poseOf({
      travel: view.travel,
      moving: at.moving,
      castAge,
      seconds: now / 1000,
      phase: Number(detail.id % 7n) / 7,
    });
    view.rig.show(facingOf(facing), pose);
    view.rig.root.alpha = entity.dead ? 0.35 : 1;
    view.name.text = detail.name;
    view.name.alpha = entity.dead ? 0.5 : 1;
    this.drawBar(view.bar, detail.health, detail.maxHealth, entity.dead);
    if (entity.hit !== undefined && entity.hit !== view.lastHit) {
      view.lastHit = entity.hit;
      if (now - entity.hit.at < EFFECT_MS) this.showDamage(at.x, at.y, entity.hit.change, now);
    }
    if (entity.struckAt !== undefined && entity.struckAt !== view.lastStruck) {
      view.lastStruck = entity.struckAt;
      if (now - entity.struckAt < EFFECT_MS) this.showHitEffect(at.x, at.y, now);
    }
  }

  private makeView(entity: Entity, isSelf: boolean, now: number): EntityView {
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
    const at = this.screenOf(entity, now);
    const view: EntityView = {
      root, rig, shadow, name, bar, lastHit: undefined, lastStruck: undefined, travel: 0, last: at,
    };
    this.views.set(entity.id, view);
    return view;
  }

  // showAim draws the circle of the range of the skill that is aimed around the player's character.
  private showAim(self: Entity | undefined, range: number | undefined, now: number): void {
    this.aimRing.clear();
    if (self === undefined || range === undefined) return;
    const at = this.screenOf(self, now);
    const radius = this.projection.radiusOnScreen(range);
    this.aimRing
      .ellipse(at.x, at.y, radius.x, radius.y)
      .fill({ color: 0xffffff, alpha: 0.08 })
      .stroke({ color: 0xfff1a8, alpha: 0.9, width: 2 });
  }

  private drawBar(bar: Graphics, health: number, maxHealth: number, dead: boolean): void {
    const ratio = maxHealth > 0 ? Math.max(0, Math.min(1, health / maxHealth)) : 0;
    bar.clear().rect(0, 0, 40, 5).fill(0x000000);
    if (!dead) bar.rect(1, 1, 38 * ratio, 3).fill(ratio > 0.4 ? 0x6ed16e : 0xe0664f);
  }

  // showHitEffect shows the effect of an attack that hit, on the body of the target at a point of
  // the screen.
  private showHitEffect(x: number, y: number, now: number): void {
    const effect = new Sprite(this.magic[0]);
    effect.anchor.set(0.5);
    effect.position.set(x, y - 34);
    this.effects.addChild(effect);
    this.timed.push({ display: effect, born: now });
  }

  // showDamage shows what the health of a character went up or down by, over its head.
  private showDamage(x: number, y: number, change: number, now: number): void {
    const text = new Text({
      text: change > 0 ? `+${change}` : `${change}`,
      style: { fontSize: 16, fontWeight: 'bold', fill: change > 0 ? 0x9bf0a8 : 0xff8a7a, stroke: { color: 0x000000, width: 3 } },
    });
    text.anchor.set(0.5);
    text.position.set(x, y - 70);
    this.effects.addChild(text);
    this.timed.push({ display: text, born: now });
  }

  // animate moves the effects and the damage on, and removes the ones that are over.
  private animate(now: number): void {
    for (let i = this.timed.length - 1; i >= 0; i--) {
      const item = this.timed[i];
      if (item === undefined) continue;
      const age = now - item.born;
      if (item.display instanceof Sprite) {
        if (age >= EFFECT_MS) {
          item.display.destroy();
          this.timed.splice(i, 1);
          continue;
        }
        const frame = Math.min(MAGIC_FRAMES - 1, Math.floor((age / EFFECT_MS) * MAGIC_FRAMES));
        const texture = this.magic[frame];
        if (texture !== undefined) item.display.texture = texture;
      } else {
        if (age >= FLOATER_MS) {
          item.display.destroy();
          this.timed.splice(i, 1);
          continue;
        }
        item.display.alpha = 1 - age / FLOATER_MS;
        item.display.y -= 0.35;
      }
    }
  }
}
