import { Container, Rectangle, Sprite, Texture } from 'pixi.js';
import type { Point } from '../world/geometry.js';
import type { Entity, Flight } from '../world/model.js';
import type { Placer } from './placer.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// FLIGHT_ART is the sheet that a projectile is drawn with: the dragons of dragon flight, the one
// projectile there is. Its frames are drawn from the point the projectile was thrown from, turned
// toward where it flies, one after the other at FRAMES_PER_SECOND as it flies; the last ones, after
// it reached the end of its range, are its tail going out.
const FLIGHT_ART = 'effect/skill/dragon-flight';
const FRAMES_PER_SECOND = 120;
// FLIGHT_Z puts the dragons over the characters near where they were thrown from.
const FLIGHT_Z = 10_000;
// LIFT_PIXELS is how far above the ground the dragons fly, in pixels, as the art was drawn.
const LIFT_PIXELS = 24 * 0.590681;
// TAIL_SLACK_UNITS is how short of the end of its range a projectile that is gone may have been for
// its tail to be drawn going out: one that is gone sooner was stopped, and vanishes.
const TAIL_SLACK_UNITS = 40;

// ShownProjectile is a projectile to draw: a name that stays while it flies, its flight, and how far
// from the origin it is.
export interface ShownProjectile {
  key: string;
  flight: Flight;
  distance: number;
}

interface ProjectileView {
  root: Container;
  sprite: Sprite;
  flight: Flight;
  // how many seconds of the art it has flown, and when that was last told
  seconds: number;
  shownAt: number;
  // gone is when its projectile was last there, once it is not
  gone: boolean;
}

// ProjectileViews draw the projectiles that fly in the zonelayer: the player's own where the
// prediction says, and the others on the moves that the server told.
export class ProjectileViews {
  private readonly views = new Map<string, ProjectileView>();
  private frames: Texture[] | undefined;

  constructor(
    private readonly flights: Container,
    private readonly art: WorldArt,
    private readonly placer: Placer,
    private readonly projection: Projection,
  ) {}

  // show draws the projectiles at the time: `own` are the player's, and the entities that they took
  // over are not drawn again.
  show(entities: Iterable<Entity>, own: readonly ShownProjectile[], takenOver: ReadonlySet<bigint>, now: number): void {
    const shown: ShownProjectile[] = [...own];
    for (const entity of entities) {
      if (entity.projectile === undefined || takenOver.has(entity.id)) continue;
      const at = this.groundOf(this.placer.screenOf(entity, false, now));
      const { origin } = entity.projectile;
      shown.push({
        key: `entity-${entity.id}`,
        flight: entity.projectile,
        distance: Math.hypot(at.x - origin.x, at.y - origin.y),
      });
    }
    const here = new Set<string>();
    for (const projectile of shown) {
      here.add(projectile.key);
      const view = this.views.get(projectile.key) ?? this.make(projectile.key, projectile.flight);
      view.flight = projectile.flight;
      view.seconds = Math.max(0, projectile.distance - projectile.flight.startUnits) /
        Math.max(projectile.flight.speedPerSecond, 1);
      view.shownAt = now;
      view.gone = false;
    }
    for (const [key, view] of this.views) {
      if (!here.has(key)) this.goOut(key, view, now);
    }
    for (const view of this.views.values()) this.draw(view);
  }

  // clear forgets every view, when what they were put in is made again.
  clear(): void {
    this.views.clear();
  }

  // goOut lets a projectile that is gone draw its tail going out, when it went to the end of its
  // range, and takes out one that was stopped, or whose tail is out.
  private goOut(key: string, view: ProjectileView, now: number): void {
    const { flight } = view;
    const end = (flight.rangeUnits - flight.startUnits - TAIL_SLACK_UNITS) / Math.max(flight.speedPerSecond, 1);
    const seconds = view.seconds + (now - view.shownAt) / 1000;
    if (!view.gone && view.seconds < end) {
      this.drop(key, view);
      return;
    }
    if (!view.gone) {
      view.gone = true;
    }
    if (Math.floor(seconds * FRAMES_PER_SECOND) >= this.framesOf().length) {
      this.drop(key, view);
      return;
    }
    view.seconds = seconds;
    view.shownAt = now;
  }

  private draw(view: ProjectileView): void {
    const frames = this.framesOf();
    const index = Math.min(frames.length - 1, Math.floor(view.seconds * FRAMES_PER_SECOND));
    const frame = frames[index];
    if (frame === undefined) return;
    view.sprite.texture = frame;
    const offsets = this.offsetsOf()[index] ?? [0, 0];
    view.sprite.position.set(offsets[0], offsets[1]);
    const { origin, toward } = view.flight;
    const at = this.projection.toScreen(origin.x, origin.y);
    view.root.position.set(at.x, at.y - LIFT_PIXELS);
    view.root.zIndex = at.y + FLIGHT_Z;
    view.root.rotation = Math.atan2(toward.y - origin.y, toward.x - origin.x);
    view.root.scale.set(1, toward.x < origin.x ? -1 : 1);
  }

  private make(key: string, flight: Flight): ProjectileView {
    const root = new Container();
    const sprite = new Sprite();
    root.addChild(sprite);
    this.flights.addChild(root);
    const view = { root, sprite, flight, seconds: 0, shownAt: 0, gone: false };
    this.views.set(key, view);
    return view;
  }

  private drop(key: string, view: ProjectileView): void {
    view.root.destroy({ children: true });
    this.views.delete(key);
  }

  // framesOf is the frames of the art, cut from its sheet once.
  private framesOf(): Texture[] {
    if (this.frames === undefined) {
      const source = this.art.texture(FLIGHT_ART).source;
      this.frames = (this.art.catalog.picture(FLIGHT_ART).frames ?? []).map(
        ([x, y, width, height]) => new Texture({ source, frame: new Rectangle(x, y, width, height) }),
      );
    }
    return this.frames;
  }

  // offsetsOf is where the top left corner of each frame is drawn from the point it is thrown from.
  private offsetsOf(): Array<[number, number]> {
    return (this.art.catalog.picture(FLIGHT_ART).frames ?? []).map(([, , , , dx, dy]) => [dx, dy]);
  }

  private groundOf(screen: Point): Point {
    return this.projection.toGround(screen.x, screen.y);
  }
}
