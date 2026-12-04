import { existsSync, readFileSync, statSync } from 'node:fs';
import { extname, resolve, sep } from 'node:path';
import type { Connect, Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

// The client is served by Vite, and `/ws` goes to the server of the game, so the browser is on one
// origin. The address of the server is GAME_SERVER, and the default is where `cmd/game` listens.
const server = process.env.GAME_SERVER ?? 'http://127.0.0.1:8080';

// `npm run dev` serves the pictures on the disk under ART_PREFIX, as a CDN would: the catalog that
// `artpush -local` wrote in ART_CATALOG, and each picture from ART_ROOT, the cwd of the world.
const ART_PREFIX = '/art/';
const ART_CATALOG = resolve(process.env.ART_CATALOG ?? '../.tmp/catalog');
const ART_ROOT = resolve(process.env.ART_ROOT ?? '../.world/configs');

const CONTENT_TYPES: Record<string, string> = {
  '.json': 'application/json',
  '.png': 'image/png',
  '.webp': 'image/webp',
  '.jpg': 'image/jpeg',
};

// fileOfArt is the file that a path under ART_PREFIX is, or nothing for one outside its folder.
function fileOfArt(path: string): string | undefined {
  const name = decodeURIComponent(path.slice(ART_PREFIX.length));
  const folder = name === 'catalog.json' ? ART_CATALOG : ART_ROOT;
  const file = resolve(folder, name);
  if (!file.startsWith(folder + sep) || !existsSync(file) || !statSync(file).isFile()) return undefined;
  return file;
}

const serveArt: Connect.NextHandleFunction = (request, response, next) => {
  const path = (request.url ?? '').split('?')[0] ?? '';
  if (!path.startsWith(ART_PREFIX)) return next();
  const file = fileOfArt(path);
  if (file === undefined) {
    response.statusCode = 404;
    response.end(`no art at ${path}`);
    return;
  }
  response.setHeader('Content-Type', CONTENT_TYPES[extname(file)] ?? 'application/octet-stream');
  response.setHeader('Cache-Control', 'no-cache');
  response.end(readFileSync(file));
};

const localArt: Plugin = {
  name: 'local-art',
  configureServer: (devServer) => {
    devServer.middlewares.use(serveArt);
  },
};

export default defineConfig({
  plugins: [localArt],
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
