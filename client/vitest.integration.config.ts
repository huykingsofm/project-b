import { defineConfig } from 'vitest/config';

// The integration tests of the client: the client logic in Node against the real server, over a
// WebSocket, with no browser. They count ticks of the server and take the machine for a while, so
// one file runs at a time.
export default defineConfig({
  test: {
    include: ['test/integration/**/*.test.ts'],
    fileParallelism: false,
    testTimeout: 30_000,
  },
});
