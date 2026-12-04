import { Container, Graphics, RenderTexture, Sprite, Texture, type Application } from 'pixi.js';
import type { Point } from '../world/geometry.js';
import { SOFT_FROM, type LitCircle } from '../world/sight.js';
import { Mist } from './mist.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// Fog darkens the screen and lifts the dark in each lit circle, softly at its edge. What is not seen
// is dimmer, and not black. It is drawn into a texture the size of the screen, over the camera.
export class Fog {
  private texture: RenderTexture;
  private readonly picture: Sprite;
  private readonly dark = new Graphics();
  private readonly mist: Mist;
  private readonly clouds = new Container();
  private readonly lifts = new Container();
  private readonly pool: Sprite[] = [];
  private readonly drawn = new Container();
  private readonly glow = glowTexture();

  constructor(
    private readonly app: Application,
    private readonly projection: Projection,
    art: WorldArt,
  ) {
    this.mist = new Mist(art);
    this.texture = this.makeTexture();
    this.picture = new Sprite(this.texture);
    this.picture.eventMode = 'none';
    this.drawn.addChild(this.dark, this.clouds, this.lifts);
    app.stage.addChild(this.picture);
  }

  // show draws the fog: `darkness` is how dim what is not seen is, from 0 to 1, and `circles` is
  // where it is lifted, in units of the ground. `camera` is where the ground is on the
  // screen: the origin of the ground, and the zoom.
  show(
    darkness: number, circles: readonly LitCircle[],
    camera: { origin: Point; zoom: number }, mist: { strength: number; now: number },
  ): void {
    const { width, height } = this.app.screen;
    this.picture.visible = (darkness > 0 || mist.strength > 0) && circles.length > 0;
    if (!this.picture.visible) return;
    if (this.texture.width !== width || this.texture.height !== height) {
      this.texture.resize(width, height);
    }
    this.dark.clear();
    if (darkness > 0) {
      this.dark.rect(0, 0, width, height).fill({ color: 0x000000, alpha: darkness });
    }
    const place = (ground: Point) => {
      const at = this.projection.toScreen(ground.x, ground.y);
      return { x: camera.origin.x + at.x * camera.zoom, y: camera.origin.y + at.y * camera.zoom };
    };
    const perUnit = this.projection.radiusOnScreen(camera.zoom);
    const corner = (x: number, y: number) => this.projection.toGround(
      (x - camera.origin.x) / camera.zoom, (y - camera.origin.y) / camera.zoom,
    );
    this.clouds.removeChildren();
    // one by one: Pixi's addChild with no child at all throws, and there is none when the mist is off
    for (const wisp of this.mist.show(
      corner(0, 0), corner(width, height), mist.strength, mist.now, place, perUnit,
    )) {
      this.clouds.addChild(wisp);
    }
    const lifts = circles;
    while (this.pool.length < lifts.length) {
      const lift = new Sprite(this.glow);
      lift.anchor.set(0.5);
      lift.blendMode = 'erase';
      this.pool.push(lift);
    }
    this.lifts.removeChildren();
    lifts.forEach((circle, index) => {
      const lift = this.pool[index]!;
      const at = this.projection.toScreen(circle.x, circle.y);
      const radius = this.projection.radiusOnScreen(circle.radius);
      lift.position.set(camera.origin.x + at.x * camera.zoom, camera.origin.y + at.y * camera.zoom);
      lift.width = radius.x * 2 * camera.zoom;
      lift.height = radius.y * 2 * camera.zoom;
      this.lifts.addChild(lift);
    });
    this.app.renderer.render({ container: this.drawn, target: this.texture, clear: true });
  }

  private makeTexture(): RenderTexture {
    const { width, height } = this.app.screen;
    return RenderTexture.create({ width, height });
  }
}

// glowTexture is a disc that is opaque to SOFT_FROM of its radius and fades to nothing at it.
function glowTexture(): Texture {
  const size = 256;
  const canvas = document.createElement('canvas');
  canvas.width = canvas.height = size;
  const context = canvas.getContext('2d')!;
  const gradient = context.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2);
  gradient.addColorStop(0, 'rgba(0,0,0,1)');
  gradient.addColorStop(SOFT_FROM, 'rgba(0,0,0,1)');
  gradient.addColorStop(1, 'rgba(0,0,0,0)');
  context.fillStyle = gradient;
  context.fillRect(0, 0, size, size);
  return Texture.from(canvas);
}
