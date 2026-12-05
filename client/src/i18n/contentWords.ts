import { catalogUrlOf } from '../media/mediaUrl.js';
import type { ContentWordsLoader } from './words.js';

// TEXT_CATALOG_URL is where the catalog of the words of the content is, which tools/worldpush puts
// in the folder `text/` of the bucket.
export const TEXT_CATALOG_URL = catalogUrlOf('text/');

// TextCatalog is the catalog of the words: the file of each language by its code.
interface TextCatalog {
  readonly languages: Readonly<Record<string, { readonly url: string }>>;
}

// contentWordsFrom is a loader of the words of the content from the catalog at the URL: it reads the
// catalog once, then the file of a language when it is asked for. A language that the catalog has
// not, or a file that is not an object of words, fails.
export function contentWordsFrom(catalogUrl: string, fetcher: typeof fetch = fetch): ContentWordsLoader {
  let catalog: Promise<TextCatalog> | undefined;
  return async (code) => {
    catalog ??= readJson(fetcher, catalogUrl).then((body) => body as TextCatalog);
    const file = (await catalog).languages?.[code];
    if (file === undefined) throw new Error(`the catalog of the words has no language ${code}`);
    const words = await readJson(fetcher, file.url);
    if (typeof words !== 'object' || words === null || Array.isArray(words)) {
      throw new Error(`the words of ${code} are not an object`);
    }
    return Object.fromEntries(Object.entries(words).filter(([, word]) => typeof word === 'string'));
  };
}

async function readJson(fetcher: typeof fetch, url: string): Promise<unknown> {
  const response = await fetcher(url);
  if (!response.ok) throw new Error(`${url} answered ${response.status}`);
  return response.json() as Promise<unknown>;
}
