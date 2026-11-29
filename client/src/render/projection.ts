// The ground is measured as the server measures it, in units (a tile is 1,024), and the view is
// tilted: a distance along y is drawn shorter than the same distance along x. This module is the
// only place that knows by how much. The server never does.

// GROUND_RATIO is how long a unit of y is on the screen, for a unit of x.
export const GROUND_RATIO = 0.625;

export interface Point {
  x: number;
  y: number;
}

export class Projection {
  constructor(
    // pixelsPerUnit is the zoom: how many pixels a unit of x is
    readonly pixelsPerUnit: number,
    readonly ratio: number = GROUND_RATIO,
  ) {}

  // toScreen is where a position of the ground is, in pixels from the origin of the ground.
  toScreen(groundX: number, groundY: number): Point {
    return { x: groundX * this.pixelsPerUnit, y: groundY * this.pixelsPerUnit * this.ratio };
  }

  // toGround is the position of the ground that a point of the screen shows.
  toGround(screenX: number, screenY: number): Point {
    return { x: screenX / this.pixelsPerUnit, y: screenY / (this.pixelsPerUnit * this.ratio) };
  }

  // radiusOnScreen is the two radii of the ellipse that a circle of the ground is on the screen.
  radiusOnScreen(groundRadius: number): Point {
    return { x: groundRadius * this.pixelsPerUnit, y: groundRadius * this.pixelsPerUnit * this.ratio };
  }
}
