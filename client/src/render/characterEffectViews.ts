import { Container, Rectangle, Sprite, Texture } from 'pixi.js';
import type { SoundCue } from '../audio/soundMixer.js';
import { EFFECT_LOOKS, type ShownEffectKind } from '../game/characterEffect.js';
import type { Point } from '../world/geometry.js';
import type { ZoneLayerModel } from '../world/model.js';
import type { WorldArt } from './worldArt.js';

// The effects that characters show at their feet (plan/en/character-effects.md): a strip of frames
// drawn once, from the foot of the character, which it follows while it plays; each has its sound,
// heard from where the character stands.

// EffectFeet says where, in the space of the scene, the foot of an entity is.
export interface EffectFeet {
  footOf(id: bigint): Point | undefined;
}

interface PlayingEffect {
  entityId: bigint;
  sprite: Sprite;
  frames: Texture[];
  offsets: Array<[number, number]>;
  framesPerSecond: number;
  startedAt: number;
}

// CharacterEffectViews draw the effects of the characters of the zonelayer that the player sees.
export class CharacterEffectViews {
  private readonly playing: PlayingEffect[] = [];
  private readonly frames = new Map<string, Texture[]>();

  constructor(
    private readonly root: Container, private readonly art: WorldArt, private readonly feet: EffectFeet,
  ) {}

  // update starts the effects that were shown since the last frame, moves each on, and gives the
  // sounds of the ones that start and the kinds of the ones of the viewer's own character (the book
  // shows them on the character that sits in it).
  update(layer: ZoneLayerModel | undefined, now: number): { cues: SoundCue[]; own: ShownEffectKind[] } {
    const cues: SoundCue[] = [];
    const own: ShownEffectKind[] = [];
    if (layer === undefined) {
      this.clear();
      return { cues, own };
    }
    for (const shown of layer.effects.splice(0)) {
      const entity = layer.entities.get(shown.entityId);
      if (entity === undefined) continue;
      const look = EFFECT_LOOKS[shown.kind];
      if (shown.entityId === layer.viewerEntityId) own.push(shown.kind);
      const frames = this.framesOf(look.art);
      const sprite = new Sprite(frames[0]);
      sprite.eventMode = 'none';
      this.root.addChild(sprite);
      this.playing.push({
        entityId: shown.entityId, sprite, frames, offsets: this.offsetsOf(look.art),
        framesPerSecond: look.framesPerSecond, startedAt: now,
      });
      cues.push({
        soundId: look.soundId, at: { x: entity.x, y: entity.y }, own: shown.entityId === layer.viewerEntityId,
      });
    }
    for (const effect of [...this.playing]) {
      const frame = Math.floor(((now - effect.startedAt) / 1000) * effect.framesPerSecond);
      const foot = layer.entities.has(effect.entityId) ? this.feet.footOf(effect.entityId) : undefined;
      const texture = effect.frames[frame];
      const offset = effect.offsets[frame];
      if (texture === undefined || offset === undefined || foot === undefined) {
        effect.sprite.destroy();
        this.playing.splice(this.playing.indexOf(effect), 1);
        continue;
      }
      effect.sprite.texture = texture;
      effect.sprite.position.set(Math.round(foot.x + offset[0]), Math.round(foot.y + offset[1]));
    }
    return { cues, own };
  }

  clear(): void {
    for (const effect of this.playing.splice(0)) effect.sprite.destroy();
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

  // offsetsOf is where the top left corner of each frame is drawn from the foot.
  private offsetsOf(art: string): Array<[number, number]> {
    return (this.art.catalog.picture(art).frames ?? []).map(([, , , , dx, dy]) => [dx, dy]);
  }
}
