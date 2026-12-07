import { describe, expect, it } from 'vitest';
import { AUTO_PICKUP_BITS, AUTO_TARGET_BITS, Auto, DEFAULT_AUTO_CHOICES, choicesFrom, type ChoiceMemory } from '../src/app/auto.js';
import { castSkill, chat, moveTo } from '../src/game/commands.js';
import { ChatScope, type ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { NORMAL_ATTACK_SKILL_ID } from '../src/world/model.js';

function started(memory?: ChoiceMemory) {
  const sent: ClientMessage[] = [];
  const cancelled: string[] = [];
  const auto = new Auto(
    { send: (message) => sent.push(message) },
    { cancelCourse: () => cancelled.push('course') },
    memory,
  );
  const shown: boolean[] = [];
  auto.onChange((on) => shown.push(on));
  return { auto, sent, cancelled, shown };
}

const setsOf = (sent: ClientMessage[]) =>
  sent.map((message) => (message.body.case === 'setAuto' ? message.body.value : undefined));

describe('Auto', () => {
  it('turns on with the default choices, drops the course of the player, and turns off', () => {
    const { auto, sent, cancelled, shown } = started();

    auto.toggle();
    expect(auto.isOn).toBe(true);
    expect(cancelled).toEqual(['course']);

    auto.toggle();
    expect(auto.isOn).toBe(false);
    expect(cancelled).toHaveLength(1);
    const [on, off] = setsOf(sent);
    expect([on?.on, on?.targetKinds, on?.pickupGroups, on?.skipOwnedSkillBooks, on?.itemsFirst]).toEqual([
      true, AUTO_TARGET_BITS.monsters, 15, true, false,
    ]);
    expect(off?.on).toBe(false);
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

  it('keeps a choice made while off, and turns on with it', () => {
    const { auto, sent } = started();

    auto.choose({ ...auto.choices, targetKinds: AUTO_TARGET_BITS.ownGroupPlayers, itemsFirst: true });
    expect(auto.isOn).toBe(false);
    expect(sent).toEqual([]);

    auto.toggle();
    const [set] = setsOf(sent);
    expect([set?.targetKinds, set?.itemsFirst]).toEqual([AUTO_TARGET_BITS.ownGroupPlayers, true]);
  });

  it('sends a choice made while on at once', () => {
    const { auto, sent } = started();
    auto.toggle();

    auto.choose({ ...auto.choices, pickupGroups: AUTO_PICKUP_BITS.usable });

    expect(auto.isOn).toBe(true);
    const sets = setsOf(sent);
    expect(sets).toHaveLength(2);
    expect([sets[1]?.on, sets[1]?.pickupGroups]).toEqual([true, AUTO_PICKUP_BITS.usable]);
  });

  it('starts with the choices it remembers and remembers each change', () => {
    const saved: unknown[] = [];
    const kept = { ...DEFAULT_AUTO_CHOICES, pickupGroups: AUTO_PICKUP_BITS.equipment };
    const remembering = started({ load: () => kept, save: (choices) => saved.push(choices) });
    expect(remembering.auto.choices).toEqual(kept);

    remembering.auto.choose(DEFAULT_AUTO_CHOICES);
    expect(saved).toEqual([DEFAULT_AUTO_CHOICES]);
  });

  it('takes the default for what is missing or of another shape in what was kept', () => {
    expect(choicesFrom(undefined)).toEqual(DEFAULT_AUTO_CHOICES);
    expect(choicesFrom({ targetKinds: 99, pickupGroups: 'all', itemsFirst: true })).toEqual({
      ...DEFAULT_AUTO_CHOICES, itemsFirst: true,
    });
  });
});
