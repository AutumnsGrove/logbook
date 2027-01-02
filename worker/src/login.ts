// POST /api/login, the one route a stranger may write to.
import { readObject } from './body';
import type { Env } from './env';
import { allowTry, caller, forgetTries, windowSeconds } from './limit';
import { parseHash, passwordMatches } from './password';
import { plain, withHeaders } from './reply';
import { startSession } from './session';

export async function login(request: Request, env: Env, now: Date): Promise<Response> {
  const body = await readObject(request, ['password']);
  if (body instanceof Response) return body;
  const password = body['password'];
  if (typeof password !== 'string' || password === '') return plain(400, 'Type your password.');

  const stored = parseHash(env.LOGBOOK_PASSWORD_HASH ?? '');
  if (!stored) return plain(503, 'This copy has no password set up yet.');

  const address = caller(request);
  if (!(await allowTry(env, address, now))) {
    return withHeaders(plain(429, 'Too many tries. Wait 15 minutes and try again.'), {
      'Retry-After': String(windowSeconds),
    });
  }
  if (!(await passwordMatches(password, stored))) return plain(401, 'That is not the password.');

  await forgetTries(env, address, now);
  return withHeaders(Response.json({ signed_in: true }), {
    'Set-Cookie': await startSession(env, now),
  });
}
