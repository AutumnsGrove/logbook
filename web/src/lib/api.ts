// The one typed client. Components never call fetch.
export type Todo = { id: string; title: string; created_at: string; done_at?: string };

async function send<T>(
  get: typeof fetch,
  url: string,
  body?: unknown,
  method?: 'POST',
): Promise<T> {
  const init: RequestInit | undefined =
    body !== undefined
      ? {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
        }
      : method
        ? { method }
        : undefined;
  const res = await get(url, init);
  if (!res.ok) {
    // A refused request comes with a sentence saying what to do; anything else falls back to the status.
    const why = (await res.text()).trim();
    throw new Error(why || `The server answered ${res.status}.`);
  }
  return (await res.json()) as T;
}

export const listTodos = (get: typeof fetch = fetch) => send<Todo[]>(get, '/api/todos');

export const addTodo = (title: string, get: typeof fetch = fetch) =>
  send<Todo>(get, '/api/todos', { title });

export const setDone = (id: string, done: boolean, get: typeof fetch = fetch) =>
  send<Todo>(get, `/api/todos/${encodeURIComponent(id)}/done`, { done });

export type Habit = {
  id: string;
  title: string;
  per_week: number;
  created_at: string;
  days: string[];
};
export type LastDone = {
  id: string;
  title: string;
  usual_days: number;
  created_at: string;
  days: string[];
};

export const listHabits = (get: typeof fetch = fetch) => send<Habit[]>(get, '/api/habits');

export const addHabit = (title: string, perWeek: number, get: typeof fetch = fetch) =>
  send<Habit>(get, '/api/habits', { title, per_week: perWeek });

export const setHabitDay = (id: string, day: string, done: boolean, get: typeof fetch = fetch) =>
  send<Habit>(get, `/api/habits/${encodeURIComponent(id)}/check`, { day, done });

export const listLastDone = (get: typeof fetch = fetch) => send<LastDone[]>(get, '/api/last-done');

export const addLastDone = (title: string, usualDays: number, get: typeof fetch = fetch) =>
  send<LastDone>(get, '/api/last-done', { title, usual_days: usualDays });

export const setLastDoneDay = (id: string, day: string, done: boolean, get: typeof fetch = fetch) =>
  send<LastDone>(get, `/api/last-done/${encodeURIComponent(id)}/did`, { day, done });

export type PushInfo = { enabled: boolean; public_key?: string };
export type PushSubscriptionJSON = {
  endpoint: string;
  keys: { p256dh: string; auth: string };
};
export type PushReply = { subscribed: boolean };
export type PushSent = { sent: number };

export const pushInfo = (get: typeof fetch = fetch) => send<PushInfo>(get, '/api/push');

// Only the parts the server stores: the browser's toJSON() also carries an expiration time.
export const pushSubscribe = (sub: PushSubscriptionJSON, get: typeof fetch = fetch) =>
  send<PushReply>(get, '/api/push/subscribe', {
    endpoint: sub.endpoint,
    keys: { p256dh: sub.keys.p256dh, auth: sub.keys.auth },
  });

export const pushUnsubscribe = (endpoint: string, get: typeof fetch = fetch) =>
  send<PushReply>(get, '/api/push/unsubscribe', { endpoint });

export const pushTest = (get: typeof fetch = fetch) =>
  send<PushSent>(get, '/api/push/test', undefined, 'POST');
export type UpdateState = {
  installed: boolean;
  pending: boolean;
  available?: { update_available: boolean; latest: string };
  result?: { status: 'ok' | 'failed' | 'skipped'; detail: string };
};

export async function updateState(get: typeof fetch = fetch): Promise<UpdateState> {
  const res = await get('/api/update');
  if (!res.ok) throw new Error(`The server answered ${res.status}.`);
  return (await res.json()) as UpdateState;
}

export async function askUpdate(what: 'check' | 'apply', get: typeof fetch = fetch): Promise<void> {
  const res = await get(`/api/update/${what}`, { method: 'POST' });
  if (!res.ok) throw new Error(`The server answered ${res.status}.`);
}

export function describeUpdate(s: UpdateState): string {
  if (!s.installed) return 'The updater is not installed.';
  if (s.pending) return 'An update is waiting to run.';
  if (s.result?.status === 'failed') return `The last update failed: ${s.result.detail}`;
  if (s.available?.update_available) return 'A new version is available.';
  if (s.available) return 'You have the newest version.';
  return 'Not checked yet.';
}
