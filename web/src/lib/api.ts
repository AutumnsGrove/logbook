// The one typed client. Components never call fetch.
export type Todo = { id: string; title: string; created_at: string; done_at?: string };

async function send<T>(get: typeof fetch, url: string, body?: unknown): Promise<T> {
  const init = body
    ? {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      }
    : undefined;
  const res = await get(url, init);
  if (!res.ok) {
    // A refusal the person can fix comes with a sentence saying how.
    const why = res.status === 400 ? (await res.text()).trim() : '';
    throw new Error(why || `The server answered ${res.status}.`);
  }
  return (await res.json()) as T;
}

export const listTodos = (get: typeof fetch = fetch) => send<Todo[]>(get, '/api/todos');

export const addTodo = (title: string, get: typeof fetch = fetch) =>
  send<Todo>(get, '/api/todos', { title });

export const setDone = (id: string, done: boolean, get: typeof fetch = fetch) =>
  send<Todo>(get, `/api/todos/${encodeURIComponent(id)}/done`, { done });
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
