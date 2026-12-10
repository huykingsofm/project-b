import type { Container } from 'pixi.js';
import { Rectangle, Sprite, Texture } from 'pixi.js';
import type { Exit } from '../world/model.js';
import { EXIT_PICTURE, exitFrameAt } from './exitFrame.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// The exits of the zone are drawn as a ring of light on the ground, where the area of the exit is.

// ExitViews draws the ring of each exit of the zone, as wide as the area of the exit, under the
// characters.
export class ExitViews {
  private readonly views = new Map<bigint, Sprite>();
  private frames: Texture[] | undefined;

  constructor(
    // marks lie on the ground, under the characters
    private readonly marks: Container,
    private readonly art: WorldArt,
    private readonly projection: Projection,
  ) {}

  // show puts the ring of each exit at the time, and takes away the ring of one that is gone.
  show(exits: readonly Exit[], now: number): void {
    const frames = this.framesOf();
    const frame = frames[exitFrameAt(frames.length, now)];
    for (const [id, view] of this.views) {
      if (exits.every((exit) => exit.entityId !== id)) {
        view.destroy();
        this.views.delete(id);
      }
    }
    if (frame === undefined) return;
    for (const exit of exits) {
      let view = this.views.get(exit.entityId);
      if (view === undefined) {
        view = new Sprite(frame);
        view.anchor.set(0.5);
        this.marks.addChild(view);
        this.views.set(exit.entityId, view);
      }
      view.texture = frame;
      const centre = this.projection.toScreen((exit.minX + exit.maxX) / 2, (exit.minY + exit.maxY) / 2);
      view.position.set(centre.x, centre.y);
      const size = Math.max(exit.maxX - exit.minX, exit.maxY - exit.minY);
      const scale = (size * this.projection.pixelsPerUnit) / frame.width;
      view.scale.set(scale, scale * this.projection.ratio);
    }
  }

  // clear forgets every ring, when the zone is another.
  clear(): void {
    for (const view of this.views.values()) view.destroy();
    this.views.clear();
  }

  // framesOf is the frames of the ring, cut from its sheet once.
  private framesOf(): Texture[] {
    if (this.frames === undefined) {
      const source = this.art.texture(EXIT_PICTURE).source;
      this.frames = (this.art.catalog.picture(EXIT_PICTURE).frames ?? []).map(
        ([x, y, width, height]) => new Texture({ source, frame: new Rectangle(x, y, width, height) }),
      );
    }
    return this.frames;
  }
}
