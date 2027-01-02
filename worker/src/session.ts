// A session is an opaque random token in a cookie and a row that can be deleted (decision 63).
import type { Env } from './env';
import { toBase64Url } from './password';

const name = '__Host-logbook_session';
const attributes = 'HttpOnly; Secure; SameSite=Lax; Path=/';
const yearSeconds = 31_536_000;

export const clearedCookie = `${name}=; ${attributes}; Max-Age=0`;

function tokenOf(request: Request): string | undefined {
  for (const part of request.headers.get('Cookie')?.split(';') ?? []) {
    const [key, value] = part.trim().split('=');
    if (key === name && value) return value;
  }
  return undefined;
}

async function digest(token: string): Promise<string> {
  const bits = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(token));
  return toBase64Url(new Uint8Array(bits));
}

/** Starts a session and returns its Set-Cookie value. Sessions past their year are swept away. */
export async function startSession(env: Env, now: Date): Promise<string> {
  const token = toBase64Url(crypto.getRandomValues(new Uint8Array(32)));
  const expires = new Date(now.getTime() + yearSeconds * 1000);
  await env.DB.batch([
    env.DB.prepare('DELETE FROM sessions WHERE expires_at <= ?').bind(now.toISOString()),
    env.DB.prepare('INSERT INTO sessions (token_hash, created_at, expires_at) VALUES (?, ?, ?)').bind(
      await digest(token),
      now.toISOString(),
      expires.toISOString(),
    ),
  ]);
  return `${name}=${token}; ${attributes}; Max-Age=${yearSeconds}`;
}

/** The key of this request's live session, or nothing. */
export async function session(request: Request, env: Env, now: Date): Promise<string | undefined> {
  const token = tokenOf(request);
  if (!token) return undefined;
  const key = await digest(token);
  const row = await env.DB.prepare('SELECT 1 FROM sessions WHERE token_hash = ? AND expires_at > ?')
    .bind(key, now.toISOString())
    .first();
  return row ? key : undefined;
}

export async function endSession(env: Env, key: string): Promise<void> {
  await env.DB.prepare('DELETE FROM sessions WHERE token_hash = ?').bind(key).run();
}
