import { Container, Sprite } from 'pixi.js';
import type { Atlas } from './catalog.js';
import type { Facing } from './directions.js';
import { MONSTER_SCALE, type MonsterFrame } from './monsterFrame.js';
import { columnOf, rowOf } from './monsterSheet.js';
import { outlineFilter } from './outline.js';
import type { WorldArt } from './worldArt.js';

// MonsterRig is a monster drawn from the sheet of its species: one cell for the view and the frame
// it is in.
export class MonsterRig {
  // root has its origin at the feet
  readonly root = new Container();
  readonly atlas: Atlas;
  private readonly sprite = new Sprite();
  private highlighted = false;

  constructor(private readonly art: WorldArt, private readonly atlasId: string) {
    this.atlas = art.atlas(atlasId);
    this.sprite.anchor.set(0.5, (this.atlas.baseline ?? this.atlas.cell) / this.atlas.cell);
    this.root.addChild(this.sprite);
    this.root.scale.set(MONSTER_SCALE);
  }

  // setHighlighted puts an outline round the monster, or takes it off.
  setHighlighted(on: boolean): void {
    if (on === this.highlighted) return;
    this.highlighted = on;
    this.root.filters = on ? [outlineFilter()] : [];
  }

  // show puts the monster in the facing and the frame.
  show(facing: Facing, frame: MonsterFrame): void {
    const column = columnOf(this.atlas, frame.clip, frame.index);
    this.sprite.texture = this.art.cell(this.atlasId, rowOf(this.atlas, facing.view), column);
    this.root.scale.x = facing.mirror ? -MONSTER_SCALE : MONSTER_SCALE;
  }
}
