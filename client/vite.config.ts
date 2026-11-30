import { defineConfig } from 'vitest/config';

// The client is served by Vite, and `/ws` and `/world` (the art) go to the server of the game, so the browser is on one
// origin. The address of the server is GAME_SERVER, and the default is where `cmd/game` listens.
const server = process.env.GAME_SERVER ?? 'http://127.0.0.1:8080';
const target = server;

export default defineConfig({
  server: {
    proxy: {
      '/ws': { target: server, ws: true, changeOrigin: true },
      '/world': { target, changeOrigin: true },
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
