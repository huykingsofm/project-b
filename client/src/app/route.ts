import type { Point } from '../world/geometry.js';

// How many points ahead of the one it has passed the route looks at to find where the character is
// on it: a character goes through its points in order, so it is never far from the next few.
const LOOK_AHEAD = 8;

// Route is the way that the character was sent along, kept to be shown: the points that were sent,
// and how far along them the character is, which only goes forward. What is left of it is what the
// minimap draws.
export class Route {
  private points: readonly Point[] = [];
  private passed = 0;

  // begin takes the points of a way that was sent: the character is at the start of it.
  begin(points: readonly Point[]): void {
    this.points = points;
    this.passed = 0;
  }

  // clear forgets the route.
  clear(): void {
    this.points = [];
    this.passed = 0;
  }

  // remaining is what is left of the route from where the character is: the points it has not
  // passed, the last of which is where it ends. It is none when there is no route. `at` is where the
  // character is, and the first point of the result is not it: the caller draws from there.
  remaining(at: Point): Point[] {
    if (this.points.length === 0) return [];
    let nearest = this.passed;
    let best = Number.POSITIVE_INFINITY;
    const last = Math.min(this.points.length - 1, this.passed + LOOK_AHEAD);
    for (let i = this.passed; i <= last; i++) {
      const point = this.points[i] as Point;
      const distance = Math.hypot(point.x - at.x, point.y - at.y);
      if (distance < best) {
        best = distance;
        nearest = i;
      }
    }
    // a point that the character is on is passed
    this.passed = Math.min(nearest + (best === 0 ? 1 : 0), this.points.length - 1);
    return best === 0 ? this.points.slice(nearest + 1) : this.points.slice(nearest);
  }
}
