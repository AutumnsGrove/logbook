// The limit on password tries, counted in D1 so it needs no Cloudflare setup. A try is counted before
// the password is looked at, so guesses sent at once cannot all get through.
import type { Env } from './env';

export const windowSeconds = 15 * 60;
const perAddress = 5;
// Against guessing spread over many addresses. It can also shut Matt out for a quarter hour, which a
// year-long session makes rare.
const everyone = 50;

/** The caller's address. One IPv6 network (/64) counts as one, as a caller holds all of it. */
export function caller(request: Request): string {
  const address = request.headers.get('CF-Connecting-IP') ?? 'unknown';
  if (!address.includes(':')) return address;
  const [head = '', tail] = address.split('::');
  const left = head.split(':').filter(Boolean);
  const right = tail === undefined ? [] : tail.split(':').filter(Boolean);
  const groups = [...left, ...Array<string>(Math.max(0, 8 - left.length - right.length)).fill('0'), ...right];
  return groups.slice(0, 4).join(':');
}

async function count(env: Env, key: string, now: Date): Promise<number> {
  const cutoff = new Date(now.getTime() - windowSeconds * 1000).toISOString();
  const row = await env.DB.prepare(
    `INSERT INTO login_attempts (key, started_at, tries) VALUES (?1, ?2, 1)
     ON CONFLICT (key) DO UPDATE SET
       tries = CASE WHEN started_at <= ?3 THEN 1 ELSE tries + 1 END,
       started_at = CASE WHEN started_at <= ?3 THEN ?2 ELSE started_at END
     RETURNING tries`,
  )
    .bind(key, now.toISOString(), cutoff)
    .first<{ tries: number }>();
  return row!.tries;
}

/** Counts this try and says whether it may go on. */
export async function allowTry(env: Env, address: string, now: Date): Promise<boolean> {
  // An address that is already over does not add to everyone's count.
  if ((await count(env, `from ${address}`, now)) > perAddress) return false;
  return (await count(env, 'everyone', now)) <= everyone;
}

/** A right password forgets this address's tries, and stale rows with them. */
export async function forgetTries(env: Env, address: string, now: Date): Promise<void> {
  const cutoff = new Date(now.getTime() - windowSeconds * 1000).toISOString();
  await env.DB.prepare('DELETE FROM login_attempts WHERE key = ? OR started_at <= ?')
    .bind(`from ${address}`, cutoff)
    .run();
}
