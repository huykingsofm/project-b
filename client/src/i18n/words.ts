import { IntlMessageFormat } from 'intl-messageformat';
import type { ClientKey, ClientWords } from './clientWords.js';
import { languageOf, type LanguageProfile } from './languages.js';
import type { Text, TextValue } from './text.js';
import { UNITS } from './units.js';

// ParamValue is the value of a parameter of a message: a word, a number or an instant.
export type ParamValue = string | number | Date;

// Params are the named parameters of a message.
export type Params = Readonly<Record<string, ParamValue>>;

// ContentNames give the name of a thing of the content by its kind and its number ("item", 1 is
// "sword"), from the view of the world, or nothing for a thing it does not know.
export interface ContentNames {
  nameOf(kind: string, number: number): string | undefined;
}

// ContentWordsLoader gives the words of the content in the language of the code, by their keys; it
// fails for a language whose words cannot be read.
export type ContentWordsLoader = (code: string) => Promise<Readonly<Record<string, string>>>;

// Words write every word that a player reads in the language of the player (plan/en/i18n.md): the
// words of the client, which the bundle holds, and those of the content, which the world publishes.
// A key that the language has not is taken from its fallbacks, and then is shown as the key itself
// with a warning in the console, never as an empty word. A change of language is told to whoever
// binds to it, which draws its words again.
export class Words {
  private profile: LanguageProfile;
  private readonly contentWords = new Map<string, Readonly<Record<string, string>>>();
  private readonly formats = new Map<string, IntlMessageFormat>();
  private readonly warned = new Set<string>();
  private readonly listeners: Array<() => void> = [];
  private content: ContentNames | undefined;

  constructor(
    private readonly clientWords: Readonly<Record<string, ClientWords>>,
    private readonly loadContentWords: ContentWordsLoader,
    code: string,
  ) {
    this.profile = languageOf(code);
  }

  // language is the profile of the language of the player.
  get language(): LanguageProfile {
    return this.profile;
  }

  // use makes the language of the code the one of every word, once the words of its content and of
  // its fallbacks are loaded (a language whose words cannot be read has none, with an error in the
  // console), and tells whoever binds to it.
  async use(code: string): Promise<void> {
    const profile = languageOf(code);
    await Promise.all(profile.fallbacks.filter((each) => !this.contentWords.has(each)).map(async (each) => {
      try {
        this.contentWords.set(each, await this.loadContentWords(each));
      } catch (error) {
        console.error(`the words of the content in ${each} are not loaded`, error);
        this.contentWords.set(each, {});
      }
    }));
    this.profile = profile;
    for (const listener of this.listeners) listener();
  }

  // knowContent gives the names of the things of the content by their numbers, once the view of the
  // world told them.
  knowContent(content: ContentNames): void {
    this.content = content;
  }

  // bind calls write now and again after each change of language: write sets every word of a part of
  // the interface.
  bind(write: () => void): void {
    write();
    this.listeners.push(write);
  }

  // t is the word of the client of the key, with its parameters.
  t(key: ClientKey, params?: Params): string {
    return this.message(key, params);
  }

  // message is the word of any key, of the client or of the content, with its parameters.
  message(key: string, params?: Params): string {
    for (const code of this.profile.fallbacks) {
      const message = this.clientWords[code]?.[key as ClientKey] ?? this.contentWords.get(code)?.[key];
      if (message !== undefined) return this.format(code, key, message, params);
    }
    this.warnOnce(`${this.profile.code} ${key}`, `no language has the word ${key}`);
    return key;
  }

  // thingName is the name of the thing of the content of the kind and the name ("item", "sword").
  thingName(kind: string, name: string): string {
    return this.message(`${kind}.${name}.name`);
  }

  // nameOf is the name of the thing of the content of the kind and the number, as the view of the
  // world tells it; the key with the number for a thing that it does not tell.
  nameOf(kind: string, number: number): string {
    return this.thingName(kind, this.content?.nameOf(kind, number) ?? String(number));
  }

  // quantity is the amount in the unit, as the language writes it.
  quantity(amount: number, unit: string): string {
    const write = UNITS[unit];
    if (write === undefined) {
      this.warnOnce(`unit ${unit}`, `no unit is called ${unit}`);
      return String(amount);
    }
    const { key, value } = write(amount);
    return this.t(key, { value });
  }

  // resolve is the Text in the language of the player, its parameters written each by its kind.
  resolve(text: Text): string {
    const params: Record<string, ParamValue> = {};
    for (const param of text.params) params[param.name] = this.value(param.value);
    return this.message(text.key, params);
  }

  // value is a value of a Text or of a property as it is shown.
  value(value: TextValue): string {
    switch (value.kind) {
      case 'raw':
        return value.word;
      case 'quantity':
        return this.quantity(value.amount, value.unit);
      case 'thing':
        return this.thingName(value.thingKind, value.name);
      case 'text':
        return this.resolve(value.text);
    }
  }

  private format(code: string, key: string, message: string, params: Params | undefined): string {
    const cacheKey = `${code}\u0000${key}`;
    let format = this.formats.get(cacheKey);
    try {
      if (format === undefined) {
        format = new IntlMessageFormat(message, code);
        this.formats.set(cacheKey, format);
      }
      return String(format.format(params));
    } catch (error) {
      this.warnOnce(`${code} ${key} format`, `the word ${key} in ${code} cannot be written: ${String(error)}`);
      return message;
    }
  }

  private warnOnce(id: string, warning: string): void {
    if (this.warned.has(id)) return;
    this.warned.add(id);
    console.warn(warning);
  }
}
