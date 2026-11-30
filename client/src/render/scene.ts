import { Container, Graphics, type Application, type Texture } from 'pixi.js';
import type { Point } from '../world/geometry.js';
import type { Entity, WorldModel } from '../world/model.js';
import type { Art } from './assets.js';
import { CharacterViews } from './characterViews.js';
import { Effects } from './effects.js';
import { Ground } from './ground.js';
import { Placer, type PresentedSelf } from './placer.js';
import { Projection } from './projection.js';
import { ZOOM_DEFAULT, ZOOM_MIN, leastZoomFor, zoomedBy } from './zoom.js';
import type { WorldArt } from './worldArt.js';

// The scene draws the model: what is in the zonelayer of the player, as the player's camera sees
// it. It is a function of the model and the time; it changes nothing of the model. It puts together
// the ground, the characters, the effects and the circle of the aim, and follows the player's
// character with the camera.

// the number of an engine in its type: a zone is told by it, counted from 1
const ZONE_LOCAL = (1n << 56n) - 1n;

export interface SceneOptions {
  // tickMs is the length of a tick of the server: a move is shown over one tick
  tickMs: number;
  // presentedSelf is where the player's own character is drawn at a time, with what the player did
  // over what the server told; nothing when it is not known, and the scene then draws the move that
  // the server told
  presentedSelf?: PresentedSelf;
}

export class Scene {
  private readonly camera = new Container();
  private readonly things = new Container();
  private readonly aimRing = new Graphics();
  private readonly ground: Ground;
  private readonly effects: Effects;
  private readonly views: CharacterViews;
  private readonly placer: Placer;
  private zoom = ZOOM_DEFAULT;
  // leastZoom is the lowest zoom that the sight of the player's character allows
  private leastZoom = ZOOM_MIN;
  readonly projection: Projection;

  constructor(
    private readonly app: Application,
    art: Art,
    worldArt: WorldArt,
    magic: readonly Texture[],
    options: SceneOptions,
  ) {
    this.projection = new Projection(1);
    this.placer = new Placer(this.projection, options.tickMs, options.presentedSelf);
    this.ground = new Ground(worldArt, this.projection, this.things);
    this.effects = new Effects(magic);
    this.views = new CharacterViews(this.things, art, this.placer, this.effects, this.projection);
    this.things.sortableChildren = true;
    this.camera.addChild(this.ground.root, this.things, this.aimRing, this.effects.root);
    app.stage.addChild(this.camera);
  }

  // draw shows the model at the time, in milliseconds of the clock of the client.
  // aimRange is the radius, in units, of the circle shown around the player's character, or
  // undefined when no skill is aimed.
  draw(world: WorldModel, now: number, aimRange?: number): void {
    const layer = world.zoneLayerOfSelf();
    const zone = world.zoneOfSelf();
    if (layer === undefined || zone === undefined) return;
    if (this.ground.use(zone, Number(layer.zoneId & ZONE_LOCAL))) this.views.clear();
    this.ground.showStatics(layer);
    this.leastZoom = leastZoomFor(layer.sight, this.app.screen.width, this.app.screen.height);
    this.zoom = Math.max(this.zoom, this.leastZoom);
    this.camera.scale.set(this.zoom);
    const self = layer.entities.get(layer.viewerEntityId);
    if (self !== undefined) {
      const at = this.placer.screenOf(self, true, now);
      this.camera.position.set(
        this.app.screen.width / 2 - at.x * this.zoom,
        this.app.screen.height / 2 - at.y * this.zoom,
      );
    }
    this.views.keepOnly(layer.entities);
    for (const entity of layer.entities.values()) {
      if (entity.character === undefined) continue;
      this.views.show(entity, entity.id === layer.viewerEntityId, now);
    }
    this.showAim(self, aimRange, now);
    this.effects.animate(now);
  }

  // setRunning tells that the player holds the key of the run: their character is drawn running
  setRunning(running: boolean): void {
    this.views.selfRunning = running;
  }

  // zoomBy changes the zoom by a factor, within its limits and the one that the sight allows.
  zoomBy(factor: number): void {
    this.zoom = zoomedBy(this.zoom, factor, this.leastZoom);
  }

  // groundAt is the place of the ground that a point of the screen shows, in units.
  groundAt(screenX: number, screenY: number): Point {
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
      const foot = this.views.footOf(entity.id);
      if (foot === undefined || entity.character === undefined || entity.dead) continue;
      if (entity.id === layer.viewerEntityId) continue;
      const distance = Math.hypot(foot.x - x, foot.y - 28 - y);
      if (distance < best) {
        best = distance;
        nearest = entity;
      }
    }
    return nearest;
  }

  // showAim draws the circle of the range of the skill that is aimed around the player's character.
  private showAim(self: Entity | undefined, range: number | undefined, now: number): void {
    this.aimRing.clear();
    if (self === undefined || range === undefined) return;
    const at = this.placer.screenOf(self, true, now);
    const radius = this.projection.radiusOnScreen(range);
    this.aimRing
      .ellipse(at.x, at.y, radius.x, radius.y)
      .fill({ color: 0xffffff, alpha: 0.08 })
      .stroke({ color: 0xfff1a8, alpha: 0.9, width: 2 });
  }
}
