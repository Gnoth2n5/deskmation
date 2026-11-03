import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    environment: 'node',
    globals: false,
    include: [
      'src/editor/__tests__/**/*.{test,spec}.{ts,tsx}',
      ...(process.env.E2E || process.argv.some((arg) => arg.includes('e2e'))
        ? ['src/__tests__/e2e/**/*.{test,spec}.{ts,tsx}']
        : []),
    ],
  },
});
