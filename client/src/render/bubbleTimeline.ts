// The time of a bubble (plan/en/chat-bubbles.md), apart from how it is drawn: a line comes letter by
// letter, stays HOLD_MS after its last letter and fades in the last FADE_MS of it. A line that comes
// while another is on makes the first show whole, in at most FINISH_MS, and then writes itself; lines
// that come in a burst wait, QUEUE_LINES of them at most, the oldest dropped.

// LETTER_MS is how long each letter takes to come, and FINISH_MS the most that the rest of a line takes
// to show when another comes after it.
export const LETTER_MS = 30;
export const FINISH_MS = 200;
// HOLD_MS is how long a bubble stays after its last letter, FADE_MS the part of it that it fades in.
export const HOLD_MS = 5_000;
export const FADE_MS = 500;
// QUEUE_LINES is how many lines wait for the one that is on; the oldest is dropped for a new one.
export const QUEUE_LINES = 3;
// BLIP_GAP_MS is the least time between two ticks of the letters of one bubble.
export const BLIP_GAP_MS = 60;

// BubbleFrame is what a bubble shows at a time: `began` is the whole text of a line that started
// since the last step (the frame around it is made for it), `shown` the letters that show, `alpha`
// how much of it is seen, and `blip` whether letters came that make a tick. `alive` is false once
// the bubble has nothing left to show.
export interface BubbleFrame {
  began: string | undefined;
  shown: string;
  alpha: number;
  blip: boolean;
  alive: boolean;
}

interface LineOn {
  letters: readonly string[];
  startedAt: number;
  // finishing is set when another line came: the letters left show quickly from then
  finishing: { at: number; shown: number } | undefined;
  // doneAt is when the last letter showed, none while it writes
  doneAt: number | undefined;
}

export class BubbleTimeline {
  private line: LineOn | undefined;
  private readonly waiting: string[] = [];
  private shownLetters = 0;
  private blipAt = -Infinity;
  private began: string | undefined;

  // say gives the bubble a line: it writes it at the next step when nothing is on, else the line on
  // is finished (or, when it is all written, replaced) and this one comes after it.
  say(text: string, now: number): void {
    const line = this.line;
    if (line === undefined) {
      this.begin(text, now);
      return;
    }
    this.waiting.push(text);
    if (this.waiting.length > QUEUE_LINES) this.waiting.shift();
    if (line.doneAt === undefined && line.finishing === undefined) {
      line.finishing = { at: now, shown: this.shownLetters };
    }
  }

  step(now: number): BubbleFrame {
    let alpha = 1;
    let blip = false;
    for (let guard = 0; guard <= QUEUE_LINES + 1; guard++) {
      const line = this.line;
      if (line === undefined) break;
      const revealed = this.revealedBy(line, now);
      if (revealed > this.shownLetters) {
        const fresh = line.letters.slice(this.shownLetters, revealed).some((letter) => letter.trim() !== '');
        this.shownLetters = revealed;
        if (fresh && now - this.blipAt >= BLIP_GAP_MS) {
          this.blipAt = now;
          blip = true;
        }
      }
      if (revealed >= line.letters.length && line.doneAt === undefined) {
        line.doneAt = line.finishing === undefined ? line.startedAt + (revealed - 1) * LETTER_MS : now;
      }
      if (line.doneAt === undefined) break;
      const left = line.doneAt + HOLD_MS - now;
      const next = this.waiting[0];
      // a line that is done gives way at once to the one that waits
      if (next !== undefined) {
        this.waiting.shift();
        this.begin(next, now);
        continue;
      }
      if (left <= 0) {
        this.line = undefined;
        break;
      }
      alpha = Math.min(1, left / FADE_MS);
      break;
    }
    const line = this.line;
    const began = this.began;
    this.began = undefined;
    if (line === undefined) return { began, shown: '', alpha: 0, blip, alive: false };
    return { began, shown: line.letters.slice(0, this.shownLetters).join(''), alpha, blip, alive: true };
  }

  private begin(text: string, now: number): void {
    this.line = { letters: Array.from(text), startedAt: now, finishing: undefined, doneAt: undefined };
    this.shownLetters = 0;
    this.began = text;
  }

  // revealedBy is how many letters of the line show at the time: at least one, from the first step.
  private revealedBy(line: LineOn, now: number): number {
    if (line.finishing !== undefined) {
      const left = line.letters.length - line.finishing.shown;
      const each = left <= 0 ? FINISH_MS : FINISH_MS / left;
      return Math.min(line.letters.length, line.finishing.shown + Math.floor((now - line.finishing.at) / each));
    }
    return Math.min(line.letters.length, 1 + Math.floor((now - line.startedAt) / LETTER_MS));
  }
}
