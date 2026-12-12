import { moveTo, MOVE_TO_KIND, STAND_KIND, type CommandSender } from '../game/commands.js';
import type { Point } from '../world/geometry.js';
import { moveRefusedBy } from '../skills/activities.js';
import type { Entity } from '../world/model.js';
import type { Refusals } from './casting.js';
import { Route } from './route.js';
import { Walking } from './walking.js';

// Pather works out the points of a way for a body of the radius from a position to a point.
export interface Pather {
  path(from: Point, to: Point, radius: number): Point[];
}

// Forecast is what the mover needs of the prediction of what the player did: where the character
// will be when a command that is sent now reaches the server, which is where its way is worked out
// from, and a way to say that a command was sent, so that it is predicted.
export interface Forecast {
  startOfNext(now: number): Point | undefined;
  sent(kind: string, command: unknown, seq: number, now: number): void;
}

// Mover sends the character to a place and keeps it on its way there: it works out the way, sends
// it, has the prediction work out what the move does, and sends the character again from where the
// server last said it was when it stops before it gets there. A walk that an activity of the
// character refuses (a rooted one) is not sent, and the player is told.
export class Mover {
  private readonly walking: Walking;
  private readonly route = new Route();
  // lastMoveSeq is the number of the last way that was sent
  private lastMoveSeq = 0;

  constructor(
    private readonly sender: CommandSender,
    private readonly pather: Pather,
    tickMs: number,
    private readonly forecast?: Forecast,
    private readonly refusals?: Refusals,
  ) {
    this.walking = new Walking(tickMs);
  }

  // goTo works out the way to a point and sends it, and notes where it ends: the point itself, or
  // the place nearest to it that the character can reach. A point with no way to it sends nothing.
  // When showRoute is true the way is kept to be shown (routeAhead); any other order drops it.
  goTo(self: Entity, to: Point, now: number, showRoute = false): void {
    if (self.dead) {
      this.forget();
      return;
    }
    const refusedBy = moveRefusedBy(self.activities);
    if (refusedBy !== 0) {
      this.forget();
      this.refusals?.refused(refusedBy);
      return;
    }
    const points = this.pather.path(this.forecast?.startOfNext(now) ?? self, to, self.radius);
    const destination = points[points.length - 1];
    if (destination === undefined) {
      this.walking.end();
      this.route.clear();
      return;
    }
    this.sendMove(points, now);
    this.walking.begin(destination, now);
    if (showRoute) this.route.begin(points);
    else this.route.clear();
  }

  // onItsWay says whether the character is on a way that was sent: it has not arrived at the end of it,
  // nor been given up on.
  get onItsWay(): boolean {
    return this.walking.active;
  }

  // routeAhead is what is left of the way that was kept to be shown, from where the character is, and
  // none once the character is not on its way any more.
  routeAhead(at: Point): Point[] {
    return this.walking.active ? this.route.remaining(at) : [];
  }

  // keepOn sends the character again to its destination when it has stopped on the way to it, from
  // where the server last said it was.
  keepOn(self: Entity, now: number): void {
    if (self.dead) {
      this.forget();
      return;
    }
    if (moveRefusedBy(self.activities) !== 0) {
      this.forget();
      return;
    }
    const destination = this.walking.update(self, now);
    if (destination === undefined) return;
    const points = this.pather.path(this.forecast?.startOfNext(now) ?? self, destination, self.radius);
    if (points.length === 0) return;
    this.sendMove(points, now);
    if (this.route.remaining(self).length > 0) this.route.begin(points);
  }

  // stopped says that another order, which has the number seq, replaced the move: the character is
  // not on its way any more.
  stopped(seq: number, now: number): void {
    this.forecast?.sent(STAND_KIND, {}, seq, now);
    this.walking.end();
    this.route.clear();
  }

  // refused says that the server refused the command with the number seq: when it is the last way
  // that was sent, the character is not on its way any more.
  refused(seq: number): void {
    if (seq === this.lastMoveSeq) this.forget();
  }

  // forget drops the destination: the character is not kept on its way there any more.
  forget(): void {
    this.walking.end();
    this.route.clear();
  }

  private sendMove(points: Point[], now: number): void {
    const seq = this.sender.send(moveTo(points));
    this.lastMoveSeq = seq;
    this.forecast?.sent(MOVE_TO_KIND, { points }, seq, now);
  }
}
