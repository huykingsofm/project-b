// Playlist hands out the songs of a playlist in a shuffled order, round after round, each round
// shuffled again: every song plays once in a round, and no song plays twice in a row, not even from
// the end of one round to the start of the next. The random numbers are given (from 0 to below 1),
// so that a test fixes the order.
export class Playlist {
  private round: string[] = [];
  private last: string | undefined;

  constructor(
    private readonly songs: readonly string[],
    private readonly random: () => number,
  ) {}

  // next is the song that plays next, or nothing for a playlist with no song.
  next(): string | undefined {
    if (this.songs.length === 0) return undefined;
    if (this.round.length === 0) this.round = this.shuffled();
    const song = this.round.shift();
    this.last = song;
    return song;
  }

  // shuffled is the songs in a new order whose first is not the song that played last.
  private shuffled(): string[] {
    const order = [...this.songs];
    for (let index = order.length - 1; index > 0; index--) {
      const other = Math.floor(this.random() * (index + 1));
      [order[index], order[other]] = [order[other] as string, order[index] as string];
    }
    if (order.length > 1 && order[0] === this.last) {
      const other = 1 + Math.floor(this.random() * (order.length - 1));
      [order[0], order[other]] = [order[other] as string, order[0] as string];
    }
    return order;
  }
}
