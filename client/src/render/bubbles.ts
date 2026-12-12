import { Container, Graphics, Text } from 'pixi.js';
import type { SoundCue } from '../audio/soundMixer.js';
import { BubbleTimeline } from './bubbleTimeline.js';
import { AUDIO_SOUNDS } from '../audio/audioCatalog.js';
import type { Speech } from '../game/speech.js';
import type { Point } from '../world/geometry.js';
import type { ZoneLayerModel } from '../world/model.js';

// The bubbles with the lines that characters say (plan/en/chat-bubbles.md): one over the head of
// each character that speaks, drawn in pixels, partly see-through, and not part of what the mouse
// picks (what is under it is still picked). Its letters come one by one, each with a short tick; it
// stays HOLD_MS after the last and goes. A line that comes while another is on makes the first show
// whole, quickly, and then writes itself.

const PAD_X = 6;
const PAD_Y = 2;
const HEAD_GAP = 4;
const BACKGROUND = { color: 0x000000, alpha: 0.65 } as const;
const FONT = {
  fontFamily: 'Liberation Sans, Arial, sans-serif', fontSize: 11, fontWeight: '700', fill: 0xffffff,
} as const;

// BubbleOptions are what the player chose and how a line is written: `write` gives the text of a
// speech in the language of the player, none for one that has no text.
export interface BubbleOptions {
  enabled: boolean;
  write(speech: Speech): string | undefined;
}

// BubbleHeads says where, in the space of the scene, the top of the head of an entity is.
interface BubbleHeads {
  topOf(id: bigint): Point | undefined;
}

// Bubble is the bubble of one character: the frame, drawn when a line begins to the size of the
// whole line, and the letters that show so far.
class Bubble {
  readonly root = new Container();
  private readonly frame = new Graphics();
  private readonly text = new Text({ text: '', style: FONT });
  private readonly timeline = new BubbleTimeline();

  constructor() {
    this.text.roundPixels = true;
    this.root.addChild(this.frame, this.text);
  }

  say(text: string, now: number): void {
    this.timeline.say(text, now);
  }

  // update moves the bubble on to the time, over the head at the point; false once it has nothing
  // left to show. blip is told when letters came that make a tick.
  update(now: number, top: Point, blip: () => void): boolean {
    this.root.position.set(Math.round(top.x), Math.round(top.y));
    const frame = this.timeline.step(now);
    if (frame.began !== undefined) this.layOut(frame.began);
    this.text.text = frame.shown;
    this.root.alpha = frame.alpha;
    if (frame.blip) blip();
    return frame.alive;
  }

  destroy(): void {
    this.root.destroy({ children: true });
  }

  // layOut sizes the frame for the whole of a line, so that it does not grow as the letters come.
  private layOut(whole: string): void {
    this.text.text = whole;
    const width = Math.ceil(this.text.width);
    const height = Math.ceil(this.text.height);
    this.text.text = '';
    const x = -Math.round(width / 2);
    const y = -(height + PAD_Y + HEAD_GAP);
    this.text.position.set(x, y);
    this.frame.clear()
      .rect(x - PAD_X, y - PAD_Y, width + PAD_X * 2, height + PAD_Y * 2)
      .fill(BACKGROUND);
  }
}

// BubbleViews are the bubbles over the characters of the zonelayer that the player sees.
export class BubbleViews {
  private readonly bubbles = new Map<bigint, Bubble>();
  private fontsReady = false;

  constructor(private readonly root: Container, private readonly heads: BubbleHeads) {
    // the pixel font is read only when it is used: the first lines wait for it, so that they are not
    // written with another font, and are not held back when the catalog has none
    const loads = [`${FONT.fontWeight} ${FONT.fontSize}px ${FONT.fontFamily}`].flatMap((font) => ['abc', 'ạ', 'ă'].map((sample) => document.fonts.load(font, sample)));
    void Promise.allSettled(loads).then(() => {
      this.fontsReady = true;
    });
  }

  // update shows the lines that were said since the last frame, moves each bubble on, and gives the
  // ticks that the letters make, heard from where the speaker stands.
  update(layer: ZoneLayerModel | undefined, now: number, options: BubbleOptions): SoundCue[] {
    if (layer === undefined || !options.enabled) {
      this.clear();
      if (layer !== undefined) layer.speech.length = 0;
      return [];
    }
    if (this.fontsReady) {
      for (const speech of layer.speech.splice(0)) this.take(layer, speech, now, options);
    }
    const cues: SoundCue[] = [];
    for (const [id, bubble] of this.bubbles) {
      const entity = layer.entities.get(id);
      const top = entity === undefined ? undefined : this.heads.topOf(id);
      const shown = entity !== undefined && top !== undefined && bubble.update(now, top, () => {
        cues.push({
          soundId: AUDIO_SOUNDS.bubble, at: { x: entity.x, y: entity.y }, own: id === layer.viewerEntityId,
        });
      });
      if (!shown) {
        bubble.destroy();
        this.bubbles.delete(id);
      }
    }
    return cues;
  }

  // clear takes every bubble away.
  clear(): void {
    for (const bubble of this.bubbles.values()) bubble.destroy();
    this.bubbles.clear();
  }

  private take(layer: ZoneLayerModel, speech: Speech, now: number, options: BubbleOptions): void {
    if (!layer.entities.has(speech.entityId)) return;
    const text = options.write(speech);
    if (text === undefined || text === '') return;
    let bubble = this.bubbles.get(speech.entityId);
    if (bubble === undefined) {
      bubble = new Bubble();
      this.root.addChild(bubble.root);
      this.bubbles.set(speech.entityId, bubble);
    }
    bubble.say(text, now);
  }
}
