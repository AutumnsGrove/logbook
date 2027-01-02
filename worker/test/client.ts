// A signed-in caller for the data tests. All data is made up.
import { env } from 'cloudflare:workers';
import { beforeEach, expect } from 'vitest';
import { handle } from '../src/index';
import { startSession } from '../src/session';

const origin = 'https://logbook.example.test';
const tables = [
  'habit_checks',
  'habits',
  'last_done_events',
  'last_dones',
  'goal_steps',
  'goal_entries',
  'goals',
  'todos',
  'moods',
  'checkins',
  'meta',
  'sessions',
];

let cookie = '';

/** Every test starts with an empty database and one signed-in browser. */
export function useEmptyLogbook(): void {
  beforeEach(async () => {
    await env.DB.batch(tables.map((t) => env.DB.prepare(`DELETE FROM ${t}`)));
    cookie = (await startSession(env, new Date())).split(';')[0]!;
  });
}

export function call(method: string, path: string, body?: unknown, type = 'application/json') {
  const headers = new Headers({ Cookie: cookie, Origin: origin });
  const sent = body === undefined || typeof body === 'string' ? body : JSON.stringify(body);
  if (sent !== undefined) headers.set('Content-Type', type);
  return handle(new Request(origin + path, { method, headers, body: sent }), env);
}

/** Makes a call that must answer with this status, and reads its JSON when it has some. */
export async function send<T = any>(
  method: string,
  path: string,
  body: unknown,
  status: number,
): Promise<T> {
  const res = await call(method, path, body);
  const text = await res.text();
  expect(res.status, `${method} ${path}: ${text}`).toBe(status);
  expect(res.headers.get('Cache-Control')).toBe('no-store');
  return (res.headers.get('Content-Type')?.includes('json') ? JSON.parse(text) : text) as T;
}

export const today = () => new Date().toISOString().slice(0, 10);
export const daysAhead = (n: number) =>
  new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10);

export const id = expect.stringMatching(
  /^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/,
);
export const time = expect.stringMatching(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{9}Z$/);
