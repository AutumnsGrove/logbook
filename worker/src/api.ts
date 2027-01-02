// Everything under /api. Only /api/login is open: the rest needs a live session (decision 63).
import type { Env } from './env';
import { login } from './login';
import { notAllowed, notFound, plain, reads, withHeaders } from './reply';
import { clearedCookie, endSession, session } from './session';

/** Host and port, as in internal/server: another port is another app. */
function sameOrigin(request: Request): boolean {
  const origin = request.headers.get('Origin');
  if (!origin || !URL.canParse(origin)) return false;
  return new URL(origin).host === new URL(request.url).host;
}

export async function api(request: Request, env: Env, now: Date): Promise<Response> {
  const { pathname } = new URL(request.url);
  const { method } = request;
  if (!reads(method) && method !== 'OPTIONS' && !sameOrigin(request)) {
    return plain(403, 'unknown origin');
  }
  if (pathname === '/api/login') {
    return method === 'POST' ? login(request, env, now) : notAllowed();
  }

  const held = await session(request, env, now);
  if (!held) return plain(401, 'Sign in first.');

  if (pathname === '/api/update') {
    // Nothing to update from inside: every merge to main is deployed (decision 64).
    return reads(method)
      ? Response.json({ hosted: true, installed: false, pending: false })
      : notAllowed();
  }
  if (pathname === '/api/me') return reads(method) ? Response.json({ signed_in: true }) : notAllowed();
  if (pathname === '/api/logout') {
    if (method !== 'POST') return notAllowed();
    await endSession(env, held);
    return withHeaders(new Response(null, { status: 204 }), { 'Set-Cookie': clearedCookie });
  }
  return notFound();
}
