// The profiles of the languages that a player can choose (plan/en/i18n.md): a language is a row
// here and a file of words, in the bundle (`<code>.json`) and in the world (`text/<code>.json`).

// LanguageProfile is a language: its BCP 47 code, its name written in itself, the languages whose
// words are used, in order, for a key that it has not (itself first), and the families of the fonts
// of its text and of its titles, which the catalog of the fonts of the world holds.
export interface LanguageProfile {
  readonly code: string;
  readonly nativeName: string;
  readonly fallbacks: readonly string[];
  readonly fonts: { readonly text: string; readonly title: string };
}

// NOTO is the fonts of a language written in Latin letters, with or without the marks of Vietnamese.
const NOTO = { text: 'Noto Sans', title: 'Noto Serif' } as const;

// LANGUAGES are the languages that a player can choose, in the order of the list of the settings.
export const LANGUAGES: readonly LanguageProfile[] = [
  { code: 'vi', nativeName: 'Tiếng Việt', fallbacks: ['vi'], fonts: NOTO },
  { code: 'en', nativeName: 'English', fallbacks: ['en', 'vi'], fonts: NOTO },
];

// FIRST_LANGUAGE is the language of a code that is none of LANGUAGES.
const FIRST_LANGUAGE = LANGUAGES[0] as LanguageProfile;

// languageOf is the profile of the code, or the first one for a code that is no language.
export function languageOf(code: string): LanguageProfile {
  return LANGUAGES.find((language) => language.code === code) ?? FIRST_LANGUAGE;
}

// isLanguage says whether the code is one of LANGUAGES.
export function isLanguage(code: unknown): code is string {
  return LANGUAGES.some((language) => language.code === code);
}

// browserLanguage is the language of a player who has not chosen one, from the language of the
// browser (`navigator.language`): Vietnamese for one that starts with vi, else English.
export function browserLanguage(navigatorLanguage: string): string {
  return navigatorLanguage.toLowerCase().startsWith('vi') ? 'vi' : 'en';
}
