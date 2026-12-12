import { Container, Graphics, type Application } from 'pixi.js';
import type { Point } from '../world/geometry.js';
import { litCircles } from '../world/sight.js';
import { zoneNumberOf, type Entity, type WorldModel, type ZoneLayerModel } from '../world/model.js';
import { outlineOf, type AreaOnGround } from '../game/skillArea.js';
import { type CharacterWords, CharacterViews } from './characterViews.js';
import { shakeOf, type HitWeight } from './hitFeel.js';
import { CameraFocus } from './cameraFocus.js';
import { ActivityViews } from './activityViews.js';
import { Effects } from './effects.js';
import { ExitViews } from './exitViews.js';
import { Fog } from './fog.js';
import { Ground } from './ground.js';
import { ItemViews } from './itemViews.js';
import { motionReduced } from './motion.js';
import { PictureClips } from './pictureClips.js';
import { Placer, type PresentedSelf } from './placer.js';
import { Projection } from './projection.js';
import { FlightViews, type ShownFlight } from './flightViews.js';
import { ZOOM_DEFAULT, zoomedBy } from './zoom.js';
import type { WorldArt } from './worldArt.js';
import type { ShownEffectKind } from '../game/characterEffect.js';
import { CharacterEffectViews } from './characterEffectViews.js';
import { BubbleViews, type BubbleOptions } from './bubbles.js';
import type { SoundCue } from '../audio/soundMixer.js';

// The scene draws the model: what is in the zonelayer of the player, as the player's camera sees
// it. It is a function of the model and the time; it changes nothing of the model. It puts together
// the ground, the characters, the effects and the circle of the aim, and follows the player's
// character with the camera.

interface SceneOptions {
  // tickMs is the length of a tick of the server: a move is shown over one tick
  tickMs: number;
  // presentedSelf is where the player's own character is drawn at a time, with what the player did
  // over what the server told; nothing when it is not known, and the scene then draws the move that
  // the server told
  presentedSelf?: PresentedSelf;
  // drawnTickAt is the tick of the server, with a fraction, that the others are drawn at (Placer)
  drawnTickAt?: (now: number) => number | undefined;
  // fogDarkness is how dim what the character does not see is, from 0 (not dimmed) to 1 (black)
  fogDarkness?: number;
  // fogMist is how thick the mist is over what the character does not see, from 0 to 1
  fogMist?: number;
  // words name a monster by its species, in the language of the player, and say the family of the
  // font of the names over the heads; a scene with none writes the name that the server tells
  words?: CharacterWords;
  // skillNumbers are the public numbers of the configuration, which the looks of the skills read
  skillNumbers?: ReadonlyMap<string, number>;
}

// ShownFlights are the things that fly that the scene draws at a time: the player's own, where the
// prediction says, and the things of the server that took them over and are not drawn again.
interface ShownFlights {
  own: readonly ShownFlight[];
  takenOver: ReadonlySet<bigint>;
}

// ShownAim is the skill whose range the scene draws around the player's character, in units: the
// one that is aimed, with the area that it hits at the point of the ground that the mouse is on, as
// the skill works it out from where the character is drawn, or the one whose slot the mouse is on,
// with its range alone.
export interface ShownAim {
  rangeUnits: number;
  area?: (from: Point) => AreaOnGround | undefined;
}

// PICK_REACH is the least distance from the body of a character, in pixels of the ground, at which a point still picks it; a body wider than that is picked within its own radius.
const PICK_REACH = 64;

export class Scene {
  private readonly camera = new Container();
  private readonly things = new Container();
  // bubblesOverThings hold the bubbles with the lines that characters say, over everything of the ground
  private readonly bubblesOverThings = new Container();
  private readonly bubbles: BubbleViews;
  private readonly characterEffects: CharacterEffectViews;
  // effectsOverThings hold the effects that characters show at their feet
  private readonly effectsOverThings = new Container();
  // itemsOnTheGround are drawn over the characters and the corpses, so that none hides them
  private readonly itemsOnTheGround = new Container();
  // marksOnTheGround lie on the ground, under the characters: the circle of a charge and the ring of an exit
  private readonly marksOnTheGround = new Container();
  private readonly aimRing = new Graphics();
  private readonly ground: Ground;
  private readonly effects: Effects;
  private readonly activities: ActivityViews;
  private readonly views: CharacterViews;
  private readonly items: ItemViews;
  private readonly flights: FlightViews;
  private readonly exits: ExitViews;
  private readonly placer: Placer;
  private readonly fog: Fog;
  private readonly fogDarkness: number;
  private readonly fogMist: number;
  private zoom = ZOOM_DEFAULT;
  // shaking is the last blow that the player's own character gave or took, and when: it shakes the screen
  private shaking: { weight: HitWeight; at: number } | undefined;
  readonly projection: Projection;
  // focus is what the camera looks at: the character, or where the player took it
  readonly focus = new CameraFocus();
  // coveredBottom is the height of the strip at the bottom of the screen that the HUD covers, in pixels
  coveredBottom = 0;

  constructor(
    private readonly app: Application,
    private readonly worldArt: WorldArt,
    options: SceneOptions,
  ) {
    this.projection = new Projection(1);
    this.placer = new Placer(this.projection, options.tickMs, options.presentedSelf, options.drawnTickAt);
    this.ground = new Ground(worldArt, this.projection, this.things);
    const clips = new PictureClips(worldArt);
    this.effects = new Effects(clips);
    this.views = new CharacterViews(this.things, worldArt, this.placer, this.effects, this.projection, clips,
      options.words);
    this.items = new ItemViews(this.itemsOnTheGround, worldArt, this.placer);
    this.exits = new ExitViews(this.marksOnTheGround, worldArt, this.projection);
    this.flights = new FlightViews(this.things, worldArt, this.placer, this.projection);
    this.activities = new ActivityViews(
      this.things, this.marksOnTheGround, worldArt, this.placer, this.projection, options.skillNumbers ?? new Map(),
    );
    this.things.sortableChildren = true;
    this.itemsOnTheGround.sortableChildren = true;
    this.camera.addChild(this.ground.root, this.marksOnTheGround, this.things, this.itemsOnTheGround, this.aimRing, this.effects.root, this.effectsOverThings, this.bubblesOverThings);
    this.bubbles = new BubbleViews(this.bubblesOverThings, this.views);
    this.characterEffects = new CharacterEffectViews(this.effectsOverThings, worldArt, this.views);
    app.stage.addChild(this.camera);
    this.fog = new Fog(app, this.projection, worldArt);
    this.fogDarkness = options.fogDarkness ?? 0;
    this.fogMist = options.fogMist ?? 0.6;
  }

  // showCharacterEffects starts the effects that characters showed and moves the ones on that play,
  // and gives their sounds and the kinds of the ones of the player's own character.
  showCharacterEffects(world: WorldModel, now: number): { cues: SoundCue[]; own: ShownEffectKind[] } {
    return this.characterEffects.update(world.zoneLayerOfSelf(), now);
  }

  // showBubbles shows the lines that characters said and moves the bubbles on, and gives the sounds
  // that their letters make.
  showBubbles(world: WorldModel, now: number, options: BubbleOptions): SoundCue[] {
    return this.bubbles.update(world.zoneLayerOfSelf(), now, options);
  }

  // draw shows the model at the time, in milliseconds of the clock of the client.
  // aim is the range and the area of the skill that is aimed or pointed at, or undefined when there
  // is none. flights are the player's own things that fly.
  draw(world: WorldModel, now: number, aim?: ShownAim, flights?: ShownFlights): void {
    const layer = world.zoneLayerOfSelf();
    const zone = world.zoneOfSelf();
    if (layer === undefined || zone === undefined) return;
    // the world is not shown while the pictures of the ground of the zone load
    this.camera.visible = this.worldArt.prepareZone(zoneNumberOf(layer.zoneId));
    if (!this.camera.visible) return;
    if (this.ground.use(zone, zoneNumberOf(layer.zoneId))) {
      this.focus.leaveZone();
      this.views.clear();
      this.items.clear();
      this.flights.clear();
      this.activities.clear();
      this.exits.clear();
    }
    this.ground.showStatics(layer);
    this.exits.show(zone.exits, now);
    this.camera.scale.set(this.zoom);
    const self = layer.entities.get(layer.viewerEntityId);
    const at = this.focus.update(now, self === undefined ? undefined : this.placer.screenOf(self, true, now), {
      screen: this.app.screen,
      coveredBottom: this.coveredBottom,
      map: this.mapSize(zone.widthCells * zone.cellUnit, zone.heightCells * zone.cellUnit),
      zoom: this.zoom,
    });
    const shake = this.shakeAt(now);
    if (at !== undefined) {
      this.camera.position.set(
        this.app.screen.width / 2 - at.x * this.zoom + shake.x,
        this.app.screen.height / 2 - at.y * this.zoom + shake.y,
      );
    }
    this.views.keepOnly(layer.entities);
    this.items.keepOnly(layer.entities);
    for (const entity of layer.entities.values()) {
      if (entity.corpse !== undefined) this.views.showCorpse(entity, now);
      if (entity.item !== undefined) this.items.show(entity, now);
      if (entity.character === undefined) continue;
      this.views.show(entity, entity.id === layer.viewerEntityId, now);
    }
    this.items.flyIn(layer.pickedUp, layer.entities, layer.viewerEntityId, now);
    this.flights.show(layer.entities.values(), flights?.own ?? [], flights?.takenOver ?? new Set(), now);
    this.activities.show(layer, now);
    this.showAim(self, aim, now);
    this.showFog(layer, self, now);
    this.effects.animate(now);
  }

  // shakeAt is by how much the screen is moved at the time: by the last blow of the player's own
  // character that was felt, and none when the player asked for less motion.
  private shakeAt(now: number): { x: number; y: number } {
    for (const weight of this.views.felt.splice(0)) this.shaking = { weight, at: now };
    if (this.shaking === undefined || motionReduced()) return { x: 0, y: 0 };
    return shakeOf(this.shaking.weight, now - this.shaking.at);
  }

  // mapSize is the size of a map of that many units, in the pixels of the ground.
  private mapSize(width: number, height: number): { width: number; height: number } {
    const corner = this.projection.toScreen(width, height);
    return { width: corner.x, height: corner.y };
  }


  // highlight outlines the character that is drawn under a point of the screen (the mouse), or else
  // the item, as the right mouse picks them, and takes the outline off the one that was; it is called
  // every frame, since the camera moves.
  highlight(world: WorldModel, screen: Point | undefined): void {
    const target = screen === undefined ? undefined : this.characterAt(world, screen.x, screen.y);
    const item = screen === undefined || target !== undefined
      ? undefined : this.itemAt(world, screen.x, screen.y);
    this.views.setHighlighted(target?.id);
    this.items.setHighlighted(item?.id);
  }

  // markMove shows the mark of a move at a place of the ground.
  markMove(ground: Point, now: number): void {
    const at = this.projection.toScreen(ground.x, ground.y);
    this.effects.moveMark(at.x, at.y, now);
  }

  // zoomBy changes the zoom by a factor, within its limits. A screen zoomed out may show more than
  // the character sees, and then the ground beyond its sight is empty of characters and items.
  zoomBy(factor: number): void {
    this.zoom = zoomedBy(this.zoom, factor);
  }

  // jumpCameraTo takes the camera to a place of the ground, in units, and leaves it there.
  jumpCameraTo(ground: Point): void {
    const at = this.projection.toScreen(ground.x, ground.y);
    this.focus.jumpTo(at);
  }

  // groundAt is the place of the ground that a point of the screen shows, in units.
  groundAt(screenX: number, screenY: number): Point {
    return this.projection.toGround(
      (screenX - this.camera.x) / this.zoom,
      (screenY - this.camera.y) / this.zoom,
    );
  }

  // groundViewport is the corners of the ground that the screen shows, in units.
  groundViewport(): { from: Point; to: Point } {
    return { from: this.groundAt(0, 0), to: this.groundAt(this.app.screen.width, this.app.screen.height) };
  }

  // itemAt is the item on the ground that is drawn at a point of the screen, if there is one.
  itemAt(world: WorldModel, screenX: number, screenY: number): Entity | undefined {
    const id = this.items.idAt({
      x: (screenX - this.camera.x) / this.zoom,
      y: (screenY - this.camera.y) / this.zoom,
    });
    return id === undefined ? undefined : world.zoneLayerOfSelf()?.entities.get(id);
  }

  // characterAt is the character other than the player's own that is drawn at a point of the
  // screen, if there is one: the nearest one within reach of its body. The reach of a character
  // is its own radius, and at least PICK_REACH pixels (of the ground, before the zoom).
  characterAt(
    world: WorldModel, screenX: number, screenY: number,
  ): Entity | undefined {
    const layer = world.zoneLayerOfSelf();
    if (layer === undefined) return undefined;
    const x = (screenX - this.camera.x) / this.zoom;
    const y = (screenY - this.camera.y) / this.zoom;
    let nearest: Entity | undefined;
    let best = Infinity;
    for (const entity of layer.entities.values()) {
      const foot = this.views.footOf(entity.id);
      if (foot === undefined || entity.character === undefined || entity.dead) continue;
      if (entity.id === layer.viewerEntityId) continue;
      const distance = Math.hypot(foot.x - x, foot.y - 28 - y);
      const reach = Math.max(PICK_REACH, entity.radius * this.projection.pixelsPerUnit);
      if (distance < reach && distance < best) {
        best = distance;
        nearest = entity;
      }
    }
    return nearest;
  }

  // showFog dims what the character and its group do not see. A character that stands in it is
  // drawn all the same (the server tells it when everyone sees it), under the mist like the ground.
  private showFog(layer: ZoneLayerModel, self: Entity | undefined, now: number): void {
    const selfAt = self === undefined
      ? undefined
      : this.projection.toGround(...pointOf(this.placer.screenOf(self, true, now)));
    const circles = litCircles(layer, selfAt);
    this.fog.show(
      this.fogDarkness, circles,
      { origin: { x: this.camera.x, y: this.camera.y }, zoom: this.zoom },
      { strength: this.fogMist, now },
    );
  }

  // showAim draws the circle of the range of the skill around the player's character, light, and
  // the area that it hits at the point that is aimed, darker.
  private showAim(self: Entity | undefined, aim: ShownAim | undefined, now: number): void {
    this.aimRing.clear();
    if (self === undefined || aim === undefined) return;
    const at = this.placer.screenOf(self, true, now);
    const radius = this.projection.radiusOnScreen(aim.rangeUnits);
    this.aimRing
      .ellipse(at.x, at.y, radius.x, radius.y)
      .fill({ color: 0xffffff, alpha: 0.06 })
      .stroke({ color: 0xfff1a8, alpha: 0.6, width: 2 });
    const area = aim.area?.(this.projection.toGround(at.x, at.y));
    if (area === undefined) return;
    const outline = outlineOf(area).map((point) => this.projection.toScreen(point.x, point.y));
    this.aimRing
      .poly(outline)
      .fill({ color: 0xffb347, alpha: 0.3 })
      .stroke({ color: 0xffd27a, alpha: 0.95, width: 2 });
  }
}

function pointOf(at: Point): [number, number] {
  return [at.x, at.y];
}
