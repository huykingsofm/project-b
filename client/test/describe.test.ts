import { describe as group, expect, it } from 'vitest';
import { CLIENT_WORDS } from '../src/i18n/clientWords.js';
import { Words } from '../src/i18n/words.js';
import { describe } from '../src/ui/describe.js';
import { Content } from '../src/world/content.js';
import type { CharacterDetail } from '../src/world/model.js';

// CONTENT are the words of the content of a world in English.
const CONTENT: Readonly<Record<string, string>> = {
  'item.sword.name': 'Sword',
  'item.sword.description': 'A light sword.',
  'item.dragon_flight.name': 'Dragon Scroll',
  'item.dragon_flight.description': 'Teaches {skill}.',
  'skill.dragon_flight.name': 'Dragon Strike',
  'skill.dragon_flight.description': 'Deals {scale} of the {damage} attack.',
  'stat.physical_attack.name': 'Physical Attack',
  'stat.speed_per_second.name': 'Speed',
  'equipment_slot.weapon.name': 'Weapon',
  'damage_kind.magic.name': 'Magic',
  'form.rabbit.name': 'Rabbit',
  'realm.golden_core.name': 'Golden Core',
  'property.slot.line': 'Slot: {value}',
  'property.skill.line': 'Teaches: {value}',
  'property.cooldown.line': 'Cooldown: {value}',
  'property.range.line': 'Range: {value}',
};

async function englishWords(): Promise<Words> {
  const words = new Words(CLIENT_WORDS, async () => CONTENT, 'en');
  await words.use('en');
  const content = new Content();
  content.set([
    { kind: 'stat', number: 4, name: 'physical_attack', properties: [] },
    { kind: 'stat', number: 9, name: 'speed_per_second', properties: [] },
    { kind: 'realm', number: 3, name: 'golden_core', properties: [] },
    { kind: 'form', number: 256, name: 'rabbit', properties: [] },
    { kind: 'equipment_slot', number: 0, name: 'weapon', properties: [] },
    {
      kind: 'item', number: 1, name: 'sword', properties: [
        { name: 'physical_attack', shown: true, value: { kind: 'quantity', amount: 10, unit: 'flat' } },
        { name: 'speed_per_second', shown: true, value: { kind: 'quantity', amount: -500, unit: 'basis_points' } },
        { name: 'slot', shown: true, value: { kind: 'thing', thingKind: 'equipment_slot', name: 'weapon' } },
      ],
    },
    {
      kind: 'item', number: 9, name: 'dragon_flight', properties: [
        { name: 'skill', shown: true, value: { kind: 'thing', thingKind: 'skill', name: 'dragon_flight' } },
      ],
    },
    {
      kind: 'skill', number: 3, name: 'dragon_flight', properties: [
        { name: 'range', shown: true, value: { kind: 'quantity', amount: 443, unit: 'units' } },
        { name: 'scale', shown: false, value: { kind: 'quantity', amount: 15000, unit: 'basis_points' } },
        { name: 'cooldown', shown: true, value: { kind: 'quantity', amount: 3000, unit: 'milliseconds' } },
        { name: 'damage', shown: false, value: { kind: 'thing', thingKind: 'damage_kind', name: 'magic' } },
      ],
    },
  ]);
  words.knowContent(content);
  return words;
}

group('what the tooltip shows', () => {
  it('describes a thing of the content by its name, its description and the properties that show', async () => {
    const words = await englishWords();
    expect(describe(words, { of: 'thing', kind: 'item', number: 1 })).toEqual({
      title: 'Sword',
      description: 'A light sword.',
      lines: ['Physical Attack +10', 'Speed -5%', 'Slot: Weapon'],
    });
    expect(describe(words, { of: 'thing', kind: 'skill', number: 3 })).toEqual({
      title: 'Dragon Strike',
      description: 'Deals 150% of the Magic attack.',
      lines: ['Range: 443', 'Cooldown: 3 s'],
    });
    expect(describe(words, { of: 'thing', kind: 'item', number: 9, lines: ['ui.describe.learned'] })).toEqual({
      title: 'Dragon Scroll',
      description: 'Teaches Dragon Strike.',
      lines: ['Teaches: Dragon Strike', 'Learning'],
    });
  });

  it('gives a thing with no description its name alone, found by its number or its name', async () => {
    const words = await englishWords();
    expect(describe(words, { of: 'thing', kind: 'stat', name: 'physical_attack' }))
      .toEqual({ title: 'Physical Attack', description: undefined, lines: [] });
    expect(describe(words, { of: 'thing', kind: 'realm', number: 3 }).title).toBe('Golden Core');
    expect(describe(words, { of: 'thing', kind: 'equipment_slot', number: 0 }).title).toBe('Weapon');
  });

  it('describes a button with its key, a meter with its numbers and a monster by its form', async () => {
    const words = await englishWords();
    expect(describe(words, { of: 'word', title: 'ui.inventory', key: 'B' }))
      .toEqual({ title: 'Inventory', lines: ['Key: B'] });
    expect(describe(words, { of: 'meter', title: 'ui.health', value: 4_000, max: 10_000 }))
      .toEqual({ title: 'Health', lines: ['40 / 100'] });
    const rabbit = {
      name: '', species: 1, formId: 0, health: 700, stats: { maxHealth: 1_000 }, progress: { level: 0 },
    } as unknown as CharacterDetail;
    expect(describe(words, { of: 'character', detail: rabbit })).toEqual({ title: 'Rabbit', lines: ['Health 7 / 10'] });
  });
});
