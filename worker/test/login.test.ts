import { env } from 'cloudflare:workers';
import { beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { handle } from '../src/index';
import { hashPassword } from '../src/password';

const origin = 'https://logbook.example.test';
const password = 'a made up passphrase';
let stored = '';

beforeAll(async () => {
  // Few rounds, so the tests are quick. One test below uses the real number.
  stored = await hashPassword(password, 1000);
});

beforeEach(async () => {
  await env.DB.batch([
    env.DB.prepare('DELETE FROM sessions'),
    env.DB.prepare('DELETE FROM login_attempts'),
  ]);
});

const start = new Date('2031-03-01T12:00:00Z');
const later = (ms: number) => new Date(start.getTime() + ms);
const minute = 60_000;
const day = 24 * 60 * minute;

type Ask = {
  method?: string;
  body?: unknown;
  raw?: string;
  type?: string;
  cookie?: string;
  from?: string | null;
  address?: string;
  at?: Date;
  hash?: string | undefined;
};

function ask(path: string, o: Ask = {}) {
  const headers = new Headers({ 'CF-Connecting-IP': o.address ?? '203.0.113.7' });
  const method = o.method ?? 'GET';
  const body = o.raw ?? (o.body === undefined ? undefined : JSON.stringify(o.body));
  if (body !== undefined) headers.set('Content-Type', o.type ?? 'application/json');
  const from = o.from === undefined ? origin : o.from;
  if (method !== 'GET' && from !== null) headers.set('Origin', from);
  if (o.cookie) headers.set('Cookie', o.cookie);
  const hash = 'hash' in o ? o.hash : stored;
  return handle(
    new Request(origin + path, { method, headers, body }),
    { ...env, LOGBOOK_PASSWORD_HASH: hash },
    o.at ?? start,
  );
}

const signIn = (o: Ask = {}) => ask('/api/login', { method: 'POST', body: { password }, ...o });
const wrong = (o: Ask = {}) => signIn({ ...o, body: { password: 'not it at all' } });

async function cookie(): Promise<string> {
  const res = await signIn();
  expect(res.status).toBe(200);
  return res.headers.get('Set-Cookie')!.split(';')[0]!;
}

describe('the guard', () => {
  it('refuses every API route without a session, in plain words', async () => {
    for (const path of ['/api/me', '/api/todos', '/api/nope', '/api']) {
      const res = await ask(path);
      expect(res.status, path).toBe(401);
      expect(res.headers.get('Content-Type')).toContain('text/plain');
      expect(res.headers.get('Cache-Control')).toBe('no-store');
      expect(await res.text()).toBe('Sign in first.\n');
    }
  });

  it('leaves /healthz and the app itself open', async () => {
    expect((await ask('/healthz')).status).toBe(200);
    expect((await ask('/')).status).toBe(200);
  });

  it('refuses a token nobody was given', async () => {
    const res = await ask('/api/me', { cookie: '__Host-logbook_session=made-up' });
    expect(res.status).toBe(401);
  });

  it('refuses a session after its year', async () => {
    const held = await cookie();
    expect((await ask('/api/me', { cookie: held, at: later(364 * day) })).status).toBe(200);
    expect((await ask('/api/me', { cookie: held, at: later(366 * day) })).status).toBe(401);
  });

  it('refuses a session whose row is gone', async () => {
    const held = await cookie();
    await env.DB.prepare('DELETE FROM sessions').run();
    expect((await ask('/api/me', { cookie: held })).status).toBe(401);
  });
});

describe('signing in', () => {
  it('gives the right password a year-long cookie that scripts cannot read', async () => {
    const res = await signIn();
    expect(res.status).toBe(200);
    expect(await res.json()).toStrictEqual({ signed_in: true });
    const set = res.headers.get('Set-Cookie')!;
    expect(set).toMatch(
      /^__Host-logbook_session=[A-Za-z0-9_-]{43}; HttpOnly; Secure; SameSite=Lax; Path=\/; Max-Age=31536000$/,
    );
    const me = await ask('/api/me', { cookie: set.split(';')[0]! });
    expect(await me.json()).toStrictEqual({ signed_in: true });
  });

  it('tells the app it is the hosted copy', async () => {
    const res = await ask('/api/update', { cookie: await cookie() });
    expect(await res.json()).toStrictEqual({ hosted: true, installed: false, pending: false });
  });

  it('keeps only a digest of the token', async () => {
    const held = (await cookie()).split('=')[1]!;
    const rows = await env.DB.prepare('SELECT token_hash FROM sessions').all();
    expect(rows.results).toHaveLength(1);
    expect(JSON.stringify(rows.results)).not.toContain(held);
  });

  it('refuses the wrong password and gives no cookie', async () => {
    const res = await wrong();
    expect(res.status).toBe(401);
    expect(await res.text()).toBe('That is not the password.\n');
    expect(res.headers.get('Set-Cookie')).toBeNull();
  });

  it('stops after five tries from one address, even with the right password', async () => {
    for (let i = 0; i < 5; i++) expect((await wrong()).status).toBe(401);
    const res = await signIn();
    expect(res.status).toBe(429);
    expect(res.headers.get('Retry-After')).toBe('900');
    expect(await res.text()).toBe('Too many tries. Wait 15 minutes and try again.\n');
    expect((await signIn({ address: '203.0.113.8' })).status).toBe(200);
    expect((await signIn({ at: later(16 * minute) })).status).toBe(200);
  });

  it('counts one IPv6 network as one address', async () => {
    for (let i = 0; i < 5; i++) await wrong({ address: `2001:db8:1:2::${i + 1}` });
    expect((await wrong({ address: '2001:db8:1:2:ffff::9' })).status).toBe(429);
    expect((await wrong({ address: '2001:db8:1:3::1' })).status).toBe(401);
  });

  it('stops guessing spread over many addresses', async () => {
    for (let i = 0; i < 50; i++) await wrong({ address: `198.51.100.${i}` });
    expect((await wrong({ address: '192.0.2.1' })).status).toBe(429);
  });

  it('does not let parallel guesses slip past the limit', async () => {
    const all = await Promise.all(Array.from({ length: 12 }, () => wrong()));
    expect(all.filter((r) => r.status === 401)).toHaveLength(5);
  });

  it('starts the count again after a right password', async () => {
    for (let i = 0; i < 4; i++) await wrong();
    await signIn();
    expect((await wrong()).status).toBe(401);
  });

  it('refuses a body that is not the expected JSON', async () => {
    const post = (o: Ask) => ask('/api/login', { method: 'POST', ...o });
    expect((await post({ raw: 'password=x', type: 'application/x-www-form-urlencoded' })).status).toBe(415);
    expect((await post({ raw: '{' })).status).toBe(400);
    expect((await post({ raw: 'null' })).status).toBe(400);
    expect((await post({ body: {} })).status).toBe(400);
    expect((await post({ body: { password: 5 } })).status).toBe(400);
    expect((await post({ body: { password, extra: 1 } })).status).toBe(400);
    expect((await post({ body: { password: 'x'.repeat(9000) } })).status).toBe(413);
    expect((await ask('/api/login')).status).toBe(405);
  });

  it('says so when no password was set, and signs nobody in', async () => {
    for (const hash of [undefined, '', 'nonsense']) {
      const res = await signIn({ hash });
      expect(res.status).toBe(503);
      expect(await res.text()).toBe('This copy has no password set up yet.\n');
    }
  });

  it('works with the number of rounds the hash script uses', async () => {
    const res = await signIn({ hash: await hashPassword(password) });
    expect(res.status).toBe(200);
  });
});

describe('the same-origin check', () => {
  it('refuses a write from elsewhere, or from nowhere', async () => {
    for (const from of ['https://evil.example.test', 'null', null]) {
      const res = await signIn({ from });
      expect(res.status, String(from)).toBe(403);
      expect(await res.text()).toBe('unknown origin\n');
    }
  });

  it('applies to a signed-in browser too', async () => {
    const held = await cookie();
    const res = await ask('/api/logout', {
      method: 'POST',
      cookie: held,
      from: 'https://evil.example.test',
    });
    expect(res.status).toBe(403);
    expect((await ask('/api/me', { cookie: held })).status).toBe(200);
  });
});

describe('logging out', () => {
  it('ends this session only and clears the cookie', async () => {
    const [mine, other] = [await cookie(), await cookie()];
    const res = await ask('/api/logout', { method: 'POST', cookie: mine });
    expect(res.status).toBe(204);
    expect(res.headers.get('Set-Cookie')).toBe(
      '__Host-logbook_session=; HttpOnly; Secure; SameSite=Lax; Path=/; Max-Age=0',
    );
    expect((await ask('/api/me', { cookie: mine })).status).toBe(401);
    expect((await ask('/api/me', { cookie: other })).status).toBe(200);
  });

  it('needs a session', async () => {
    expect((await ask('/api/logout', { method: 'POST' })).status).toBe(401);
  });
});

describe('plain http', () => {
  it('is sent to https, so a password never travels in the clear', async () => {
    const res = await handle(new Request('http://logbook.example.test/todos'), env);
    expect(res.status).toBe(308);
    expect(res.headers.get('Location')).toBe('https://logbook.example.test/todos');
  });

  it('is left alone on this machine', async () => {
    const res = await handle(new Request('http://localhost:8787/healthz'), env);
    expect(res.status).toBe(200);
  });

  it('asks browsers to stay on https', async () => {
    const res = await ask('/');
    expect(res.headers.get('Strict-Transport-Security')).toBe('max-age=31536000');
  });
});
