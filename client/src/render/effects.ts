import { Container, Sprite, Text, type Texture } from 'pixi.js';
import { MAGIC_FRAMES } from './magic.js';

const EFFECT_MS = 460;
const FLOATER_MS = 900;

interface Timed {
  display: Sprite | Text;
  born: number;
}

// Effects are what shows for a moment on the screen: the effect of an attack that hit, and the
// damage over the head of a character. Each has a time of its own and goes when it is over.
export class Effects {
  readonly root = new Container();
  private readonly timed: Timed[] = [];

  constructor(private readonly magic: readonly Texture[]) {}

  // isFresh says whether something that happened at a time is recent enough to be shown.
  isFresh(at: number, now: number): boolean {
    return now - at < EFFECT_MS;
  }

  // hit shows the effect of an attack that hit, on the body of the target at a point of the screen.
  hit(x: number, y: number, now: number): void {
    const effect = new Sprite(this.magic[0]);
    effect.anchor.set(0.5);
    effect.position.set(x, y - 34);
    this.root.addChild(effect);
    this.timed.push({ display: effect, born: now });
  }

  // damage shows what the health of a character went up or down by, over its head.
  damage(x: number, y: number, change: number, now: number): void {
    const text = new Text({
      text: change > 0 ? `+${change}` : `${change}`,
      style: { fontSize: 16, fontWeight: 'bold', fill: change > 0 ? 0x9bf0a8 : 0xff8a7a, stroke: { color: 0x000000, width: 3 } },
    });
    text.anchor.set(0.5);
    text.position.set(x, y - 70);
    this.root.addChild(text);
    this.timed.push({ display: text, born: now });
  }

  // animate moves the effects and the damage on, and removes the ones that are over.
  animate(now: number): void {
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
