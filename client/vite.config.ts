import { existsSync, readFileSync, statSync } from 'node:fs';
import { extname, resolve, sep } from 'node:path';
import type { Connect, Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

// The client is served by Vite, and `/ws` goes to the server of the game, so the browser is on one
// origin. The address of the server is GAME_SERVER, and the default is where `cmd/game` listens.
const server = process.env.GAME_SERVER ?? 'http://127.0.0.1:8080';

// `npm run dev` serves what the client reads from a CDN from the disk, as the CDN would: under each
// prefix, the catalog that the tool wrote with `-local` and each file from the cwd of the world. The
// pictures are under ART_PREFIX, with the catalog of `artpush -local` in ART_CATALOG; the songs and
// the sounds under AUDIO_PREFIX, with the catalog of `audiopush -local` in AUDIO_CATALOG; both from
// WORLD_ROOT.
const ART_PREFIX = '/art/';
const ART_CATALOG = resolve(process.env.ART_CATALOG ?? '../.tmp/catalog');
const AUDIO_PREFIX = '/audio/';
const AUDIO_CATALOG = resolve(process.env.AUDIO_CATALOG ?? '../.tmp/audio-catalog');
const WORLD_ROOT = resolve(process.env.WORLD_ROOT ?? '../.world/configs');

const CONTENT_TYPES: Record<string, string> = {
  '.json': 'application/json',
  '.png': 'image/png',
  '.webp': 'image/webp',
  '.jpg': 'image/jpeg',
  '.ogg': 'audio/ogg',
};

// servedFrom serves the files under the prefix: the catalog from its folder, and every other file
// from WORLD_ROOT; a path outside its folder is not found.
function servedFrom(prefix: string, catalogFolder: string): Connect.NextHandleFunction {
  const fileOf = (path: string): string | undefined => {
    const name = decodeURIComponent(path.slice(prefix.length));
    const folder = name === 'catalog.json' ? catalogFolder : WORLD_ROOT;
    const file = resolve(folder, name);
    if (!file.startsWith(folder + sep) || !existsSync(file) || !statSync(file).isFile()) return undefined;
    return file;
  };
  return (request, response, next) => {
    const path = (request.url ?? '').split('?')[0] ?? '';
    if (!path.startsWith(prefix)) return next();
    const file = fileOf(path);
    if (file === undefined) {
      response.statusCode = 404;
      response.end(`nothing at ${path}`);
      return;
    }
    response.setHeader('Content-Type', CONTENT_TYPES[extname(file)] ?? 'application/octet-stream');
    response.setHeader('Cache-Control', 'no-cache');
    response.end(readFileSync(file));
  };
}

const localMedia: Plugin = {
  name: 'local-media',
  configureServer: (devServer) => {
    devServer.middlewares.use(servedFrom(ART_PREFIX, ART_CATALOG));
    devServer.middlewares.use(servedFrom(AUDIO_PREFIX, AUDIO_CATALOG));
  },
};

export default defineConfig({
  plugins: [localMedia],
  server: {
    proxy: {
      '/ws': { target: server, ws: true, changeOrigin: true },
    },
  },
  test: {
    include: ['test/**/*.test.ts'],
    // the tests that run the real server are `npm run integration`
    exclude: ['test/integration/**', 'node_modules/**'],
    // the tests that run the real server count ticks of it, and take the machine for a while: one file at a time
    fileParallelism: false,
    testTimeout: 30_000,
  },
});
