import en from './en.json';
import vi from './vi.json';

// ClientKey is a key of the words of the client, so that a word with a key that is not in vi.json
// fails `npm run typecheck`.
export type ClientKey = keyof typeof vi;

// ClientWords are the words of the client in a language, by their keys: ICU messages.
export type ClientWords = Readonly<Record<ClientKey, string>>;

// English has every key that Vietnamese has, or this does not compile.
const EN: ClientWords = en;

// CLIENT_WORDS are the words of the client in each language, by its code (languages.ts).
export const CLIENT_WORDS: Readonly<Record<string, ClientWords>> = { vi, en: EN };
