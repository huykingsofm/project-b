import { Container, Rectangle, Sprite, Texture } from 'pixi.js';
import { lookOfSkill } from '../skills/index.js';
import type { FlightLook } from '../skills/look.js';
import type { Point } from '../world/geometry.js';
import type { Entity, Flight } from '../world/model.js';
import type { Placer } from './placer.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// A thing of a skill that flies is drawn with the sheet that the look of its skill names: its frames
// from the point that it was thrown from, turned toward where it flies, one after the other as it
// flies; the last ones, after it reached the end of its range, are its tail going out.
// FLIGHT_Z puts it over the characters near where it was thrown from.
const FLIGHT_Z = 10_000;
// TAIL_SLACK_UNITS is how short of the end of its range a thing that is gone may have been for its
// tail to be drawn going out: one that is gone sooner was stopped, and vanishes.
const TAIL_SLACK_UNITS = 40;

// ShownFlight is a thing that flies to draw: a name that stays while it flies, its skill, its
// flight, and how far from the origin it is.
export interface ShownFlight {
  key: string;
  skillId: number;
  flight: Flight;
  distance: number;
}

interface FlightView {
  root: Container;
  sprite: Sprite;
  look: FlightLook;
  flight: Flight;
  // how many seconds of the art it has flown, and when that was last told
  seconds: number;
  shownAt: number;
  // gone is when its thing was last there, once it is not
  gone: boolean;
}

// FlightViews draw the things of the skills that fly in the zonelayer: the player's own where the
// prediction says, and the others on the moves that the server told.
export class FlightViews {
  private readonly views = new Map<string, FlightView>();
  private readonly frames = new Map<string, Texture[]>();

  constructor(
    private readonly flights: Container,
    private readonly art: WorldArt,
    private readonly placer: Placer,
    private readonly projection: Projection,
  ) {}

  // show draws the things that fly at the time: `own` are the player's, and the entities that they
  // took over are not drawn again.
  show(entities: Iterable<Entity>, own: readonly ShownFlight[], takenOver: ReadonlySet<bigint>, now: number): void {
    const shown: ShownFlight[] = [...own];
    for (const entity of entities) {
      const skillId = entity.skillEntity?.skillId ?? 0;
      const flight = lookOfSkill(skillId)?.flight?.flightOf(entity);
      if (flight === undefined || takenOver.has(entity.id)) continue;
      const at = this.groundOf(this.placer.screenOf(entity, false, now));
      shown.push({
        key: `entity-${entity.id}`,
        skillId,
        flight,
        distance: Math.hypot(at.x - flight.origin.x, at.y - flight.origin.y),
      });
    }
    const here = new Set<string>();
    for (const flying of shown) {
      const look = lookOfSkill(flying.skillId)?.flight;
      if (look === undefined) continue;
      here.add(flying.key);
      const view = this.views.get(flying.key) ?? this.make(flying.key, look, flying.flight);
      view.flight = flying.flight;
      view.seconds = Math.max(0, flying.distance - flying.flight.startUnits) /
        Math.max(flying.flight.speedPerSecond, 1);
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

  // goOut lets a thing that is gone draw its tail going out, when it went to the end of its range,
  // and takes out one that was stopped, or whose tail is out.
  private goOut(key: string, view: FlightView, now: number): void {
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
    if (Math.floor(seconds * view.look.framesPerSecond) >= this.framesOf(view.look.art).length) {
      this.drop(key, view);
      return;
    }
    view.seconds = seconds;
    view.shownAt = now;
  }

  private draw(view: FlightView): void {
    const frames = this.framesOf(view.look.art);
    const index = Math.min(frames.length - 1, Math.floor(view.seconds * view.look.framesPerSecond));
    const frame = frames[index];
    if (frame === undefined) return;
    view.sprite.texture = frame;
    const offsets = this.offsetsOf(view.look.art)[index] ?? [0, 0];
    view.sprite.position.set(offsets[0], offsets[1]);
    const { origin, toward } = view.flight;
    const at = this.projection.toScreen(origin.x, origin.y);
    view.root.position.set(at.x, at.y - view.look.liftPixels);
    view.root.zIndex = at.y + FLIGHT_Z;
    view.root.rotation = Math.atan2(toward.y - origin.y, toward.x - origin.x);
    view.root.scale.set(1, toward.x < origin.x ? -1 : 1);
  }

  private make(key: string, look: FlightLook, flight: Flight): FlightView {
    const root = new Container();
    const sprite = new Sprite();
    root.addChild(sprite);
    this.flights.addChild(root);
    const view = { root, sprite, look, flight, seconds: 0, shownAt: 0, gone: false };
    this.views.set(key, view);
    return view;
  }

  private drop(key: string, view: FlightView): void {
    view.root.destroy({ children: true });
    this.views.delete(key);
  }

  // framesOf is the frames of the art, cut from its sheet once.
  private framesOf(art: string): Texture[] {
    let frames = this.frames.get(art);
    if (frames === undefined) {
      const source = this.art.texture(art).source;
      frames = (this.art.catalog.picture(art).frames ?? []).map(
        ([x, y, width, height]) => new Texture({ source, frame: new Rectangle(x, y, width, height) }),
      );
      this.frames.set(art, frames);
    }
    return frames;
  }

  // offsetsOf is where the top left corner of each frame is drawn from the point it is thrown from.
  private offsetsOf(art: string): Array<[number, number]> {
    return (this.art.catalog.picture(art).frames ?? []).map(([, , , , dx, dy]) => [dx, dy]);
  }

  private groundOf(screen: Point): Point {
    return this.projection.toGround(screen.x, screen.y);
  }
}
