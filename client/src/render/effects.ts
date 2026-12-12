import { Container, Graphics, Sprite, Text, type Texture } from 'pixi.js';
import { wholePoints } from '../ui/points.js';
import type { HitWeight } from './hitFeel.js';
import type { PictureClips } from './pictureClips.js';

const EFFECT_MS = 460;
const HIT_FRAMES_PER_SECOND = 30;
// HIT_HEIGHT is how high over the feet of a target the middle of the picture of a hit is, in pixels
const HIT_HEIGHT = 34;
const FLOATER_MS = 900;
// the mark of a move: four arrows, one at each side of the point, that point at it and close in on it,
// from MARK_FAR to MARK_NEAR pixels in MARK_MS, as strong all the time, and go. An arrow is MARK_LENGTH
// long and MARK_WIDTH wide at its back, which is hollowed; it shrinks to MARK_SHRINK of that as it closes in.
const MARK_MS = 440;
const MARK_FAR = 25;
const MARK_NEAR = 7;
const MARK_LENGTH = 11;
const MARK_WIDTH = 6.2;
const MARK_SHRINK = 0.75;
const MARK_ARROWS = 4;
const MARK_COLOR = 0x4ce45c;
const MARK_EDGE_COLOR = 0xbeffc8;

interface Timed {
  display: Sprite | Text;
  born: number;
  // frames are the pictures of a sprite that plays, one every 1/HIT_FRAMES_PER_SECOND of a second
  frames?: readonly Texture[];
}

interface Mark {
  display: Graphics;
  born: number;
}

// Effects are what shows for a moment on the screen: the effect of a blow that hit, the
// damage over the head of a character, and the mark of a move. Each has a time of its own and goes when it is over.
export class Effects {
  readonly root = new Container();
  private readonly timed: Timed[] = [];
  private readonly marks: Mark[] = [];

  constructor(private readonly clips: PictureClips) {}

  // isFresh says whether something that happened at a time is recent enough to be shown.
  isFresh(at: number, now: number): boolean {
    return now - at < EFFECT_MS;
  }

  // hit shows the effect of a blow that hit, on the body of the target at a point of the screen: the
  // picture of its weight, drawn in the colour of the skill.
  hit(x: number, y: number, weight: HitWeight, tint: number, now: number): void {
    const clip = this.clips.clipOf(`effect/hit/${weight}`);
    const offset = clip.offsets[0];
    const first = clip.textures[0];
    if (offset === undefined || first === undefined) return;
    const effect = new Sprite(first);
    effect.tint = tint;
    effect.position.set(x + offset[0], y - HIT_HEIGHT + offset[1]);
    this.root.addChild(effect);
    this.timed.push({ display: effect, born: now, frames: clip.textures });
  }

  // damage shows what the health of a character went up or down by, over its head.
  damage(x: number, y: number, change: number, now: number): void {
    const text = new Text({
      text: change > 0 ? `+${wholePoints(change)}` : `${wholePoints(change)}`,
      style: { fontSize: 16, fontWeight: 'bold', fill: change > 0 ? 0x9bf0a8 : 0xff8a7a, stroke: { color: 0x000000, width: 3 } },
    });
    text.anchor.set(0.5);
    text.position.set(x, y - 70);
    this.root.addChild(text);
    this.timed.push({ display: text, born: now });
  }

  // moveMark shows where a move was told to go, at a point of the screen: four arrows that close in on it.
  moveMark(x: number, y: number, now: number): void {
    const display = new Graphics();
    display.position.set(x, y);
    this.root.addChild(display);
    this.marks.push({ display, born: now });
    this.animateMarks(now);
  }

  // animate moves the effects and the damage on, and removes the ones that are over.
  animate(now: number): void {
    this.animateMarks(now);
    for (let i = this.timed.length - 1; i >= 0; i--) {
      const item = this.timed[i];
      if (item === undefined) continue;
      const age = now - item.born;
      if (item.display instanceof Sprite) {
        const texture = item.frames?.[Math.floor((age / 1000) * HIT_FRAMES_PER_SECOND)];
        if (texture === undefined) {
          item.display.destroy();
          this.timed.splice(i, 1);
          continue;
        }
        item.display.texture = texture;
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

  // animateMarks draws each mark of a move as it is at the time, and removes the ones that are over.
  private animateMarks(now: number): void {
    for (let i = this.marks.length - 1; i >= 0; i--) {
      const mark = this.marks[i];
      if (mark === undefined) continue;
      const progress = (now - mark.born) / MARK_MS;
      if (progress >= 1) {
        mark.display.destroy();
        this.marks.splice(i, 1);
        continue;
      }
      // the arrows go in quick at first and slow down as they come to the point
      const eased = 1 - (1 - Math.max(0, progress)) ** 2.2;
      const distance = MARK_FAR + (MARK_NEAR - MARK_FAR) * eased;
      const size = 1 - (1 - MARK_SHRINK) * eased;
      const drawing = mark.display.clear();
      // a glow under, then the arrows
      for (const [grow, alpha] of [[1.4, 0.28], [1, 1]] as const) {
        for (let arrow = 0; arrow < MARK_ARROWS; arrow++) {
          this.arrow(drawing, (arrow * Math.PI * 2) / MARK_ARROWS, distance, size * grow);
        }
        drawing.fill({ color: MARK_COLOR, alpha });
        if (grow === 1) drawing.stroke({ color: MARK_EDGE_COLOR, alpha: 0.9, width: 1, join: 'round' });
      }
    }
  }

  // arrow adds an arrow to the path: its tip is `distance` from the point, on the side of `angle`, and
  // it points at the point; its back is hollowed by two curves.
  private arrow(drawing: Graphics, angle: number, distance: number, size: number): void {
    const length = MARK_LENGTH * size;
    const width = MARK_WIDTH * size;
    const cos = Math.cos(angle);
    const sin = Math.sin(angle);
    // a place `along` out from the tip and `across` to the side
    const at = (along: number, across: number): [number, number] => [
      cos * (distance + along) - sin * across,
      sin * (distance + along) + cos * across,
    ];
    const [tipX, tipY] = at(0, 0);
    const [leftX, leftY] = at(length, -width);
    const [rightX, rightY] = at(length, width);
    const [notchX, notchY] = at(length * 0.5, 0);
    const [leftControlX, leftControlY] = at(length * 0.85, -width * 0.15);
    const [rightControlX, rightControlY] = at(length * 0.85, width * 0.15);
    drawing
      .moveTo(tipX, tipY)
      .lineTo(leftX, leftY)
      .quadraticCurveTo(leftControlX, leftControlY, notchX, notchY)
      .quadraticCurveTo(rightControlX, rightControlY, rightX, rightY)
      .closePath();
  }
}
