import { cloudflareTest, readD1Migrations } from '@cloudflare/vitest-plugin';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'vitest/config';

// Tests run inside workerd with a real local D1, so a limit the platform has (PBKDF2 rounds, D1's
// statement rules) fails here and not after a deploy. The assets are a fixture, so no web build is
// needed to test.
export default defineConfig(async () => ({
  plugins: [
    cloudflareTest({
      wrangler: { configPath: './wrangler.jsonc' },
      miniflare: {
        // Two more databases: one to restore into, one that was never built.
        d1Databases: ['SCRATCH', 'EMPTY'],
        assets: { directory: fileURLToPath(new URL('test/assets', import.meta.url)) },
        bindings: {
          TEST_MIGRATIONS: await readD1Migrations(
            fileURLToPath(new URL('migrations', import.meta.url)),
          ),
        },
      },
    }),
  ],
  test: { setupFiles: ['./test/setup.ts'], include: ['test/**/*.test.ts'] },
}));
