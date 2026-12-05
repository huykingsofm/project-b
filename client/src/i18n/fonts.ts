import { catalogUrlOf } from '../media/mediaUrl.js';

// FONTS_CATALOG_URL is where the catalog of the fonts is, which tools/worldpush puts in the folder
// `fonts/` of the bucket.
export const FONTS_CATALOG_URL = catalogUrlOf('fonts/');

// FontFaceOfCatalog is a face of the catalog of the fonts: what a @font-face of CSS says.
interface FontFaceOfCatalog {
  readonly family: string;
  readonly style: string;
  readonly weight: string;
  readonly unicodeRange: string;
  readonly url: string;
}

// loadFonts reads the catalog of the fonts and gives the page each of its faces. A face is read
// only when the page draws a character of its range in its family, so a page in Vietnamese reads
// the faces of Latin and of Vietnamese and nothing else; a face that cannot be read leaves the
// fonts that come after it in the CSS.
export async function loadFonts(catalogUrl: string, fonts: FontFaceSet = document.fonts): Promise<void> {
  const response = await fetch(catalogUrl);
  if (!response.ok) throw new Error(`${catalogUrl} answered ${response.status}`);
  const catalog = await response.json() as { faces?: readonly FontFaceOfCatalog[] };
  for (const face of catalog.faces ?? []) {
    fonts.add(new FontFace(face.family, `url(${JSON.stringify(face.url)}) format("woff2")`, {
      style: face.style, weight: face.weight, unicodeRange: face.unicodeRange,
    }));
  }
}
