import { Container, Sprite } from 'pixi.js';
import type { Entity, ZoneLayerModel, ZoneModel } from '../world/model.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// Ground makes the ground of a zone, from the layers of tiles that the world tells, and the static
// entities that stand on it: a tree, a rock, a house. One that characters walk over (a bridge) is
// part of the ground; any other is sorted with the characters by its foot, so it goes in the
// container that they are in.
export class Ground {
  readonly root = new Container();
  private zone: ZoneModel | undefined;
  private staticsMade = -1;
  // statics holds the pictures of the static entities that characters walk over, and sorted the
  // others, which are in `things` with the characters
  private readonly statics = new Container();
  private sorted: Sprite[] = [];

  constructor(
    private readonly art: WorldArt,
    private readonly projection: Projection,
    // things is where what is sorted with the characters is put
    private readonly things: Container,
  ) {
    this.root.addChild(this.statics);
  }

  // use makes the ground of the zone, and says whether it had to: the same zone is made once. The
  // zone is the one with the number, counted from 1.
  use(zone: ZoneModel, zoneNumber: number): boolean {
    if (this.zone === zone) return false;
    this.zone = zone;
    for (const child of this.root.removeChildren()) {
      if (child !== this.statics) child.destroy({ children: true });
    }
    for (const child of this.statics.removeChildren()) child.destroy();
    for (const child of this.things.removeChildren()) child.destroy({ children: true });
    this.sorted = [];
    this.staticsMade = -1;
    const ratio = this.projection.ratio;
    for (const layer of this.art.layersOf(zoneNumber)) {
      const size = this.art.tileSize(layer.tileset);
      for (const [x, y, index] of layer.cells) {
        const tile = new Sprite(this.art.tile(layer.tileset, index));
        const at = this.projection.toScreen(x * size, y * size);
        tile.position.set(at.x, at.y);
        tile.scale.set(1, ratio);
        tile.cullable = true;
        this.root.addChild(tile);
      }
    }
    this.root.addChild(this.statics);
    return true;
  }

  // showStatics draws the static entities of the zonelayer again when they changed: they come, go
  // and move seldom, so the sprites are made again from the entities, and not each frame.
  showStatics(layer: ZoneLayerModel): void {
    if (this.staticsMade === layer.staticsVersion) return;
    this.staticsMade = layer.staticsVersion;
    for (const child of this.statics.removeChildren()) child.destroy();
    for (const picture of this.sorted) picture.destroy();
    this.sorted = [];
    for (const entity of layer.entities.values()) this.showStatic(entity);
  }

  private showStatic(entity: Entity): void {
    const detail = entity.static;
    const type = detail === undefined ? undefined : this.art.type(detail.typeId);
    const art = type?.sprite === undefined ? undefined : this.art.sprite(type.sprite);
    if (detail === undefined || type === undefined || art === undefined) return;
    const picture = new Sprite(art.texture);
    picture.anchor.set(art.anchorX / art.texture.width, art.anchorY / art.texture.height);
    picture.scale.set(detail.scale);
    // the foot of the picture is where the type says, at the scale it is drawn
    const at = this.projection.toScreen(
      entity.x + type.footX * detail.scale,
      entity.y + type.footY * detail.scale,
    );
    picture.position.set(at.x, at.y);
    picture.cullable = true;
    if (type.ground) {
      this.statics.addChild(picture);
    } else {
      picture.zIndex = at.y;
      this.things.addChild(picture);
      this.sorted.push(picture);
    }
  }
}
