// ArrivalBias is how many ticks the server has taken a command later (or sooner) than the client
// worked out that it would, on the average of the last few commands: a consistent mistake of the
// clock, which a command that was taken later or sooner shows. The next command is worked out with it
// added, so that the mistake goes away.
export class ArrivalBias {
  private readonly errors: number[] = [];

  // kept is how many of the last commands the average is of
  constructor(private readonly kept: number) {}

  // note takes the difference, in ticks, between the tick that the server said a command took
  // effect in and the tick that was worked out without the bias. `limit` is how far a difference may
  // be taken for, so that one command that went wrong does not move the average much.
  note(ticks: number, limit: number): void {
    this.errors.push(Math.max(-limit, Math.min(limit, ticks)));
    if (this.errors.length > this.kept) this.errors.shift();
  }

  // ticks is the average, or 0 when no command has been told of yet.
  get ticks(): number {
    if (this.errors.length === 0) return 0;
    return this.errors.reduce((sum, error) => sum + error, 0) / this.errors.length;
  }
}
