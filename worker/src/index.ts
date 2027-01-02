// The hosted copy of Logbook (docs/HOSTED.md): the same contract as the Go server, on Workers and D1.
import { serveApp } from './assets';
import type { Env } from './env';
import { notAllowed, notFound, plain, reads, withHeaders } from './reply';

const guardHeaders = {
  'Content-Security-Policy': "frame-ancestors 'none'",
  'X-Content-Type-Options': 'nosniff',
  'Referrer-Policy': 'no-referrer',
};

export async function handle(request: Request, env: Env): Promise<Response> {
  const { pathname } = new URL(request.url);
  try {
    if (pathname === '/healthz') return health(request, env);
    const api = pathname === '/api' || pathname.startsWith('/api/');
    const res = api ? notFound() : await serveApp(request, env);
    return withHeaders(res, api ? { ...guardHeaders, 'Cache-Control': 'no-store' } : guardHeaders);
  } catch (err) {
    console.error('request failed', err);
    return withHeaders(plain(500, 'something went wrong, try again'), {
      ...guardHeaders,
      'Cache-Control': 'no-store',
    });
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
} satisfies ExportedHandler<Env>;
