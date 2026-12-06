import { describe, expect, it, vi as mock } from 'vitest';
import { CLIENT_WORDS, type ClientWords } from '../src/i18n/clientWords.js';
import { browserLanguage, LANGUAGES } from '../src/i18n/languages.js';
import type { Text, TextValue } from '../src/i18n/text.js';
import { UNITS } from '../src/i18n/units.js';
import { Words } from '../src/i18n/words.js';
import { Content } from '../src/world/content.js';

// CONTENT are the words of the content of a world in each language.
const CONTENT: Readonly<Record<string, Readonly<Record<string, string>>>> = {
  vi: {
    'item.sword.name': 'Kiếm',
    'skill.dragon_flight.name': 'Long Kích',
    'notice.learned': 'Bạn đã học {skill}.',
    'notice.reward': 'Bạn nhận {reward}.',
    'notice.items': 'Bạn có {count, plural, other {# vật phẩm}}.',
    'only.vi': 'chỉ tiếng Việt',
  },
  en: {
    'item.sword.name': 'Sword',
    'skill.dragon_flight.name': 'Dragon Strike',
    'notice.learned': 'You learned {skill}.',
    'notice.reward': 'You received {reward}.',
    'notice.items': 'You have {count, plural, one {# item} other {# items}}.',
  },
};

async function wordsIn(code: string): Promise<Words> {
  const words = new Words(CLIENT_WORDS, async (each) => CONTENT[each] ?? {}, code);
  await words.use(code);
  return words;
}

const quantity = (amount: number, unit: string): TextValue => ({ kind: 'quantity', amount, unit });

describe('the words of a player', () => {
  it('write every kind of value in each language', async () => {
    const cases: Array<{ code: string; value: TextValue; want: string }> = [
      { code: 'vi', value: { kind: 'raw', word: 'Huy {x}' }, want: 'Huy {x}' },
      { code: 'en', value: { kind: 'thing', thingKind: 'item', name: 'sword' }, want: 'Sword' },
      { code: 'vi', value: { kind: 'thing', thingKind: 'item', name: 'sword' }, want: 'Kiếm' },
      { code: 'en', value: quantity(1500, 'milliseconds'), want: '1.5 s' },
      { code: 'vi', value: quantity(1500, 'milliseconds'), want: '1,5 giây' },
      { code: 'en', value: quantity(1500, 'basis_points'), want: '15%' },
      { code: 'en', value: quantity(1500, 'permille'), want: '150%' },
      { code: 'en', value: quantity(12000, 'count'), want: '12,000' },
      { code: 'vi', value: quantity(12000, 'count'), want: '12.000' },
      { code: 'en', value: quantity(-10, 'flat'), want: '-10' },
      { code: 'en', value: quantity(443, 'units'), want: '443' },
      { code: 'en', value: quantity(406, 'units_per_second'), want: '406/s' },
      { code: 'en', value: quantity(5_000, 'health'), want: '50' },
      { code: 'en', value: quantity(7, 'furlongs'), want: '7' },
    ];
    for (const { code, value, want } of cases) {
      expect((await wordsIn(code)).value(value), `${code} ${JSON.stringify(value)}`).toBe(want);
    }
  });

  it('has a row for every unit that the server tells', () => {
    for (const unit of ['count', 'flat', 'basis_points', 'milliseconds', 'units', 'units_per_second', 'health']) {
      expect(UNITS[unit], unit).toBeDefined();
    }
    expect((UNITS['instant_unix_milliseconds']?.(0).value as Date).getTime()).toBe(0);
  });

  it('resolves a Text inside a Text, and a plural', async () => {
    const learned: Text = {
      key: 'notice.learned',
      params: [{ name: 'skill', value: { kind: 'thing', thingKind: 'skill', name: 'dragon_flight' } }],
    };
    const reward: Text = { key: 'notice.reward', params: [{ name: 'reward', value: { kind: 'text', text: learned } }] };
    const en = await wordsIn('en');
    expect(en.resolve(reward)).toBe('You received You learned Dragon Strike..');
    const items = (count: number): Text => ({ key: 'notice.items', params: [{ name: 'count', value: quantity(count, 'count') }] });
    expect(en.message('notice.items', { count: 1 })).toBe('You have 1 item.');
    expect(en.message('notice.items', { count: 3 })).toBe('You have 3 items.');
    expect((await wordsIn('vi')).message('notice.items', { count: 3 })).toBe('Bạn có 3 vật phẩm.');
    expect(en.resolve(items(2))).toBe('You have 2 items.');
  });

  it('takes a missing key from the fallback, then shows the key with a warning', async () => {
    const warn = mock.spyOn(console, 'warn').mockImplementation(() => {});
    const en = await wordsIn('en');
    const vi = await wordsIn('vi');
    expect(en.message('only.vi')).toBe('chỉ tiếng Việt');
    expect(en.message('nowhere.at.all')).toBe('nowhere.at.all');
    expect(vi.message('nowhere.at.all')).toBe('nowhere.at.all');
    expect(warn).toHaveBeenCalledTimes(2);
    warn.mockRestore();
  });

  it('names a thing by its number once the view of the world told it', async () => {
    const warn = mock.spyOn(console, 'warn').mockImplementation(() => {});
    const en = await wordsIn('en');
    expect(en.nameOf('item', 1)).toBe('item.1.name');
    const content = new Content();
    content.set([{ kind: 'item', number: 1, name: 'sword', properties: [] }]);
    en.knowContent(content);
    expect(en.nameOf('item', 1)).toBe('Sword');
    warn.mockRestore();
  });

  it('tells whoever binds to it when the language changes', async () => {
    const words = await wordsIn('vi');
    const seen: string[] = [];
    words.bind(() => seen.push(words.t('ui.inventory')));
    await words.use('en');
    expect(seen).toEqual(['Túi đồ', 'Inventory']);
  });

  it('keeps a language whose words cannot be read, with the words of the client', async () => {
    const error = mock.spyOn(console, 'error').mockImplementation(() => {});
    const words = new Words(CLIENT_WORDS, async () => { throw new Error('offline'); }, 'en');
    await words.use('en');
    expect(words.t('ui.close')).toBe('Close');
    expect(error).toHaveBeenCalled();
    error.mockRestore();
  });
});

describe('the languages', () => {
  it('have every key of the client in every language, none empty', () => {
    const keys = Object.keys(CLIENT_WORDS['vi'] as ClientWords).sort();
    for (const { code } of LANGUAGES) {
      const words = CLIENT_WORDS[code] as ClientWords;
      expect(Object.keys(words).sort(), code).toEqual(keys);
      for (const [key, word] of Object.entries(words)) expect(word, `${code} ${key}`).not.toBe('');
    }
  });

  it('start from the language of the browser', () => {
    expect(browserLanguage('vi-VN')).toBe('vi');
    expect(browserLanguage('en-US')).toBe('en');
    expect(browserLanguage('ja')).toBe('en');
  });
});
