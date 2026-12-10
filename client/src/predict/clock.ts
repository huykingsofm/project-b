// Clock is where the server is, for the zonelayer of the player: the tick it is at, as the client
// works it out from the latest frame it was told and the round trip. The server is a one-way delay
// ahead of what a frame says when the frame comes, and a command that is sent now takes effect
// another one-way delay later.
// OFFSETS_KEPT is how many of the last frames the clock of the drawn ticks is worked out from, and
// OFFSET_SLEW_MS how far that clock may move in a frame: it follows the fastest frames of the last
// seconds and never jumps.
const OFFSETS_KEPT = 40;
// OTHERS_BUFFER_TICKS is how many ticks behind the quickest frames the others are drawn: a frame
// that comes late by less than this has still come when its step is drawn.
export const OTHERS_BUFFER_TICKS = 2;
const OFFSET_SLEW_MS = 1;

export class Clock {
  private tick = -1;
  private at = 0;
  // offsets are, for the last frames, the time that each came at minus the time that its tick
  // began, in milliseconds: how late the frames of the quickest connection come; base follows the
  // least of them, slowly
  private offsets: number[] = [];
  private base: number | undefined;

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

  // reset forgets the tick: the player is in another zonelayer, which counts its own ticks, and the
  // clock waits for its first frame.
  reset(): void {
    this.tick = -1;
    this.at = 0;
    this.offsets = [];
    this.base = undefined;
  }

  // note takes the latest tick of the zonelayer that came, and the time it came at; an older one is
  // ignored.
  note(tick: number, at: number): void {
    if (tick > this.tick) {
      this.tick = tick;
      this.at = at;
      this.followOffsets(tick, at);
    }
  }

  // drawnTickAt is the tick, with a fraction, that the characters that the player does not play are
  // drawn at, at a time of the clock of the client: the one whose frame comes `bufferTicks` ticks
  // from now when the connection is at its quickest, so that a frame that comes late by less than
  // that is there when its tick is drawn, and what is drawn moves at an even pace whatever the
  // frames do. It is nothing until a frame has come.
  drawnTickAt(now: number, bufferTicks: number): number | undefined {
    if (this.base === undefined) return undefined;
    return (now - this.base) / this.tickMs - bufferTicks;
  }

  private followOffsets(tick: number, at: number): void {
    this.offsets.push(at - tick * this.tickMs);
    if (this.offsets.length > OFFSETS_KEPT) this.offsets.shift();
    const least = Math.min(...this.offsets);
    this.base = this.base === undefined
      ? least
      : this.base + Math.max(-OFFSET_SLEW_MS, Math.min(OFFSET_SLEW_MS, least - this.base));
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
