import type { ContentThing } from '../i18n/text.js';

// Content is every thing of the content as the view of the world tells it (an item, a skill, a
// stat, a slot of the equipment, a kind of damage, a species), found by its kind and its number.
export class Content {
  private byKind = new Map<string, Map<number, ContentThing>>();

  // set holds the things in place of the ones it held.
  set(things: readonly ContentThing[]): void {
    this.byKind = new Map();
    for (const thing of things) {
      let ofKind = this.byKind.get(thing.kind);
      if (ofKind === undefined) {
        ofKind = new Map();
        this.byKind.set(thing.kind, ofKind);
      }
      ofKind.set(thing.number, thing);
    }
  }

  // thingOf is the thing of the kind and the number, or nothing for one the world did not tell.
  thingOf(kind: string, number: number): ContentThing | undefined {
    return this.byKind.get(kind)?.get(number);
  }

  // thingNamed is the thing of the kind and the name, or nothing for one the world did not tell.
  thingNamed(kind: string, name: string): ContentThing | undefined {
    for (const thing of this.byKind.get(kind)?.values() ?? []) {
      if (thing.name === name) return thing;
    }
    return undefined;
  }

  // nameOf is the name that the configuration calls the thing by ("sword"), or nothing.
  nameOf(kind: string, number: number): string | undefined {
    return this.thingOf(kind, number)?.name;
  }
}
