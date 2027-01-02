// The built app from web/build, served with the cache rules of internal/server's static handler.
import type { Env } from './env';
import { notAllowed, plain, reads, withHeaders } from './reply';

const shell = '/index.html';

export async function serveApp(request: Request, env: Env): Promise<Response> {
  if (!reads(request.method)) return notAllowed();
  const { pathname } = new URL(request.url);
  const immutable = pathname.startsWith('/_app/immutable/');
  const wanted = pathname === '/' ? shell : pathname;

  let res = await asset(request, env, wanted);
  let served = wanted;
  if (res.status === 404) {
    // A missing hashed asset must not be answered with the shell.
    if (immutable) return withHeaders(res, { 'Cache-Control': 'no-store' });
    res = await asset(request, env, shell);
    served = shell;
    if (res.status === 404) return plain(503, 'the web app is not built: run pnpm build in web/');
  }

  const headers: Record<string, string> = {
    'Cache-Control': immutable ? 'public, max-age=31536000, immutable' : 'no-cache',
  };
  if (served.endsWith('.webmanifest')) headers['Content-Type'] = 'application/manifest+json';
  return withHeaders(res, headers);
}

function asset(request: Request, env: Env, path: string): Promise<Response> {
  return env.ASSETS.fetch(new Request(new URL(path, request.url), request));
}
