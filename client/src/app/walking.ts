import type { Position } from '../game/combat.js';
import type { Entity } from '../world/model.js';

// How long a character that is walking may be quiet before it is taken to have stopped, in ticks
// of the server, and how many times in a row it is sent again to the same place.
const QUIET_TICKS = 4;
const MAX_RESENDS = 6;

// How many of the last delays of the server to the first step are kept: the longest of them is
// what the connection may take.
const DELAYS_KEPT = 4;

// Course is where the character was told to go and what is known of how it goes there.
interface Course {
  destination: Position;
  // when the way was last sent
  sentAt: number;
  // whether the server has told a step since it was sent
  stepSeen: boolean;
  resends: number;
  // where the character stood the last time it was sent again
  stoppedAt?: Position;
}

// Walking is the character on its way to a place that the client sent it to. The server tells a
// step in every tick until the character is at the end of its way, so a character that is not at
// the destination and has been quiet longer than the connection may take has been stopped (by a
// wall that the way did not foresee, say): the client works out the way again from where it was
// told the character stopped. A character that is at the destination has finished, and what the
// server says after that is quiet by design.
export class Walking {
  private course: Course | undefined;
  private readonly delays: number[] = [];

  constructor(private readonly tickMs: number) {}

  // active says whether the character is on its way to a place.
  get active(): boolean {
    return this.course !== undefined;
  }

  // begin records that the way to the destination was sent at the time.
  begin(destination: Position, now: number): void {
    this.course = { destination, sentAt: now, stepSeen: false, resends: 0 };
  }

  // end forgets the course: the character was given another order.
  end(): void {
    this.course = undefined;
  }

  // update says where to send the character again when it has stopped before its destination, or
  // nothing: it is on its way, it has arrived, or it has not moved since the last time and the
  // course is given up.
  update(self: Entity, now: number): Position | undefined {
    const course = this.course;
    if (course === undefined) return undefined;
    if (self.dead || (self.x === course.destination.x && self.y === course.destination.y)) {
      this.course = undefined;
      return undefined;
    }
    const stepAt = self.motion !== undefined && self.motion.startedAt >= course.sentAt ? self.motion.startedAt : undefined;
    if (stepAt !== undefined && !course.stepSeen) {
      course.stepSeen = true;
      this.keepDelay(stepAt - course.sentAt - this.tickMs);
    }
    if (now - (stepAt ?? course.sentAt) < this.waitAfterQuiet(course)) return undefined;
    const stoppedAt = course.stoppedAt;
    if (
      course.resends >= MAX_RESENDS ||
      (stoppedAt !== undefined && stoppedAt.x === self.x && stoppedAt.y === self.y)
    ) {
      this.course = undefined;
      return undefined;
    }
    course.stoppedAt = { x: self.x, y: self.y };
    course.resends++;
    course.sentAt = now;
    course.stepSeen = false;
    return course.destination;
  }

  // waitAfterQuiet is how long the character may be quiet before the course is dealt with again: the
  // answer to a way that was just sent again takes a round trip to come, so a course that waits for
  // it waits twice as long as one that is on its way.
  private waitAfterQuiet(course: Course): number {
    return course.resends > 0 && !course.stepSeen ? 2 * this.quietLimit() : this.quietLimit();
  }

  // quietLimit is how long the character may be quiet: some ticks of the server and the longest
  // time that the server took to answer lately.
  private quietLimit(): number {
    return QUIET_TICKS * this.tickMs + Math.max(0, ...this.delays);
  }

  private keepDelay(ms: number): void {
    this.delays.push(Math.max(0, ms));
    if (this.delays.length > DELAYS_KEPT) this.delays.shift();
  }
}
