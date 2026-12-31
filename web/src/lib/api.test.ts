import { describe, expect, it } from 'vitest';
import {
  addHabit,
  addLastDone,
  addTodo,
  askUpdate,
  describeUpdate,
  listHabits,
  listLastDone,
  listTodos,
  pushInfo,
  pushSubscribe,
  pushTest,
  pushUnsubscribe,
  setDone,
  setHabitDay,
  setLastDoneDay,
  updateState,
  addEntry,
  addGoal,
  addMood,
  addStep,
  backupState,
  createTodo,
  deleteEntry,
  deleteGoal,
  deleteHabit,
  deleteLastDone,
  deleteStep,
  deleteTodo,
  doneBetween,
  editGoal,
  editHabit,
  editLastDone,
  editTodo,
  getCheckin,
  getSettings,
  listGoals,
  listMoods,
  saveCheckin,
  saveSettings,
  setStep,
  type Settings,
} from './api';

const answer = (status: number, body = '{}') =>
  (async () => new Response(body, { status })) as typeof fetch;

describe('updates', () => {
  const on = { installed: true, pending: false };
  it('says what the watcher said', () => {
    expect(describeUpdate({ installed: false, pending: false })).toBe(
      'The updater is not installed.',
    );
    expect(describeUpdate({ ...on, pending: true })).toBe('An update is waiting to run.');
    expect(describeUpdate({ ...on, result: { status: 'failed', detail: 'no disk' } })).toBe(
      'The last update failed: no disk',
    );
    expect(describeUpdate({ ...on, available: { update_available: true, latest: 'b' } })).toBe(
      'A new version is available.',
    );
    expect(describeUpdate(on)).toBe('Not checked yet.');
  });

  it('reads the state and reports a refusal', async () => {
    await expect(updateState(answer(200, '{"installed":true}'))).resolves.toEqual({
      installed: true,
    });
    await expect(updateState(answer(500))).rejects.toThrow('500');
    await expect(askUpdate('check', answer(202, ''))).resolves.toBeUndefined();
    await expect(askUpdate('apply', answer(403))).rejects.toThrow('403');
  });
});

describe('to-dos', () => {
  const seen: [string, RequestInit | undefined][] = [];
  const get = (status: number, body: string) =>
    (async (url: string, init?: RequestInit) => {
      seen.push([url, init]);
      return new Response(body, { status });
    }) as typeof fetch;

  it('lists, adds and ticks off', async () => {
    await expect(listTodos(get(200, '[]'))).resolves.toEqual([]);
    await addTodo('Water', get(201, '{"id":"1"}'));
    await setDone('a/b', true, get(200, '{"id":"a/b"}'));
    expect(seen.map(([url]) => url)).toEqual(['/api/todos', '/api/todos', '/api/todos/a%2Fb/done']);
    expect(seen[1]?.[1]?.body).toBe('{"title":"Water"}');
    expect(seen[2]?.[1]?.body).toBe('{"done":true}');
  });

  it('passes on what the server refused', async () => {
    await expect(addTodo('x', get(400, 'Give it a title.\n'))).rejects.toThrow('Give it a title.');
    await expect(listTodos(get(500, ''))).rejects.toThrow('500');
  });
});

describe('habits and last done', () => {
  const seen: [string, RequestInit | undefined][] = [];
  const get = (status: number, body: string) =>
    (async (url: string, init?: RequestInit) => {
      seen.push([url, init]);
      return new Response(body, { status });
    }) as typeof fetch;

  it('lists, adds and ticks a habit', async () => {
    await expect(listHabits(get(200, '[]'))).resolves.toEqual([]);
    await addHabit('Drink water', 7, get(201, '{"id":"h1","days":[]}'));
    await setHabitDay('a/b', '2026-12-31', true, get(200, '{"id":"a/b","days":["2026-12-31"]}'));
    expect(seen.map(([url]) => url)).toEqual([
      '/api/habits',
      '/api/habits',
      '/api/habits/a%2Fb/check',
    ]);
    expect(seen[1]?.[1]?.body).toBe('{"title":"Drink water","per_week":7}');
    expect(seen[2]?.[1]?.body).toBe('{"day":"2026-12-31","done":true}');
  });

  it('lists, adds and marks last done', async () => {
    seen.length = 0;
    await expect(listLastDone(get(200, '[]'))).resolves.toEqual([]);
    await addLastDone('Water the plants', 5, get(201, '{"id":"l1","days":[]}'));
    await setLastDoneDay('l1', '2026-12-31', false, get(200, '{"id":"l1","days":[]}'));
    expect(seen.map(([url]) => url)).toEqual([
      '/api/last-done',
      '/api/last-done',
      '/api/last-done/l1/did',
    ]);
    expect(seen[1]?.[1]?.body).toBe('{"title":"Water the plants","usual_days":5}');
    expect(seen[2]?.[1]?.body).toBe('{"day":"2026-12-31","done":false}');
  });

  it('passes on a refusal sentence', async () => {
    await expect(
      addHabit('x', 9, get(400, 'A habit is done 1 to 7 times a week.\n')),
    ).rejects.toThrow('A habit is done 1 to 7 times a week.');
  });
});

describe('notifications', () => {
  const seen: [string, RequestInit | undefined][] = [];
  const get = (status: number, body: string) =>
    (async (url: string, init?: RequestInit) => {
      seen.push([url, init]);
      return new Response(body, { status });
    }) as typeof fetch;

  it('reads whether the server has a key', async () => {
    await expect(pushInfo(get(200, '{"enabled":true,"public_key":"pub"}'))).resolves.toEqual({
      enabled: true,
      public_key: 'pub',
    });
  });

  it('sends only the endpoint and keys the server stores', async () => {
    seen.length = 0;
    await pushSubscribe(
      { endpoint: 'https://push.example/a', keys: { p256dh: 'k', auth: 'a' } },
      get(201, '{"subscribed":true}'),
    );
    await pushUnsubscribe('https://push.example/a', get(200, '{"subscribed":false}'));
    await expect(pushTest(get(200, '{"sent":1}'))).resolves.toEqual({ sent: 1 });
    expect(seen.map(([url]) => url)).toEqual([
      '/api/push/subscribe',
      '/api/push/unsubscribe',
      '/api/push/test',
    ]);
    expect(seen[0]?.[1]?.body).toBe(
      '{"endpoint":"https://push.example/a","keys":{"p256dh":"k","auth":"a"}}',
    );
    expect(seen[1]?.[1]?.body).toBe('{"endpoint":"https://push.example/a"}');
    expect(seen[2]?.[1]?.method).toBe('POST');
  });

  it('passes on a refusal sentence', async () => {
    await expect(pushTest(get(502, 'Could not reach the push service.\n'))).rejects.toThrow(
      'Could not reach the push service.',
    );
  });
});

describe('the rest of the pitch', () => {
  const seen: [string, RequestInit | undefined][] = [];
  const get = (status: number, body: string | null = '{}') =>
    (async (url: string, init?: RequestInit) => {
      seen.push([url, init]);
      return new Response(body, { status });
    }) as typeof fetch;
  const calls = () => seen.map(([url, init]) => `${init?.method ?? 'GET'} ${url}`);

  it('edits and deletes with the right verbs, and reads an empty reply', async () => {
    seen.length = 0;
    await createTodo({ title: 'a', weight: 2 }, get(201));
    await editTodo('a/b', { pinned: true }, get(200));
    await expect(deleteTodo('1', get(204, null))).resolves.toBeUndefined();
    await editHabit('h', { per_week: 3 }, get(200));
    await deleteHabit('h', get(204, null));
    await editLastDone('l', { usual_days: 0 }, get(200));
    await deleteLastDone('l', get(204, null));
    expect(calls()).toEqual([
      'POST /api/todos',
      'PATCH /api/todos/a%2Fb',
      'DELETE /api/todos/1',
      'PATCH /api/habits/h',
      'DELETE /api/habits/h',
      'PATCH /api/last-done/l',
      'DELETE /api/last-done/l',
    ]);
    expect(seen[1]?.[1]?.body).toBe('{"pinned":true}');
  });

  it('asks for a span of days', async () => {
    seen.length = 0;
    await doneBetween(new Date('2031-01-01T00:00:00Z'), new Date('2031-02-01T00:00:00Z'), get(200));
    await listMoods('2031-01-01', '2031-01-31', get(200));
    expect(calls()).toEqual([
      'GET /api/todos/done?since=2031-01-01T00%3A00%3A00.000Z&until=2031-02-01T00%3A00%3A00.000Z',
      'GET /api/moods?from=2031-01-01&to=2031-01-31',
    ]);
  });

  it('works goals, check-ins and settings', async () => {
    seen.length = 0;
    await listGoals(get(200, '[]'));
    await addGoal({ kind: 'project', title: 'x' }, get(201));
    await editGoal('g', { note: 'n' }, get(200));
    await addEntry('g', 'did', '2031-01-01', get(201));
    await deleteEntry('g', 'e', get(200));
    await addStep('g', 's', get(201));
    await setStep('g', 's', true, get(200));
    await deleteStep('g', 's', get(200));
    await deleteGoal('g', get(204, null));
    await addMood('2031-01-01', 4.5, get(201));
    await getCheckin('2031-01', get(200));
    await saveCheckin('2031-01', 'n', get(200));
    await getSettings(get(200));
    await saveSettings({ accent: 'ink' } as Settings, get(200));
    await backupState(get(200));
    expect(calls()).toEqual([
      'GET /api/goals',
      'POST /api/goals',
      'PATCH /api/goals/g',
      'POST /api/goals/g/entries',
      'DELETE /api/goals/g/entries/e',
      'POST /api/goals/g/steps',
      'POST /api/goals/g/steps/s',
      'DELETE /api/goals/g/steps/s',
      'DELETE /api/goals/g',
      'POST /api/moods',
      'GET /api/checkins/2031-01',
      'PUT /api/checkins/2031-01',
      'GET /api/settings',
      'PUT /api/settings',
      'GET /api/backup',
    ]);
  });
});
