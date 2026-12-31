import { describe, expect, it } from 'vitest';
import {
  addTodo,
  askUpdate,
  describeUpdate,
  listTodos,
  pushInfo,
  pushSubscribe,
  pushTest,
  pushUnsubscribe,
  setDone,
  updateState,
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
