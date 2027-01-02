// A few dozen routes need no framework: a method and a path with {names}.
import type { Env } from './env';
import { notAllowed, notFound, reads } from './reply';

export type Context = {
  request: Request;
  env: Env;
  url: URL;
  params: Record<string, string>;
};
export type Route = [method: string, path: string, run: (c: Context) => Promise<Response>];

function match(path: string, pathname: string): Record<string, string> | undefined {
  const want = path.split('/');
  const got = pathname.split('/');
  if (want.length !== got.length) return undefined;
  const params: Record<string, string> = {};
  for (const [i, part] of want.entries()) {
    const name = /^\{(\w+)\}$/.exec(part)?.[1];
    if (!name) {
      if (part !== got[i]) return undefined;
    } else if (got[i]) {
      try {
        params[name] = decodeURIComponent(got[i]);
      } catch {
        return undefined;
      }
    } else return undefined;
  }
  return params;
}

/** The earlier of two matching routes wins, so a fixed path goes before a {name}. */
export function route(routes: Route[], request: Request, env: Env): Promise<Response> {
  const url = new URL(request.url);
  const method = reads(request.method) ? 'GET' : request.method;
  let known = false;
  for (const [wanted, path, run] of routes) {
    const params = match(path, url.pathname);
    if (!params) continue;
    if (wanted === method) return run({ request, env, url, params });
    known = true;
  }
  return Promise.resolve(known ? notAllowed() : notFound());
}

export const ok = (body: unknown) => Response.json(body);
export const created = (body: unknown) => Response.json(body, { status: 201 });
export const noContent = () => new Response(null, { status: 204 });
