// The hosted copy of Logbook (docs/HOSTED.md): the same contract as the Go server, on Workers and D1.
import { api } from './api';
import { serveApp } from './assets';
import { backup } from './backup';
import type { Env } from './env';
import { Refused } from './refused';
import { notAllowed, plain, reads, withHeaders } from './reply';

const guardHeaders = {
  'Content-Security-Policy': "frame-ancestors 'none'",
  'X-Content-Type-Options': 'nosniff',
  'Referrer-Policy': 'no-referrer',
  'Strict-Transport-Security': 'max-age=31536000',
};
const uncached = { ...guardHeaders, 'Cache-Control': 'no-store' };

const onThisMachine = ['localhost', '127.0.0.1', '[::1]'];

export async function handle(request: Request, env: Env, now = new Date()): Promise<Response> {
  const url = new URL(request.url);
  // A password and a session cookie must never travel in the clear.
  if (url.protocol === 'http:' && !onThisMachine.includes(url.hostname)) {
    url.protocol = 'https:';
    return Response.redirect(url.href, 308);
  }
  const { pathname } = url;
  try {
    if (pathname === '/healthz') return health(request, env);
    if (pathname === '/api' || pathname.startsWith('/api/')) {
      return withHeaders(await api(request, env, now), uncached);
    }
    // The app itself is open: it holds no data, and it draws the sign-in screen.
    return withHeaders(await serveApp(request, env), guardHeaders);
  } catch (err) {
    if (err instanceof Refused) return withHeaders(plain(err.status, err.message), uncached);
    console.error('request failed', err);
    return withHeaders(plain(500, 'something went wrong, try again'), uncached);
  }
}

// Exactly two fields and no dependency, so it answers even when the database does not.
function health(request: Request, env: Env): Response {
  if (!reads(request.method)) return notAllowed();
  return Response.json(
    { status: 'ok', version: env.VERSION },
    { headers: { 'Cache-Control': 'no-store' } },
  );
}

export default {
  fetch: (request, env) => handle(request, env),
  // A night that fails is thrown, so that Cloudflare records the run as failed.
  scheduled: (controller, env) => backup(env, new Date(controller.scheduledTime)),
} satisfies ExportedHandler<Env>;
