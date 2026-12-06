import type { Container } from 'pixi.js';
import { ACTIVITY_KINDS } from '../skills/activities.js';
import { lookOfSkill } from '../skills/index.js';
import type { LookFrame } from '../skills/look.js';
import type { ZoneLayerModel } from '../world/model.js';
import { PixiLookCanvas } from './lookCanvas.js';
import type { Placer } from './placer.js';
import type { Projection } from './projection.js';
import type { WorldArt } from './worldArt.js';

// ActivityViews draw what the skills do in the zonelayer: the activities of the characters and the
// things that the skills put in the world. It keeps no kind of its own: it finds the look of the
// skill of each (skills/), and has it draw on a canvas, each frame, from the detail that is the
// latest in the model.
export class ActivityViews {
  private readonly canvas: PixiLookCanvas;

  constructor(
    // things are sorted by how low they stand on the screen, with the characters
    things: Container,
    // marks lie on the ground, under the things
    marks: Container,
    art: WorldArt,
    private readonly placer: Placer,
    private readonly projection: Projection,
    // numbers are the public numbers of the configuration, which the looks read
    private readonly numbers: ReadonlyMap<string, number>,
  ) {
    this.canvas = new PixiLookCanvas(things, marks, art, projection);
  }

  // show draws what the skills do in the zonelayer at the time.
  show(layer: ZoneLayerModel, now: number): void {
    const frame: LookFrame = { canvas: this.canvas, numbers: this.numbers, now };
    for (const entity of layer.entities.values()) {
      const drawnAt = (): { x: number; y: number } => {
        const screen = this.placer.screenOf(entity, entity.id === layer.viewerEntityId, now);
        return this.projection.toGround(screen.x, screen.y);
      };
      for (const activity of entity.activities ?? []) {
        const look = lookOfSkill(ACTIVITY_KINDS.get(activity.kind)?.skillId ?? 0)?.activity;
        if (look === undefined) continue;
        look(frame, `activity:${entity.id}:${activity.number}:${activity.predictedSeq}`, entity, drawnAt(), activity);
      }
      const skillEntity = entity.skillEntity;
      const look = skillEntity === undefined ? undefined : lookOfSkill(skillEntity.skillId)?.entity;
      if (look !== undefined) look(frame, `entity:${entity.id}`, entity, drawnAt());
    }
    this.canvas.endFrame();
  }

  // clear forgets every view, when the things that they were put in are made again.
  clear(): void {
    this.canvas.clear();
  }
}
