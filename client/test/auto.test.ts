import { describe, expect, it } from 'vitest';
import { Auto } from '../src/app/auto.js';
import { castSkill, chat, moveTo } from '../src/game/commands.js';
import { AutoKind, ChatScope, type ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { NORMAL_ATTACK_SKILL_ID } from '../src/world/model.js';

function started() {
  const sent: ClientMessage[] = [];
  const cancelled: string[] = [];
  const auto = new Auto(
    { send: (message) => sent.push(message) },
    { cancelCourse: () => cancelled.push('course') },
  );
  const shown: boolean[] = [];
  auto.onChange((on) => shown.push(on));
  return { auto, sent, cancelled, shown };
}

const kindsOf = (sent: ClientMessage[]) =>
  sent.map((message) => (message.body.case === 'setAuto' ? message.body.value.kind : undefined));

describe('Auto', () => {
  it('turns on in the combat kind, drops the course of the player, and turns off', () => {
    const { auto, sent, cancelled, shown } = started();

    auto.toggle();
    expect(auto.isOn).toBe(true);
    expect(cancelled).toEqual(['course']);

    auto.toggle();
    expect(auto.isOn).toBe(false);
    expect(cancelled).toHaveLength(1);
    expect(kindsOf(sent)).toEqual([AutoKind.COMBAT, AutoKind.OFF]);
    expect(shown).toEqual([true, false]);
  });

  it('is turned off by an order that steers the character, and not by chat', () => {
    const { auto, shown } = started();
    auto.toggle();

    auto.noticeOrder(chat(ChatScope.ZONELAYER, 'hi'));
    expect(auto.isOn).toBe(true);

    for (const order of [moveTo([{ x: 1, y: 2 }]), castSkill(NORMAL_ATTACK_SKILL_ID, { characterId: 5n })]) {
      auto.toggle();
      if (!auto.isOn) auto.toggle();
      auto.noticeOrder(order);
      expect(auto.isOn).toBe(false);
    }
    expect(shown.at(-1)).toBe(false);
  });

  it('says nothing for an order when it is off', () => {
    const { auto, sent, shown } = started();

    auto.noticeOrder(moveTo([{ x: 1, y: 2 }]));

    expect(sent).toEqual([]);
    expect(shown).toEqual([]);
  });
});
