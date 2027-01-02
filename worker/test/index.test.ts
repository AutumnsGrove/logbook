import { env, exports } from 'cloudflare:workers';
import { describe, expect, it } from 'vitest';
import { handle } from '../src/index';

const origin = 'https://logbook.example.test';

// A stand-in for the assets binding: a few files, and a 404 for the rest.
function files(present: Record<string, string>): Fetcher {
  return {
    fetch: async (input: RequestInfo | URL) => {
      const path = new URL(input instanceof Request ? input.url : input).pathname;
      const body = present[path];
      if (body === undefined) return new Response('not found', { status: 404 });
      return new Response(body, { headers: { 'Content-Type': 'text/html', ETag: '"x"' } });
    },
  } as Fetcher;
}

const app = { '/index.html': 'shell', '/_app/immutable/a.js': 'js', '/icon.svg': 'svg' };

const ask = (path: string, init?: RequestInit, assets = files(app)) =>
  handle(new Request(origin + path, init), { ...env, ASSETS: assets, VERSION: 'r9.abc' });

describe('GET /healthz', () => {
  it('returns exactly status and version, uncached', async () => {
    const res = await ask('/healthz');
    expect(res.status).toBe(200);
    expect(res.headers.get('Cache-Control')).toBe('no-store');
    expect(res.headers.get('Content-Type')).toBe('application/json');
    expect(await res.json()).toStrictEqual({ status: 'ok', version: 'r9.abc' });
  });

  it('refuses a write', async () => {
    const res = await ask('/healthz', { method: 'POST' });
    expect(res.status).toBe(405);
  });

  it('is served by the deployed entry point', async () => {
    const res = await exports.default.fetch(origin + '/healthz');
    expect(await res.json()).toStrictEqual({ status: 'ok', version: 'dev' });
  });
});

describe('the app', () => {
  it('serves the shell at the root, checked again on every load', async () => {
    const res = await ask('/');
    expect(await res.text()).toBe('shell');
    expect(res.headers.get('Cache-Control')).toBe('no-cache');
  });

  it('answers a screen address with the shell', async () => {
    const res = await ask('/todos');
    expect(res.status).toBe(200);
    expect(await res.text()).toBe('shell');
  });

  it('keeps a hashed asset for a year', async () => {
    const res = await ask('/_app/immutable/a.js');
    expect(res.headers.get('Cache-Control')).toBe('public, max-age=31536000, immutable');
  });

  it('never answers a missing hashed asset with the shell', async () => {
    const res = await ask('/_app/immutable/gone.js');
    expect(res.status).toBe(404);
    expect(res.headers.get('Cache-Control')).not.toContain('immutable');
  });

  it('types the manifest', async () => {
    const res = await ask('/manifest.webmanifest', undefined, files({ '/manifest.webmanifest': '{}' }));
    expect(res.headers.get('Content-Type')).toBe('application/manifest+json');
  });

  it('sends the guard headers and may not be framed', async () => {
    const res = await ask('/');
    expect(res.headers.get('Content-Security-Policy')).toBe("frame-ancestors 'none'");
    expect(res.headers.get('X-Content-Type-Options')).toBe('nosniff');
    expect(res.headers.get('Referrer-Policy')).toBe('no-referrer');
  });

  it('says so when the app was never built', async () => {
    const res = await ask('/', undefined, files({}));
    expect(res.status).toBe(503);
  });

  it('refuses a write to a file', async () => {
    const res = await ask('/todos', { method: 'POST' });
    expect(res.status).toBe(405);
  });
});

describe('/api', () => {
  it('answers an unknown route with an uncached 404, never the shell', async () => {
    for (const path of ['/api', '/api/nope']) {
      const res = await ask(path);
      expect(res.status).toBe(404);
      expect(res.headers.get('Cache-Control')).toBe('no-store');
      expect(await res.text()).not.toBe('shell');
    }
  });
});

describe('errors', () => {
  it('hides what went wrong and is not cached', async () => {
    const broken = { fetch: () => Promise.reject(new Error('secret detail')) } as unknown as Fetcher;
    const res = await ask('/todos', undefined, broken);
    expect(res.status).toBe(500);
    expect(res.headers.get('Cache-Control')).toBe('no-store');
    expect(await res.text()).not.toContain('secret');
  });
});
