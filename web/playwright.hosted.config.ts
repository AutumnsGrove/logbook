// The same journeys against the hosted copy's Worker (docs/HOSTED.md), so that the two backends
// cannot drift apart: `go run ./tools/task e2e-hosted`.
import { defineConfig } from '@playwright/test';
import base from './playwright.config';

const address = '127.0.0.1:18907';
const origin = `https://${address}`;
process.env.E2E_ORIGIN = origin;

export default defineConfig({
  ...base,
  // Journeys only a copy on a machine can have.
  grepInvert: /@board/,
  globalSetup: './e2e/hosted-sign-in.ts',
  use: {
    ...base.use,
    baseURL: origin,
    // Wrangler's own certificate.
    ignoreHTTPSErrors: true,
    storageState: 'test-results/hosted-session.json',
  },
  outputDir: 'test-results/hosted',
  webServer: {
    command: `node ../worker/scripts/e2e-server.mjs 18907 "a made up passphrase"`,
    url: `${origin}/healthz`,
    ignoreHTTPSErrors: true,
    timeout: 120_000,
  },
});
