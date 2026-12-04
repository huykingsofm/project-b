import { Sprite, Texture } from 'pixi.js';
import type { Point } from '../world/geometry.js';

// Mist is wisps of mist that drift over the ground that is not seen. The wisps stand on a grid of
// the ground, one in each cell, each with a kind of picture, a place, a size, a side, a pace and a
// strength that come from the cell and nothing else, so they are the same each time and need no
// state. They are drawn into the fog, under the lifts, so they are gone where the character sees.
const CELL_UNITS = 260;

// What the kinds are: the files, how wide the picture is drawn in units (the picture holds the
// wisp in about half of its width, with an empty margin round it), how likely a cell is to take
// the kind, and how strong it is next to the others.
const KINDS = [
  { file: 'mist-streak-1', width: 560, chance: 0.2, strength: 1 },
  { file: 'mist-streak-2', width: 560, chance: 0.2, strength: 1 },
  { file: 'mist-streak-3', width: 560, chance: 0.2, strength: 1 },
  { file: 'mist-tuft-1', width: 320, chance: 0.1, strength: 1 },
  { file: 'mist-tuft-2', width: 320, chance: 0.1, strength: 1 },
  { file: 'mist-haze', width: 1000, chance: 0.2, strength: 2.5 },
] as const;

export class Mist {
  private readonly textures: (Texture | undefined)[] = [];
  private readonly pool: Sprite[] = [];

  constructor(folder = '/assets/fog/') {
    KINDS.forEach((kind, index) => {
      const image = new Image();
      image.onload = () => {
        this.textures[index] = Texture.from(image);
      };
      image.src = `${folder}${kind.file}.webp`;
    });
  }

  // show puts the wisps of the part of the ground that the screen shows, and returns the sprites
  // to draw. `from` and `to` are the corners of that part, in units; `strength` is how thick the
  // mist is, from 0 to 1; `place` turns a position of the ground into the screen; `unitsOnScreen`
  // is how many pixels of the screen a unit is, along x and along y; `now` is in milliseconds.
  show(
    from: Point, to: Point, strength: number, now: number,
    place: (ground: Point) => Point, unitsOnScreen: Point,
  ): Sprite[] {
    if (strength <= 0) return [];
    const shown: Sprite[] = [];
    const margin = 700;
    const firstX = Math.floor((from.x - margin) / CELL_UNITS);
    const lastX = Math.floor((to.x + margin) / CELL_UNITS);
    const firstY = Math.floor((from.y - margin) / CELL_UNITS);
    const lastY = Math.floor((to.y + margin) / CELL_UNITS);
    for (let cellX = firstX; cellX <= lastX; cellX++) {
      for (let cellY = firstY; cellY <= lastY; cellY++) {
        const seed = hash(cellX, cellY);
        const unit = (shift: number) => ((seed >>> shift) & 255) / 255;
        const index = kindOf(unit(0));
        const texture = this.textures[index];
        const kind = KINDS[index]!;
        if (texture === undefined) continue;
        const phase = unit(8) * Math.PI * 2;
        const pace = 0.00001 + unit(16) * 0.00002;
        const sway = 80 + unit(24) * 120;
        const width = kind.width * (0.75 + unit(4) * 0.6);
        const centre = {
          x: (cellX + 0.15 + 0.7 * unit(12)) * CELL_UNITS + Math.sin(now * pace + phase) * sway,
          y: (cellY + 0.15 + 0.7 * unit(20)) * CELL_UNITS,
        };
        const sprite = this.spriteAt(shown.length, texture);
        sprite.texture = texture;
        const at = place(centre);
        sprite.position.set(at.x, at.y);
        const flip = unit(6) < 0.5 ? -1 : 1;
        // the scale is set whole: the setter of `width` keeps the sign of the scale it finds, so a
        // negative width would flip the sprite back and forth each frame
        sprite.scale.set(
          (flip * width * unitsOnScreen.x) / texture.width,
          ((width * texture.height) / texture.width * unitsOnScreen.y) / texture.height,
        );
        sprite.alpha = Math.min(1, strength * kind.strength * (0.6 + 0.4 * unit(2)));
        shown.push(sprite);
      }
    }
    return shown;
  }

  private spriteAt(index: number, texture: Texture): Sprite {
    let sprite = this.pool[index];
    if (sprite === undefined) {
      sprite = new Sprite(texture);
      sprite.anchor.set(0.5);
      this.pool[index] = sprite;
    }
    return sprite;
  }
}

// kindOf is the kind of a cell, from a number from 0 to 1, by the chances of the kinds.
function kindOf(value: number): number {
  let sum = 0;
  for (const [index, kind] of KINDS.entries()) {
    sum += kind.chance;
    if (value < sum) return index;
  }
  return KINDS.length - 1;
}

// hash mixes the two numbers of a cell into 32 bits.
function hash(x: number, y: number): number {
  let value = Math.imul(x, 374761393) ^ Math.imul(y, 668265263);
  value = Math.imul(value ^ (value >>> 13), 1274126177);
  return (value ^ (value >>> 16)) >>> 0;
}
