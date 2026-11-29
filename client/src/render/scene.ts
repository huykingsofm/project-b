import { Container, Graphics, Sprite, Text, type Application, type Texture } from 'pixi.js';
import type { Entity, WorldModel, ZoneModel } from '../world/model.js';
import { BODY_FEET, BODY_ORIGIN, BODY_SIZE, TREE_PROP, type Art } from './assets.js';
import { facingOf } from './directions.js';
import { MAGIC_FRAMES } from './magic.js';
import { Projection } from './projection.js';

// The scene draws the model: what is in the zonelayer of the player, as the player's camera sees
// it. It is a function of the model and the time; it changes nothing of the model.

// TILE is the length of a tile of the ground, in units.
const TILE = 64;
const EFFECT_MS = 460;
const FLOATER_MS = 900;
const SWING_MS = 300;
const SWING_REACH = 10;

interface EntityView {
  root: Container;
  holder: Container;
  body: Sprite;
  shadow: Graphics;
  name: Text;
  bar: Graphics;
  lastHit: object | undefined;
  lastStruck: number | undefined;
}

interface Timed {
  display: Sprite | Text;
  born: number;
}

export interface SceneOptions {
  // tickMs is the length of a tick of the server: a move is shown over one tick
  tickMs: number;
  // zoom is how much bigger than the art the screen shows the world
  zoom: number;
}

export class Scene {
  private readonly camera = new Container();
  private readonly ground = new Graphics();
  private readonly things = new Container();
  private readonly effects = new Container();
  private readonly aimRing = new Graphics();
  private readonly views = new Map<bigint, EntityView>();
  private readonly walls: Sprite[] = [];
  private readonly timed: Timed[] = [];
  private zone: ZoneModel | undefined;
  readonly projection: Projection;

  constructor(
    private readonly app: Application,
    private readonly art: Art,
    private readonly magic: readonly Texture[],
    private readonly options: SceneOptions,
  ) {
    this.projection = new Projection(1);
    this.things.sortableChildren = true;
    this.camera.addChild(this.ground, this.things, this.aimRing, this.effects);
    this.camera.scale.set(options.zoom);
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
    const self = layer.entities.get(layer.viewerEntityId);
    if (self !== undefined) {
      const at = this.screenOf(self, now);
      this.camera.position.set(
        this.app.screen.width / 2 - at.x * this.options.zoom,
        this.app.screen.height / 2 - at.y * this.options.zoom,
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

  // groundAt is the place of the ground that a point of the screen shows, in units.
  groundAt(screenX: number, screenY: number): { x: number; y: number } {
    return this.projection.toGround(
      (screenX - this.camera.x) / this.options.zoom,
      (screenY - this.camera.y) / this.options.zoom,
    );
  }

  // characterAt is the character other than the player's own that is drawn at a point of the
  // screen, if there is one.
  characterAt(world: WorldModel, screenX: number, screenY: number): Entity | undefined {
    const layer = world.zoneLayerOfSelf();
    if (layer === undefined) return undefined;
    const x = (screenX - this.camera.x) / this.options.zoom;
    const y = (screenY - this.camera.y) / this.options.zoom;
    let nearest: Entity | undefined;
    let best = 40;
    for (const entity of layer.entities.values()) {
      const view = this.views.get(entity.id);
      if (view === undefined || entity.character === undefined || entity.dead) continue;
      if (entity.id === layer.viewerEntityId) continue;
      const distance = Math.hypot(view.root.x - x, view.root.y - 30 - y);
      if (distance < best) {
        best = distance;
        nearest = entity;
      }
    }
    return nearest;
  }

  private useZone(zone: ZoneModel): void {
    if (this.zone === zone) return;
    this.zone = zone;
    const width = zone.widthTiles * TILE;
    const height = zone.heightTiles * TILE;
    const corner = this.projection.toScreen(width, height);
    this.ground.clear().rect(0, 0, corner.x, corner.y).fill(0x95b75b);
    for (let i = 0; i <= zone.widthTiles; i++) {
      const top = this.projection.toScreen(i * TILE, 0);
      this.ground.moveTo(top.x, 0).lineTo(top.x, corner.y);
    }
    for (let j = 0; j <= zone.heightTiles; j++) {
      const left = this.projection.toScreen(0, j * TILE);
      this.ground.moveTo(0, left.y).lineTo(corner.x, left.y);
    }
    this.ground.stroke({ color: 0x5f7a38, alpha: 0.35, width: 1 });
    this.ground.rect(0, 0, corner.x, corner.y).stroke({ color: 0x3d5226, width: 3 });
    for (const wall of this.walls.splice(0)) wall.destroy();
    for (let ty = 0; ty < zone.heightTiles; ty++) {
      for (let tx = 0; tx < zone.widthTiles; tx++) {
        if (!zone.isWallTile(tx, ty)) continue;
        const at = this.projection.toScreen((tx + 0.5) * TILE, (ty + 0.9) * TILE);
        const tree = new Sprite(this.art.prop(TREE_PROP));
        tree.anchor.set(0.5, 0.92);
        tree.scale.set(0.62);
        tree.position.set(at.x, at.y);
        tree.zIndex = at.y;
        this.things.addChild(tree);
        this.walls.push(tree);
      }
    }
  }

  private screenOf(entity: Entity, now: number): { x: number; y: number; moving: boolean } {
    const motion = entity.motion;
    if (motion === undefined) return { ...this.projection.toScreen(entity.x, entity.y), moving: false };
    const t = (now - motion.startedAt) / this.options.tickMs;
    const k = Math.min(Math.max(t, 0), 1);
    const x = motion.fromX + (motion.toX - motion.fromX) * k;
    const y = motion.fromY + (motion.toY - motion.fromY) * k;
    return { ...this.projection.toScreen(x, y), moving: t < 1.6 };
  }

  private showCharacter(entity: Entity, isSelf: boolean, now: number): void {
    const detail = entity.character;
    if (detail === undefined) return;
    const view = this.views.get(entity.id) ?? this.makeView(entity, isSelf);
    const at = this.screenOf(entity, now);
    view.root.position.set(at.x, at.y);
    view.root.zIndex = at.y;
    const facing = facingOf(entity.facing);
    view.body.texture = this.art.body(facing.view, 0, Number(detail.id % 5n));
    view.holder.scale.x = facing.mirror ? -1 : 1;
    const lunge = this.lungeOf(entity, now);
    const bob = at.moving ? -Math.abs(Math.sin(now / 90)) * 3 : -((Math.sin(now / 320) + 1) / 2) * 1.5;
    view.holder.y = bob + lunge.y;
    view.holder.x = lunge.x;
    view.holder.rotation = at.moving ? Math.sin(now / 90) * 0.05 : 0;
    view.holder.alpha = entity.dead ? 0.35 : 1;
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

  private makeView(entity: Entity, isSelf: boolean): EntityView {
    const root = new Container();
    const shadow = new Graphics();
    shadow.ellipse(0, 0, 22, 9).fill({ color: 0x000000, alpha: 0.28 });
    if (isSelf) shadow.ellipse(0, 0, 26, 11).stroke({ color: 0xfff1a8, alpha: 0.9, width: 2 });
    const holder = new Container();
    const body = new Sprite();
    body.width = BODY_SIZE;
    body.height = BODY_SIZE;
    body.position.set(-(BODY_FEET.x - BODY_ORIGIN.x), -(BODY_FEET.y - BODY_ORIGIN.y));
    holder.addChild(body);
    const name = new Text({
      text: '',
      style: { fontSize: 12, fill: isSelf ? 0xfff1a8 : 0xffffff, stroke: { color: 0x000000, width: 3 } },
    });
    name.anchor.set(0.5, 1);
    name.position.set(0, -80);
    const bar = new Graphics();
    bar.position.set(-20, -78);
    root.addChild(shadow, holder, name, bar);
    this.things.addChild(root);
    const view: EntityView = { root, holder, body, shadow, name, bar, lastHit: undefined, lastStruck: undefined };
    this.views.set(entity.id, view);
    return view;
  }

  // lungeOf is how far the body is thrown toward where it looks while it swings, in pixels of the
  // screen: out and back over SWING_MS.
  private lungeOf(entity: Entity, now: number): { x: number; y: number } {
    if (entity.swungAt === undefined) return { x: 0, y: 0 };
    const age = (now - entity.swungAt) / SWING_MS;
    if (age < 0 || age >= 1) return { x: 0, y: 0 };
    const reach = Math.sin(age * Math.PI) * SWING_REACH;
    const angle = (entity.facing * Math.PI) / 8;
    return { x: Math.cos(angle) * reach, y: Math.sin(angle) * reach * this.projection.ratio };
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
