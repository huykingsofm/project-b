import { Container, Sprite } from 'pixi.js';
import type { Atlas } from './catalog.js';
import type { Facing } from './directions.js';
import { headHeightOf, scaleOf, type MonsterFrame } from './monsterFrame.js';
import { columnOf, FACINGS_DRAWN, rowOfFacing } from './monsterSheet.js';
import { Flash } from './flash.js';
import { outlineFilter } from './outline.js';
import type { WorldArt } from './worldArt.js';

// MonsterRig is a monster drawn from the sheet of its species: one cell for the view and the frame
// it is in.
export class MonsterRig {
  // root has its origin at the feet
  readonly root = new Container();
  readonly atlas: Atlas;
  private readonly sprite = new Sprite();
  private readonly flash = new Flash(this.sprite);
  private highlighted = false;

  constructor(private readonly art: WorldArt, private readonly atlasId: string) {
    this.atlas = art.atlas(atlasId);
    this.sprite.anchor.set(0.5, (this.atlas.baseline ?? this.atlas.cell) / this.atlas.cell);
    this.root.addChild(this.sprite);
    this.root.scale.set(scaleOf(this.atlas));
  }

  // headHeight is how high the head is over the feet, or nothing when the sheet does not say.
  get headHeight(): number | undefined {
    return headHeightOf(this.atlas);
  }

  // setHighlighted puts an outline round the monster, or takes it off.
  setHighlighted(on: boolean): void {
    if (on === this.highlighted) return;
    this.highlighted = on;
    this.root.filters = on ? [outlineFilter()] : [];
  }

  // setStruck whitens the monster by an amount, from 0 to 1, and moves it by a few pixels from where it stands.
  setStruck(flash: number, dx: number, dy: number): void {
    this.flash.set(flash);
    this.root.position.set(dx, dy);
  }

  // show puts the monster in the facing, of the index given, and the frame.
  show(heading: number, facing: Facing, frame: MonsterFrame): void {
    const column = columnOf(this.atlas, frame.clip, frame.index);
    this.sprite.texture = this.art.cell(this.atlasId, rowOfFacing(this.atlas, heading, facing.view), column);
    const scale = scaleOf(this.atlas);
    this.root.scale.x = facing.mirror && this.atlas.facings !== FACINGS_DRAWN ? -scale : scale;
  }
}
