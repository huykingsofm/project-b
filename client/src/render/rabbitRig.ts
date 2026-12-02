import { Container, Sprite } from 'pixi.js';
import type { Art } from './assets.js';
import type { Facing } from './directions.js';
import { outlineFilter } from './outline.js';
import { RABBIT_BASELINE, RABBIT_CELL, rabbitColumnOf, rabbitRowOf } from './rabbitAtlas.js';
import { RABBIT_SCALE, type RabbitFrame } from './rabbitFrame.js';

// RabbitRig is a rabbit drawn from its sheet: one cell for the view and the frame it is in.
export class RabbitRig {
  // root has its origin at the feet
  readonly root = new Container();
  private readonly sprite = new Sprite();
  private highlighted = false;

  constructor(private readonly art: Art) {
    this.sprite.anchor.set(0.5, RABBIT_BASELINE / RABBIT_CELL);
    this.root.addChild(this.sprite);
    this.root.scale.set(RABBIT_SCALE);
  }

  // setHighlighted puts an outline round the rabbit, or takes it off.
  setHighlighted(on: boolean): void {
    if (on === this.highlighted) return;
    this.highlighted = on;
    this.root.filters = on ? [outlineFilter()] : [];
  }

  // show puts the rabbit in the facing and the frame.
  show(facing: Facing, frame: RabbitFrame): void {
    this.sprite.texture = this.art.rabbitCell(rabbitRowOf(facing.view), rabbitColumnOf(frame.clip, frame.index));
    this.root.scale.x = facing.mirror ? -RABBIT_SCALE : RABBIT_SCALE;
  }
}
