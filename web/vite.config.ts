import { fileURLToPath } from 'node:url';
import { buildRevision } from '@autumnsgrove/shell/node';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vitest/config';

const webRoot = fileURLToPath(new URL('.', import.meta.url));

// `go run ./tools/task dev` runs the Go server here. The Host header is left alone, so the server's
// Host and Origin guards see the same address the browser does.
const api = { target: 'http://127.0.0.1:18906', changeOrigin: false };

export default defineConfig(async ({ command }) => ({
  // 5180 keeps out of the way of Lattice's dev stack on 5173-5176. strictPort fails loudly instead
  // of quietly moving, so tools/task dev always opens the address it printed.
  // A font inlined as a data: URL would be refused by the page's own content security policy.
  build: { assetsInlineLimit: 0 },
  server: { port: 5180, strictPort: true, proxy: { '/api': api, '/healthz': api } },
  plugins: [
    await sveltekit({
      adapter: adapter({ fallback: 'index.html' }),
      version: { name: buildRevision(webRoot) },
      // A cached shell would show the dev stack's reviewer yesterday's screen.
      serviceWorker: { register: command !== 'serve' },
      csp: {
        mode: 'hash',
        directives: {
          'default-src': ['self'],
          'script-src': ['self'],
          'style-src': ['self', 'unsafe-inline'],
          'img-src': ['self', 'data:'],
          'font-src': ['self'],
          'connect-src': ['self'],
          'manifest-src': ['self'],
          // Who may frame the app is the server's header: a meta tag cannot say it.
          'frame-src': ['none'],
          'base-uri': ['self'],
          'form-action': ['self'],
          'object-src': ['none'],
        },
      },
    }),
  ],
  test: { include: ['src/**/*.test.ts'], environment: 'node' },
}));
