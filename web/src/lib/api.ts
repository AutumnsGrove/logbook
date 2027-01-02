// The one typed client. Components never call fetch.
export type TodoFields = {
  title?: string;
  due_on?: string;
  weight?: number;
  weight_suggested?: boolean;
  pinned?: boolean;
  notes?: string;
  first_step?: string;
};
export type Todo = TodoFields & {
  id: string;
  title: string;
  created_at: string;
  done_at?: string;
};

/** A 401: only the hosted copy answers it, and the app then shows its sign-in screen. */
export class SignedOut extends Error {}

let lapsed = () => {};

/** Called on any 401 that means the session is over, so no screen has to notice for itself. */
export const whenSignedOut = (tell: () => void) => {
  lapsed = tell;
};

function signedOut(why: string): SignedOut {
  lapsed();
  return new SignedOut(why);
}

type Method = 'POST' | 'PUT' | 'PATCH' | 'DELETE';

async function send<T>(
  get: typeof fetch,
  url: string,
  body?: unknown,
  method?: Method,
): Promise<T> {
  const init: RequestInit | undefined =
    body !== undefined
      ? {
          method: method ?? 'POST',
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
    const said = why || `The server answered ${res.status}.`;
    // A 401 from the login itself is a wrong password, not a session that ended.
    if (res.status === 401 && url !== '/api/login') throw signedOut(said);
    throw new Error(said);
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

const part = encodeURIComponent;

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
// The hosted copy's one-password login (docs/HOSTED.md). The installs on a machine have none.
export const login = (password: string, get: typeof fetch = fetch) =>
  send<{ signed_in: boolean }>(get, '/api/login', { password });

export const logout = (get: typeof fetch = fetch) =>
  send<void>(get, '/api/logout', undefined, 'POST');

export const me = (get: typeof fetch = fetch) => send<{ signed_in: boolean }>(get, '/api/me');

export type UpdateState = {
  /** True on the hosted copy, which is deployed for you and has a login. */
  hosted?: boolean;
  installed: boolean;
  pending: boolean;
  available?: { update_available: boolean; latest: string };
  result?: { status: 'ok' | 'failed' | 'skipped'; detail: string };
};

// The update routes keep their own words for a refusal (docs/API.md).
function checkUpdate(res: Response): void {
  const said = `The server answered ${res.status}.`;
  if (res.status === 401) throw signedOut(said);
  if (!res.ok) throw new Error(said);
}

export async function updateState(get: typeof fetch = fetch): Promise<UpdateState> {
  const res = await get('/api/update');
  checkUpdate(res);
  return (await res.json()) as UpdateState;
}

export async function askUpdate(what: 'check' | 'apply', get: typeof fetch = fetch): Promise<void> {
  const res = await get(`/api/update/${what}`, { method: 'POST' });
  checkUpdate(res);
}

export function describeUpdate(s: UpdateState): string {
  if (s.hosted) return 'This copy updates itself.';
  if (!s.installed) return 'The updater is not installed.';
  if (s.pending) return 'An update is waiting to run.';
  if (s.result?.status === 'failed') return `The last update failed: ${s.result.detail}`;
  if (s.available?.update_available) return 'A new version is available.';
  if (s.available) return 'You have the newest version.';
  return 'Not checked yet.';
}

export const createTodo = (fields: TodoFields & { title: string }, get: typeof fetch = fetch) =>
  send<Todo>(get, '/api/todos', fields);

export const editTodo = (id: string, fields: TodoFields, get: typeof fetch = fetch) =>
  send<Todo>(get, `/api/todos/${part(id)}`, fields, 'PATCH');

export const deleteTodo = (id: string, get: typeof fetch = fetch) =>
  send<void>(get, `/api/todos/${part(id)}`, undefined, 'DELETE');

export const doneBetween = (since: Date, until: Date, get: typeof fetch = fetch) =>
  send<Todo[]>(
    get,
    `/api/todos/done?since=${part(since.toISOString())}&until=${part(until.toISOString())}`,
  );

export const editHabit = (
  id: string,
  fields: { title?: string; per_week?: number },
  get: typeof fetch = fetch,
) => send<Habit>(get, `/api/habits/${part(id)}`, fields, 'PATCH');

export const deleteHabit = (id: string, get: typeof fetch = fetch) =>
  send<void>(get, `/api/habits/${part(id)}`, undefined, 'DELETE');

export const editLastDone = (
  id: string,
  fields: { title?: string; usual_days?: number },
  get: typeof fetch = fetch,
) => send<LastDone>(get, `/api/last-done/${part(id)}`, fields, 'PATCH');

export const deleteLastDone = (id: string, get: typeof fetch = fetch) =>
  send<void>(get, `/api/last-done/${part(id)}`, undefined, 'DELETE');

export type Mood = { id: string; day: string; value: number; created_at: string };

export const listMoods = (from: string, to: string, get: typeof fetch = fetch) =>
  send<Mood[]>(get, `/api/moods?from=${part(from)}&to=${part(to)}`);

export const addMood = (day: string, value: number, get: typeof fetch = fetch) =>
  send<Mood>(get, '/api/moods', { day, value });

export type GoalKind = 'yearly' | 'project';
export type Step = { id: string; title: string; done_at?: string };
export type Entry = { id: string; title: string; day: string };
export type Goal = {
  id: string;
  kind: GoalKind;
  title: string;
  year?: number;
  note?: string;
  loop: string[];
  steps: Step[];
  entries: Entry[];
  created_at: string;
};
export type NewGoal = {
  kind: GoalKind;
  title: string;
  year?: number;
  note?: string;
  loop?: string[];
  steps?: string[];
};

export const listGoals = (get: typeof fetch = fetch) => send<Goal[]>(get, '/api/goals');

export const addGoal = (goal: NewGoal, get: typeof fetch = fetch) =>
  send<Goal>(get, '/api/goals', goal);

export const editGoal = (
  id: string,
  fields: { title?: string; note?: string; loop?: string[] },
  get: typeof fetch = fetch,
) => send<Goal>(get, `/api/goals/${part(id)}`, fields, 'PATCH');

export const deleteGoal = (id: string, get: typeof fetch = fetch) =>
  send<void>(get, `/api/goals/${part(id)}`, undefined, 'DELETE');

export const addEntry = (id: string, title: string, day: string, get: typeof fetch = fetch) =>
  send<Goal>(get, `/api/goals/${part(id)}/entries`, { title, day });

export const deleteEntry = (id: string, entry: string, get: typeof fetch = fetch) =>
  send<Goal>(get, `/api/goals/${part(id)}/entries/${part(entry)}`, undefined, 'DELETE');

export const addStep = (id: string, title: string, get: typeof fetch = fetch) =>
  send<Goal>(get, `/api/goals/${part(id)}/steps`, { title });

export const setStep = (id: string, step: string, done: boolean, get: typeof fetch = fetch) =>
  send<Goal>(get, `/api/goals/${part(id)}/steps/${part(step)}`, { done });

export const deleteStep = (id: string, step: string, get: typeof fetch = fetch) =>
  send<Goal>(get, `/api/goals/${part(id)}/steps/${part(step)}`, undefined, 'DELETE');

export type Checkin = { month: string; note: string; saved_at?: string };

export const getCheckin = (month: string, get: typeof fetch = fetch) =>
  send<Checkin>(get, `/api/checkins/${part(month)}`);

export const saveCheckin = (month: string, note: string, get: typeof fetch = fetch) =>
  send<Checkin>(get, `/api/checkins/${part(month)}`, { note }, 'PUT');

export type Appearance = 'light' | 'dark' | 'auto';
export type Accent = 'ink' | 'indigo' | 'violet' | 'teal' | 'coral' | 'amber';
export type WidgetName =
  'pinned' | 'week' | 'first' | 'today' | 'again' | 'suggestion' | 'goal' | 'checkin' | 'mood';
export type Settings = {
  appearance: Appearance;
  accent: Accent;
  suggest_weights: boolean;
  mood_on_open: boolean;
  reminders: boolean;
  quiet_from: string;
  quiet_to: string;
  timezone: string;
  widgets: WidgetName[];
  use_model: boolean;
};

export const getSettings = (get: typeof fetch = fetch) => send<Settings>(get, '/api/settings');

export const saveSettings = (settings: Settings, get: typeof fetch = fetch) =>
  send<Settings>(get, '/api/settings', settings, 'PUT');

export type Backup = { last?: string };

export const backupState = (get: typeof fetch = fetch) => send<Backup>(get, '/api/backup');

export type ModelStatus = {
  configured: boolean;
  on: boolean;
  paused: boolean;
  spent_usd: number;
  cap_usd: number;
  chat_model?: string;
  decision_model?: string;
};
export type Reading = { needs_questions: boolean; weight: number };
export type Turn = { who: 'you' | 'app'; text: string };
export type Draft = {
  question: string;
  title: string;
  first_step?: string;
  notes?: string;
};

export const assistStatus = (get: typeof fetch = fetch) => send<ModelStatus>(get, '/api/assist');

export const assistRead = (text: string, today: string, get: typeof fetch = fetch) =>
  send<Reading>(get, '/api/assist/read', { text, today });

export const assistInterview = (today: string, turns: Turn[], get: typeof fetch = fetch) =>
  send<Draft>(get, '/api/assist/interview', { today, turns });
