import { Rectangle, Texture } from 'pixi.js';
import type { WorldArt } from './worldArt.js';

// Clip is the frames of a picture of the catalog, each with where its top left corner is drawn from
// the point that the picture stands on (or is thrown from).
export interface Clip {
  readonly textures: Texture[];
  readonly offsets: Array<[number, number]>;
}

// PictureClips cuts the frames of the pictures of the catalog from their sheets, once each.
export class PictureClips {
  private readonly clips = new Map<string, Clip>();

  constructor(private readonly art: WorldArt) {}

  clipOf(id: string): Clip {
    let clip = this.clips.get(id);
    if (clip === undefined) {
      const source = this.art.texture(id).source;
      const frames = this.art.catalog.picture(id).frames ?? [];
      clip = {
        textures: frames.map(([x, y, width, height]) => new Texture({ source, frame: new Rectangle(x, y, width, height) })),
        offsets: frames.map(([, , , , dx, dy]) => [dx, dy]),
      };
      this.clips.set(id, clip);
    }
    return clip;
  }
}
