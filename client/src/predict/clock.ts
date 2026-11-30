// Clock is where the server is, for the zonelayer of the player: the tick it is at, as the client
// works it out from the latest frame it was told and the round trip. The server is a one-way delay
// ahead of what a frame says when the frame comes, and a command that is sent now takes effect
// another one-way delay later.
export class Clock {
  private tick = -1;
  private at = 0;

  constructor(
    private readonly tickMs: number,
    // roundTripMs is how long a message takes there and back, or 0 when it is not known yet
    private readonly roundTripMs: () => number,
  ) {}

  // roundTrip is how long a message takes there and back, in milliseconds, or 0 when it is not
  // known yet.
  roundTrip(): number {
    return this.roundTripMs();
  }

  // known says whether a frame has been told, so that the clock says anything.
  get known(): boolean {
    return this.tick >= 0;
  }

  // note takes the latest tick of the zonelayer that came, and the time it came at; an older one is
  // ignored.
  note(tick: number, at: number): void {
    if (tick > this.tick) {
      this.tick = tick;
      this.at = at;
    }
  }

  // tickAt is the tick, with a fraction, that the server is at at a time of the clock of the client.
  tickAt(now: number): number {
    return this.tick + (now - this.at + this.oneWayMs()) / this.tickMs;
  }

  // arrivalTick is the tick that a command sent at the time takes effect in: the first tick that
  // begins after it reaches the server.
  arrivalTick(now: number): number {
    return Math.floor(this.tickAt(now) + this.oneWayMs() / this.tickMs) + 1;
  }

  private oneWayMs(): number {
    return this.roundTripMs() / 2;
  }
}
