import { ColorMatrixFilter, type Sprite } from 'pixi.js';

// Flash whitens a sprite by an amount, from 0 for its own colours to 1 for white, with a filter on the
// sprite that is there only while the amount is not 0.
export class Flash {
  private readonly filter = new ColorMatrixFilter();
  private on = false;

  constructor(private readonly sprite: Sprite) {}

  set(amount: number): void {
    if (amount <= 0) {
      if (this.on) {
        this.sprite.filters = [];
        this.on = false;
      }
      return;
    }
    const keep = 1 - amount;
    // each colour goes to keep of itself and amount of white; the alpha stays
    this.filter.matrix = [
      keep, 0, 0, 0, amount,
      0, keep, 0, 0, amount,
      0, 0, keep, 0, amount,
      0, 0, 0, 1, 0,
    ];
    this.sprite.filters = [this.filter];
    this.on = true;
  }
}
