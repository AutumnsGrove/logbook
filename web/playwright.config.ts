import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { defineConfig, devices } from '@playwright/test';

// The real binary with a fresh, empty database: `go run ./tools/task e2e` builds it first.
const address = '127.0.0.1:18907';
const data = mkdtempSync(join(tmpdir(), 'logbook-e2e-'));
const binary = join('..', 'bin', process.platform === 'win32' ? 'logbook.exe' : 'logbook');

const sizes = {
  phone: { viewport: { width: 390, height: 844 }, hasTouch: true },
  computer: { viewport: { width: 1280, height: 800 } },
};

export default defineConfig({
  testDir: 'e2e',
  // One database, so one test at a time.
  workers: 1,
  reporter: 'list',
  use: { baseURL: `http://${address}`, serviceWorkers: 'block' },
  webServer: {
    command: binary,
    url: `http://${address}/healthz`,
    env: {
      LOGBOOK_ADDR: address,
      LOGBOOK_DATA_DIR: data,
      LOGBOOK_UPDATE_DIR: join(data, 'update-signal'),
    },
  },
  // Phones are iPhone and Android alike (docs/PLATFORMS.md). WebKit runs in CI.
  projects: [
    { name: 'phone', use: { ...devices['Desktop Chrome'], ...sizes.phone } },
    { name: 'computer', use: { ...devices['Desktop Chrome'], ...sizes.computer } },
    ...(process.env.CI
      ? [{ name: 'phone-webkit', use: { ...devices['Desktop Safari'], ...sizes.phone } }]
      : []),
  ],
});
