import type { ClientKey } from '../i18n/clientWords.js';
import type { ContentThing } from '../i18n/text.js';
import type { Params, Words } from '../i18n/words.js';
import { formNumberOf } from '../render/catalog.js';
import { SPECIES_TOWNSFOLK, type CharacterDetail } from '../world/model.js';
import { wholePoints } from './points.js';

// Description is what the tooltip shows of what the pointer rests on: a title, a description, and
// lines, each in the language of the player.
interface Description {
  readonly title: string;
  readonly description?: string;
  readonly lines: readonly string[];
}

// Subject is what the pointer can rest on:
// - a thing of the content (an item, a skill, a stat, a slot of the equipment, a realm), by its
//   number or its name, with lines of its own after those of its properties (an item that is
//   learned);
// - a word of the client (a button), with the key that does the same;
// - a meter (the health), with its value and its most;
// - a character of the scene.
export type Subject =
  | { readonly of: 'thing'; readonly kind: string; readonly number?: number; readonly name?: string;
    readonly lines?: readonly ClientKey[] }
  | { readonly of: 'word'; readonly title: ClientKey; readonly params?: Params; readonly key?: string }
  | { readonly of: 'meter'; readonly title: ClientKey; readonly value: number; readonly max: number }
  | { readonly of: 'character'; readonly detail: CharacterDetail };

// DESCRIBERS describe each kind of subject (R0: a new kind of subject is a row).
const DESCRIBERS: {
  readonly [Of in Subject['of']]: (words: Words, subject: Extract<Subject, { of: Of }>) => Description;
} = {
  thing: (words, subject) => {
    const thing = subject.number !== undefined
      ? words.thingOf(subject.kind, subject.number)
      : words.thingNamed(subject.kind, subject.name ?? '');
    const name = thing?.name ?? subject.name ?? String(subject.number ?? '');
    const own = (subject.lines ?? []).map((key) => words.t(key));
    if (thing === undefined) return { title: words.thingName(subject.kind, name), lines: own };
    return {
      title: words.thingName(thing.kind, thing.name),
      description: words.find(`${thing.kind}.${thing.name}.description`, propertyParams(words, thing)),
      lines: [...propertyLines(words, thing), ...own],
    };
  },
  word: (words, subject) => ({
    title: words.t(subject.title, subject.params),
    lines: subject.key === undefined ? [] : [words.t('ui.describe.key', { key: subject.key })],
  }),
  meter: (words, subject) => ({
    title: words.t(subject.title),
    lines: [words.t('ui.describe.meter', { value: wholePoints(subject.value), max: wholePoints(subject.max) })],
  }),
  // a townsfolk is called by its role, is never hurt, and is talked to with the right button
  character: (words, { detail }) => detail.species === SPECIES_TOWNSFOLK ? {
    title: words.thingName('townsfolk', detail.name),
    lines: [words.t('ui.talk.hint')],
  } : ({
    title: detail.name !== '' ? detail.name : words.nameOf('form', formNumberOf(detail.species, detail.formId)),
    lines: [
      ...(detail.progress.level > 0 ? [words.t('ui.level', { level: detail.progress.level })] : []),
      `${words.t('ui.health')} ${words.t('ui.describe.meter', {
        value: wholePoints(detail.health), max: wholePoints(detail.stats.maxHealth),
      })}`,
    ],
  }),
};

// describe is what the tooltip shows of the subject.
export function describe(words: Words, subject: Subject): Description {
  const describer = DESCRIBERS[subject.of] as (words: Words, subject: Subject) => Description;
  return describer(words, subject);
}

// propertyParams are the properties of the thing as the parameters of its description, each value
// written as it is shown.
function propertyParams(words: Words, thing: ContentThing): Params {
  return Object.fromEntries(thing.properties.map((property) => [property.name, words.value(property.value)]));
}

// propertyLines are the lines of the properties of the thing that show: a stat as a modifier
// ("Magic Attack +10"), any other by its line (`property.<name>.line`, "Cooldown: 3 s").
function propertyLines(words: Words, thing: ContentThing): string[] {
  return thing.properties.filter((property) => property.shown).map((property) => {
    const value = property.value;
    if (words.thingNamed('stat', property.name) !== undefined && value.kind === 'quantity') {
      return words.t('ui.describe.modifier', {
        stat: words.thingName('stat', property.name),
        amount: words.quantity(value.amount, value.unit, true),
      });
    }
    return words.message(`property.${property.name}.line`, { value: words.value(value) });
  });
}
