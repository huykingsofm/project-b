import type { Point } from '../world/geometry.js';
import type { Entity, Flight, ShownActivity } from '../world/model.js';

// How a skill is drawn: the look in the file of each skill says what to draw of its
// activities and its entities at each frame, from the detail that is the latest in the
// model, with the tools of a LookCanvas. The skill knows nothing of the screen: the canvas puts what
// it is asked on the ground, in units, and takes away what a frame did not ask for again.

// Paint is how a shape on the ground is filled and outlined.
export interface Paint {
  fill: number;
  fillAlpha: number;
  edge?: number;
  edgeAlpha?: number;
}

// ClipPlacement is how the frames of a picture are put: from the point that they stand on, looped or
// played once at framesPerSecond from the frame `fromFrame`, sorted with the things a little behind
// or in front of the point, scaled for a cell of cellPixels to be widthUnits wide, or laid from the
// point toward `along.to`, up being the way, stretched for its lengthPixels to reach it.
export interface ClipPlacement {
  loops: boolean;
  framesPerSecond: number;
  fromFrame?: number;
  depth?: 'behind' | 'front';
  width?: { units: number; cellPixels: number };
  along?: { to: Point; lengthPixels: number };
}

// LookCanvas is what a look draws with. Each shape is named by a key that the look makes unique
// (the entity, the activity, a part of it): a shape drawn again under the same key is the same one.
export interface LookCanvas {
  // clip draws the frame of a picture that is shown `elapsedMilliseconds` after it started, and says
  // whether it is still playing (false once a clip that does not loop is over)
  clip(key: string, art: string, at: Point, elapsedMilliseconds: number, placement: ClipPlacement): boolean;
  // ellipse draws a circle of the radius on the ground, under the things
  circle(key: string, at: Point, radiusUnits: number, paint: Paint): void;
  // band draws a band from a point to another, radiusUnits wide on each side, round at its ends
  band(key: string, from: Point, to: Point, radiusUnits: number, paint: Paint): void;
}

// LookFrame is a frame that a look draws in: the canvas, the public numbers of the configuration
// (the same for everyone), and the time, in milliseconds of the clock of the client.
export interface LookFrame {
  canvas: LookCanvas;
  numbers: ReadonlyMap<string, number>;
  now: number;
}

// ActivityLook draws an activity of a character, which stands where it is drawn (`casterAt`).
export type ActivityLook = (
  frame: LookFrame, key: string, caster: Entity, casterAt: Point, activity: ShownActivity,
) => void;

// EntityLook draws a thing of the skill in the world, where it is drawn (`at`).
export type EntityLook = (frame: LookFrame, key: string, entity: Entity, at: Point) => void;

// FlightLook is how a thing of the skill that flies is drawn by the views of flights, which keep its
// tail going out after it is gone: its picture, played at framesPerSecond as it flies, lifted
// liftPixels over the ground, and the flight of the thing.
export interface FlightLook {
  art: string;
  framesPerSecond: number;
  liftPixels: number;
  // where the art comes in, from the origin of the flight, and how long its body is, in units
  entryUnits: number;
  bodyUnits: number;
  flightOf(entity: Entity): Flight | undefined;
}

// SkillLook is the look of a skill: what it draws of each, none for what it does not draw.
export interface SkillLook {
  activity?: ActivityLook;
  entity?: EntityLook;
  flight?: FlightLook;
}
