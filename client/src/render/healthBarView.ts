import { Container, Graphics, Sprite } from 'pixi.js';
import { HealthBarTrail, type BarInput } from './healthBar.js';
import { motionReduced } from './motion.js';
import type { PictureClips } from './pictureClips.js';

// The bar of health over a head, drawn at every frame from the trail of its health
// (healthBar.ts): the bar, the red strip of what was lost, and the sprites that play at its edge.

const BAR_WIDTH = 40;
const BAR_HEIGHT = 5;
const INNER_WIDTH = 38;
const FRAMES_PER_SECOND = 30;
const GHOST_COLOR = 0xd94a3a;
// RESTORE_SCALE draws the plus signs of a heal smaller, to fit a bar of 40 pixels.
const RESTORE_SCALE = 0.55;
const SLASH = 'effect/health/slash';
const RESTORE = 'effect/health/restore';

interface PlayingSprite {
  sprite: Sprite;
  kind: 'slash' | 'restore';
  startedAt: number;
  // edge is where the slash landed, as a share of the bar; a plus follows the edge of the bar instead
  edge: number;
}

export class HealthBarView {
  private readonly trail: HealthBarTrail;
  private readonly playing: PlayingSprite[] = [];

  // bar is drawn here, and the sprites go into `root` over it
  constructor(
    private readonly root: Container, private readonly bar: Graphics, private readonly clips: PictureClips,
    health: number,
  ) {
    this.trail = new HealthBarTrail(health);
  }

  show(input: BarInput, dead: boolean): void {
    const frame = this.trail.step(input);
    const ratio = input.maxHealth > 0 ? Math.max(0, Math.min(1, frame.health / input.maxHealth)) : 0;
    this.bar.clear().rect(0, 0, BAR_WIDTH, BAR_HEIGHT).fill(0x000000);
    if (!dead) {
      if (frame.ghost !== undefined && input.maxHealth > 0) {
        const from = Math.max(0, Math.min(1, frame.ghost.from / input.maxHealth));
        const to = Math.max(0, Math.min(1, frame.ghost.to / input.maxHealth));
        this.bar.rect(1 + INNER_WIDTH * from, 1, INNER_WIDTH * (to - from), 3).fill(GHOST_COLOR);
      }
      this.bar.rect(1, 1, INNER_WIDTH * ratio, 3).fill(ratio > 0.4 ? 0x6ed16e : 0xe0664f);
    }
    this.bar.pivot.x = motionReduced() ? 0 : -frame.shakePx;
    if (frame.started !== undefined) this.start(frame.started, ratio, input.now);
    this.advance(ratio, input.now);
  }

  private start(kind: 'slash' | 'restore', ratio: number, now: number): void {
    const sprite = new Sprite();
    sprite.eventMode = 'none';
    if (kind === 'restore') sprite.scale.set(RESTORE_SCALE);
    this.root.addChild(sprite);
    this.playing.push({ sprite, kind, startedAt: now, edge: ratio });
  }

  // advance plays each sprite on, to the frame of the time, and removes the ones that are over.
  private advance(ratio: number, now: number): void {
    for (let index = this.playing.length - 1; index >= 0; index--) {
      const item = this.playing[index];
      if (item === undefined) continue;
      const clip = this.clips.clipOf(item.kind === 'slash' ? SLASH : RESTORE);
      const number = Math.floor(((now - item.startedAt) / 1000) * FRAMES_PER_SECOND);
      const texture = clip.textures[number];
      const offset = clip.offsets[number];
      if (texture === undefined || offset === undefined) {
        item.sprite.destroy();
        this.playing.splice(index, 1);
        continue;
      }
      const edge = item.kind === 'slash' ? item.edge : ratio;
      const scale = item.kind === 'restore' ? RESTORE_SCALE : 1;
      // the slash is centred on the edge of the bar, a plus rises from the top of it
      const edgeY = item.kind === 'slash' ? 2.5 : 1;
      item.sprite.texture = texture;
      item.sprite.position.set(
        this.bar.x + 1 + INNER_WIDTH * edge + offset[0] * scale, this.bar.y + edgeY + offset[1] * scale,
      );
    }
  }
}
