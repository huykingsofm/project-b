import { Container, Graphics, Rectangle, Sprite, Texture } from 'pixi.js';
import { outlineOf } from '../game/skillArea.js';
import type { ClipPlacement, LookCanvas, Paint } from '../skills/look.js';
import type { Point } from '../world/geometry.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// Clip is the frames of a picture, cut once: each with where its top left corner is drawn from the
// point it stands on.
interface Clip {
  textures: Texture[];
  offsets: Array<[number, number]>;
}

// PixiLookCanvas is the canvas that the looks of the skills draw with: each frame, the shapes that
// the looks ask for are drawn, under their keys, and the ones that no look asked for again are taken
// away (`endFrame`). The clips are put with the things, sorted by how low they stand on the screen;
// the circles and the bands lie on the ground, under them.
export class PixiLookCanvas implements LookCanvas {
  private readonly sprites = new Map<string, Sprite>();
  private readonly shapes = new Map<string, Graphics>();
  private readonly clips = new Map<string, Clip>();
  private drawn = new Set<string>();

  constructor(
    private readonly things: Container,
    private readonly marks: Container,
    private readonly art: WorldArt,
    private readonly projection: Projection,
  ) {}

  clip(key: string, art: string, at: Point, elapsedMilliseconds: number, placement: ClipPlacement): boolean {
    const clip = this.clipOf(art);
    const played = Math.floor((Math.max(0, elapsedMilliseconds) / 1000) * placement.framesPerSecond);
    const count = clip.textures.length - (placement.fromFrame ?? 0);
    if (count <= 0 || (!placement.loops && played >= count)) return false;
    const frame = (placement.fromFrame ?? 0) + (placement.loops ? played % count : played);
    const texture = clip.textures[frame];
    if (texture === undefined) return false;
    const sprite = this.spriteOf(key);
    sprite.texture = texture;
    const [dx, dy] = clip.offsets[frame] ?? [0, 0];
    const foot = this.projection.toScreen(at.x, at.y);
    sprite.rotation = 0;
    sprite.pivot.set(0, 0);
    if (placement.along !== undefined) {
      // the clip stands up from the middle of its foot, which is turned so that up is the way, and is
      // stretched from its foot to the point
      const end = this.projection.toScreen(placement.along.to.x, placement.along.to.y);
      const length = Math.hypot(end.x - foot.x, end.y - foot.y);
      sprite.pivot.set(-dx, -dy);
      sprite.position.set(foot.x, foot.y);
      sprite.rotation = Math.atan2(end.y - foot.y, end.x - foot.x) + Math.PI / 2;
      sprite.scale.set(1, Math.max(length, 1) / placement.along.lengthPixels);
      sprite.zIndex = Math.max(foot.y, end.y) + 1;
      return true;
    }
    const scale = placement.width === undefined || placement.width.units === 0
      ? 1
      : this.projection.radiusOnScreen(placement.width.units / 2).x * 2 / placement.width.cellPixels;
    sprite.scale.set(scale);
    sprite.position.set(foot.x + dx * scale, foot.y + dy * scale);
    sprite.zIndex = foot.y + (placement.depth === 'behind' ? -0.5 : placement.depth === 'front' ? 0.5 : 1);
    return true;
  }

  circle(key: string, at: Point, radiusUnits: number, paint: Paint): void {
    const shape = this.shapeOf(key);
    const centre = this.projection.toScreen(at.x, at.y);
    const radius = this.projection.radiusOnScreen(radiusUnits);
    shape.clear().ellipse(centre.x, centre.y, radius.x, radius.y);
    this.paint(shape, paint);
  }

  band(key: string, from: Point, to: Point, radiusUnits: number, paint: Paint): void {
    const shape = this.shapeOf(key);
    const outline = outlineOf({ shape: 'band', from, to, radiusUnits })
      .map((point) => this.projection.toScreen(point.x, point.y));
    shape.clear().poly(outline);
    this.paint(shape, paint);
  }

  // endFrame takes away what no look drew since the last frame.
  endFrame(): void {
    for (const [key, sprite] of this.sprites) {
      if (this.drawn.has(key)) continue;
      sprite.destroy();
      this.sprites.delete(key);
    }
    for (const [key, shape] of this.shapes) {
      if (this.drawn.has(key)) continue;
      shape.destroy();
      this.shapes.delete(key);
    }
    this.drawn = new Set();
  }

  // clear forgets every shape, when the things that they were put in are made again, and takes the
  // circles off the ground.
  clear(): void {
    for (const shape of this.shapes.values()) shape.destroy();
    this.shapes.clear();
    this.sprites.clear();
    this.drawn = new Set();
  }

  private paint(shape: Graphics, paint: Paint): void {
    shape.fill({ color: paint.fill, alpha: paint.fillAlpha });
    if (paint.edge !== undefined) shape.stroke({ color: paint.edge, alpha: paint.edgeAlpha ?? 1, width: 2 });
  }

  private spriteOf(key: string): Sprite {
    this.drawn.add(key);
    let sprite = this.sprites.get(key);
    if (sprite === undefined) {
      sprite = this.things.addChild(new Sprite());
      this.sprites.set(key, sprite);
    }
    return sprite;
  }

  private shapeOf(key: string): Graphics {
    this.drawn.add(key);
    let shape = this.shapes.get(key);
    if (shape === undefined) {
      shape = this.marks.addChild(new Graphics());
      this.shapes.set(key, shape);
    }
    return shape;
  }

  // clipOf is the frames of the picture, cut from its sheet once.
  private clipOf(id: string): Clip {
    let clip = this.clips.get(id);
    if (clip === undefined) {
      const source = this.art.texture(id).source;
      const frames = this.art.catalog.picture(id).frames ?? [];
      clip = {
        textures: frames.map(([x, y, width, height]) => new Texture({ source, frame: new Rectangle(x, y, width, height) })),
        offsets: frames.map(([, , , , dx, dy]) => [dx, dy]),
      };
      this.clips.set(id, clip);
    }
    return clip;
  }
}
