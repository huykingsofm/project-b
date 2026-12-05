// A word that a player reads, as the server tells it (game.v1.Text) and the client resolves it in
// the language of the player (plan/en/i18n.md): a key and its parameters, each a value.

// Text is the key of a message and its named parameters.
export interface Text {
  readonly key: string;
  readonly params: readonly TextParam[];
}

// TextParam is a named parameter of a Text.
export interface TextParam {
  readonly name: string;
  readonly value: TextValue;
}

// TextValue is a word shown as it is, an amount in a unit, a thing of the content written by its
// name, or a Text inside.
export type TextValue =
  | { readonly kind: 'raw'; readonly word: string }
  | { readonly kind: 'quantity'; readonly amount: number; readonly unit: string }
  | { readonly kind: 'thing'; readonly thingKind: string; readonly name: string }
  | { readonly kind: 'text'; readonly text: Text };

// ContentThing is a thing of the content as the view of the world tells it: its kind ("item"), its
// number, the name that the configuration calls it by ("sword") and its properties.
export interface ContentThing {
  readonly kind: string;
  readonly number: number;
  readonly name: string;
  readonly properties: readonly ContentProperty[];
}

// ContentProperty is a named property of a thing, and whether a description shows it.
export interface ContentProperty {
  readonly name: string;
  readonly value: TextValue;
  readonly shown: boolean;
}
