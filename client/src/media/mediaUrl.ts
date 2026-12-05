// MEDIA_URL is where the media of the world are (the pictures, the songs and the sounds, the words,
// the fonts): the CDN in a build (`VITE_MEDIA_URL`), and the page itself under `npm run dev`, which
// serves them from the disk as the CDN would (plan/en/i18n.md).
const MEDIA_URL: string = import.meta.env.VITE_MEDIA_URL ?? '';

// catalogUrlOf is the URL of the catalog of the medium whose folder of the bucket is given
// ("images/"), as tools/worldpush puts it.
export function catalogUrlOf(folder: string): string {
  return `${MEDIA_URL}/${folder}catalog.json`;
}
