import { defineConfig } from 'vitest/config';

// The benchmark of the client (bench/clients.test.ts), started by tools/loadbench: it is not part of
// the tests.
export default defineConfig({
  test: {
    include: ['bench/**/*.test.ts'],
    fileParallelism: false,
    testTimeout: 600_000,
    pool: 'forks',
  },
});
