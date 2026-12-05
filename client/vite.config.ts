import { existsSync, readFileSync, statSync } from 'node:fs';
import { extname, resolve, sep } from 'node:path';
import type { Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

// The client is served by Vite, and `/ws` goes to the server of the game, so the browser is on one
// origin. The address of the server is GAME_SERVER, and the default is where `cmd/game` listens.
const server = process.env.GAME_SERVER ?? 'http://127.0.0.1:8080';

// `npm run dev` serves the media of the world from the disk as the CDN would: the catalog of each
// medium that `worldpush -local` wrote under WORLD_CATALOG, at its folder (`/images/catalog.json`),
// and every file of the world under WORLD_PREFIX, from WORLD_ROOT (the cwd of the world).
const WORLD_PREFIX = '/world/';
const WORLD_CATALOG = resolve(process.env.WORLD_CATALOG ?? '../.tmp/world-catalog');
const WORLD_ROOT = resolve(process.env.WORLD_ROOT ?? '../world/configs');

const CONTENT_TYPES: Record<string, string> = {
  '.json': 'application/json',
  '.png': 'image/png',
  '.webp': 'image/webp',
  '.jpg': 'image/jpeg',
  '.ogg': 'audio/ogg',
  '.woff2': 'font/woff2',
};

// fileUnder is the file at the path, counted from the folder, when it is one inside the folder.
function fileUnder(folder: string, path: string): string | undefined {
  const file = resolve(folder, decodeURIComponent(path));
  if (!file.startsWith(folder + sep) || !existsSync(file) || !statSync(file).isFile()) return undefined;
  return file;
}

// localMedia serves a catalog of WORLD_CATALOG at its path and a file of the world under
// WORLD_PREFIX; any other path goes on to Vite.
const localMedia: Plugin = {
  name: 'local-media',
  configureServer: (devServer) => {
    devServer.middlewares.use((request, response, next) => {
      const path = (request.url ?? '').split('?')[0] ?? '';
      const file = path.startsWith(WORLD_PREFIX)
        ? fileUnder(WORLD_ROOT, path.slice(WORLD_PREFIX.length))
        : path.endsWith('/catalog.json') ? fileUnder(WORLD_CATALOG, path.slice(1)) : undefined;
      if (file === undefined) {
        if (path.startsWith(WORLD_PREFIX)) {
          response.statusCode = 404;
          response.end(`nothing at ${path}`);
          return;
        }
        return next();
      }
      response.setHeader('Content-Type', CONTENT_TYPES[extname(file)] ?? 'application/octet-stream');
      response.setHeader('Cache-Control', 'no-cache');
      response.end(readFileSync(file));
    });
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
