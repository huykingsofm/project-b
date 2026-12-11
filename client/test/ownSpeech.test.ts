import { describe, expect, it } from 'vitest';
import {
  IDLE_FIRST_MS, IDLE_REPEAT_MS, OwnSpeech, SAME_KIND_GAP_MS, SAY_CHANCE, VARIANT_RANGE, type SpeechInput,
} from '../src/game/ownSpeech.js';
import { BubbleKind } from '../src/proto/game/v1/game_pb.js';

const STILL: SpeechInput = {
  alive: true, healthRatio: 1, busy: false, attackCount: 0, killCount: 0, skillCount: 0, hurtAt: undefined,
  breakthrough: undefined,
};

function started(random = () => 0) {
  const speech = new OwnSpeech(random);
  speech.update(STILL, 0);
  return speech;
}

const kindsOf = (requests: readonly { kind: BubbleKind }[]) => requests.map((request) => request.kind);

describe('what the character of the player says', () => {
  it('says nothing the first time it looks, whatever the character is in', () => {
    expect(new OwnSpeech(() => 0).update({ ...STILL, attackCount: 4, healthRatio: 0.1 }, 0)).toEqual([]);
  });

  it('says a line at random after a minute idle, and then every ten seconds', () => {
    const speech = started(() => 0.25);

    expect(speech.update(STILL, IDLE_FIRST_MS - 1)).toEqual([]);
    expect(speech.update(STILL, IDLE_FIRST_MS)).toEqual([{ kind: BubbleKind.IDLE, variant: VARIANT_RANGE / 4 }]);
    expect(speech.update(STILL, IDLE_FIRST_MS + IDLE_REPEAT_MS - 1)).toEqual([]);
    expect(kindsOf(speech.update(STILL, IDLE_FIRST_MS + IDLE_REPEAT_MS))).toEqual([BubbleKind.IDLE]);
  });

  it('counts the minute again from each time that it does something', () => {
    const speech = started();

    speech.update({ ...STILL, busy: true }, IDLE_FIRST_MS - 1);

    expect(speech.update(STILL, IDLE_FIRST_MS)).toEqual([]);
    expect(kindsOf(speech.update(STILL, IDLE_FIRST_MS * 2 - 1))).toEqual([BubbleKind.IDLE]);
  });

  it('says nothing at random while it is dead or busy', () => {
    const speech = started();

    expect(speech.update({ ...STILL, alive: false }, IDLE_FIRST_MS * 2)).toEqual(
      [{ kind: BubbleKind.DEATH, variant: 0 }],
    );
    expect(speech.update({ ...STILL, alive: false }, IDLE_FIRST_MS * 4)).toEqual([]);
  });

  it('says a line for each event of its life', () => {
    const cases: Array<[Partial<SpeechInput>, BubbleKind]> = [
      [{ attackCount: 1 }, BubbleKind.ATTACK],
      [{ hurtAt: 5 }, BubbleKind.HURT],
      [{ killCount: 1 }, BubbleKind.KILL],
      [{ healthRatio: 0.2 }, BubbleKind.LOW_HEALTH],
      [{ skillCount: 1 }, BubbleKind.LEARN_SKILL],
      [{ breakthrough: { success: true, at: 5 } }, BubbleKind.BREAKTHROUGH_SUCCESS],
      [{ breakthrough: { success: false, at: 5 } }, BubbleKind.BREAKTHROUGH_FAILURE],
      [{ alive: false }, BubbleKind.DEATH],
    ];
    for (const [change, kind] of cases) {
      expect(kindsOf(started().update({ ...STILL, ...change }, 1000)), BubbleKind[kind]).toEqual([kind]);
    }
  });

  it('says a line for a frequent event only when it wins its chance, the more often the event the smaller', () => {
    const chances = [BubbleKind.ATTACK, BubbleKind.HURT, BubbleKind.KILL, BubbleKind.DEATH].map((kind) => SAY_CHANCE[kind as keyof typeof SAY_CHANCE]);

    expect(chances).toEqual([...chances].sort((a, b) => a - b));
    expect(SAY_CHANCE[BubbleKind.ATTACK]).toBeLessThan(0.5);
    const unlucky = new OwnSpeech(() => 0.99);
    unlucky.update(STILL, 0);
    expect(unlucky.update({ ...STILL, attackCount: 1, hurtAt: 1, killCount: 1 }, 1000)).toEqual([]);
    expect(kindsOf(unlucky.update({ ...STILL, attackCount: 1, hurtAt: 1, killCount: 1, alive: false }, 2000))).toEqual([BubbleKind.DEATH]);
  });

  it('says that it is back when it lives again', () => {
    const speech = started();
    speech.update({ ...STILL, alive: false }, 1000);

    expect(kindsOf(speech.update(STILL, 1000 + SAME_KIND_GAP_MS))).toEqual([BubbleKind.RESPAWN]);
  });

  it('says one line for each look, of what matters most, and a kind not twice within five seconds', () => {
    const speech = started();

    expect(kindsOf(speech.update({ ...STILL, hurtAt: 1, attackCount: 1 }, 1000))).toEqual([BubbleKind.HURT]);
    expect(speech.update({ ...STILL, hurtAt: 1, attackCount: 2 }, 1100)).toEqual(
      [{ kind: BubbleKind.ATTACK, variant: 0 }],
    );
    expect(speech.update({ ...STILL, hurtAt: 2, attackCount: 2 }, 1200)).toEqual([]);
    expect(kindsOf(speech.update({ ...STILL, hurtAt: 3, attackCount: 2 }, 1000 + SAME_KIND_GAP_MS))).toEqual(
      [BubbleKind.HURT],
    );
  });

  it('says that it is low on health only when it falls under, and not while it stays there', () => {
    const speech = started();

    expect(kindsOf(speech.update({ ...STILL, healthRatio: 0.2 }, 1000))).toEqual([BubbleKind.LOW_HEALTH]);
    expect(speech.update({ ...STILL, healthRatio: 0.1 }, 1000 + SAME_KIND_GAP_MS)).toEqual([]);
  });
});
