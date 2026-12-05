import { describe, expect, it } from 'vitest';
import { Auto, AUTO_MODES, type ModeMemory } from '../src/app/auto.js';
import { castSkill, chat, moveTo } from '../src/game/commands.js';
import { AutoKind, ChatScope, type ClientMessage } from '../src/proto/game/v1/game_pb.js';
import { NORMAL_ATTACK_SKILL_ID } from '../src/world/model.js';

function started(memory?: ModeMemory) {
  const sent: ClientMessage[] = [];
  const cancelled: string[] = [];
  const auto = new Auto(
    { send: (message) => sent.push(message) },
    { cancelCourse: () => cancelled.push('course') },
    memory,
  );
  const shown: boolean[] = [];
  const modes: string[] = [];
  auto.onChange((on, mode) => {
    shown.push(on);
    modes.push(mode.name);
  });
  return { auto, sent, cancelled, shown, modes };
}

const modeNamed = (name: string) => AUTO_MODES.find((mode) => mode.name === name)!;

const kindsOf = (sent: ClientMessage[]) =>
  sent.map((message) => (message.body.case === 'setAuto' ? message.body.value.kind : undefined));

describe('Auto', () => {
  it('turns on in the peaceful mode at first, drops the course of the player, and turns off', () => {
    const { auto, sent, cancelled, shown } = started();

    auto.toggle();
    expect(auto.isOn).toBe(true);
    expect(cancelled).toEqual(['course']);

    auto.toggle();
    expect(auto.isOn).toBe(false);
    expect(cancelled).toHaveLength(1);
    expect(kindsOf(sent)).toEqual([AutoKind.NORMAL, AutoKind.OFF]);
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

  it('keeps a mode picked while off, and turns on in it', () => {
    const { auto, sent, shown, modes } = started();

    auto.choose(modeNamed('frenzy'));
    expect(auto.isOn).toBe(false);
    expect(sent).toEqual([]);
    expect([shown, modes]).toEqual([[false], ['frenzy']]);

    auto.toggle();
    expect(kindsOf(sent)).toEqual([AutoKind.AGGRESSIVE]);
  });

  it('goes on at once in a mode picked while on', () => {
    const { auto, sent } = started();
    auto.toggle();

    auto.choose(modeNamed('combat'));

    expect(auto.isOn).toBe(true);
    expect(kindsOf(sent)).toEqual([AutoKind.NORMAL, AutoKind.COMBAT]);
  });

  it('starts in the mode it remembers, remembers the one picked, and forgets a name it does not know', () => {
    const saved: string[] = [];
    const remembering = started({ load: () => 'combat', save: (name) => saved.push(name) });
    expect(remembering.auto.mode.name).toBe('combat');
    remembering.auto.choose(modeNamed('peaceful'));
    expect(saved).toEqual(['peaceful']);

    expect(started({ load: () => 'lost', save: () => undefined }).auto.mode.name).toBe('peaceful');
  });
});
