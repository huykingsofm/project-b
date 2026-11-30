import { Container, Sprite } from 'pixi.js';
import type { ZoneModel } from '../world/model.js';
import type { MapArt } from './mapArt.js';
import type { Projection } from './projection.js';

// Ground makes the ground of a zone: the tiles of each layer, and the props. A prop that characters
// walk over (a bridge) is part of the ground; any other is sorted with the characters by the foot of
// it, so it goes in the container that they are in.
export class Ground {
  readonly root = new Container();
  private zone: ZoneModel | undefined;

  constructor(
    private readonly mapArt: MapArt,
    private readonly projection: Projection,
    // things is where what is sorted with the characters is put
    private readonly things: Container,
  ) {}

  // use makes the ground of the zone, and says whether it had to: the same zone is made once.
  use(zone: ZoneModel): boolean {
    if (this.zone === zone) return false;
    this.zone = zone;
    for (const child of this.root.removeChildren()) child.destroy();
    for (const child of this.things.removeChildren()) child.destroy({ children: true });
    const map = this.mapArt.document;
    const ratio = this.projection.ratio;
    for (const layer of map.layers) {
      for (let ty = 0; ty < layer.length; ty++) {
        const row = layer[ty] ?? [];
        for (let tx = 0; tx < row.length; tx++) {
          const index = row[tx] ?? -1;
          if (index < 0) continue;
          const tile = new Sprite(this.mapArt.tile(index));
          const at = this.projection.toScreen(tx * map.tileSize, ty * map.tileSize);
          tile.position.set(at.x, at.y);
          tile.scale.set(1, ratio);
          tile.cullable = true;
          this.root.addChild(tile);
        }
      }
    }
    for (const [name, x, y, scale, anchorX, anchorY, behind] of map.objects) {
      const prop = new Sprite(this.mapArt.prop(name));
      const art = map.props[name];
      if (art === undefined) continue;
      prop.anchor.set(anchorX / art.width, anchorY / art.height);
      prop.scale.set(scale);
      const at = this.projection.toScreen(x, y);
      prop.position.set(at.x, at.y);
      prop.cullable = true;
      if (behind === 1) {
        this.root.addChild(prop);
      } else {
        prop.zIndex = at.y;
        this.things.addChild(prop);
      }
    }
    return true;
  }
}
