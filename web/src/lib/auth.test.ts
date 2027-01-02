import { describe, expect, it } from 'vitest';
import {
  askUpdate,
  listTodos,
  login,
  logout,
  me,
  SignedOut,
  updateState,
  whenSignedOut,
} from './api';

const answer = (status: number, body = '') =>
  (async () => new Response(status === 204 ? null : body, { status })) as typeof fetch;

describe('signing in on the hosted copy', () => {
  it('tells a signed-out answer apart from other refusals', async () => {
    await expect(listTodos(answer(401, 'Sign in first.\n'))).rejects.toBeInstanceOf(SignedOut);
    await expect(listTodos(answer(500))).rejects.not.toBeInstanceOf(SignedOut);
  });

  it('reports every lapsed session, whichever call meets it', async () => {
    let lapses = 0;
    whenSignedOut(() => lapses++);
    const lapsed = answer(401, 'Sign in first.');
    for (const call of [
      () => listTodos(lapsed),
      () => updateState(lapsed),
      () => askUpdate('check', lapsed),
      () => logout(lapsed),
    ]) {
      await expect(call()).rejects.toBeInstanceOf(SignedOut);
    }
    expect(lapses).toBe(4);
    // A wrong password is not a session ending.
    await expect(login('x', lapsed)).rejects.toThrow();
    expect(lapses).toBe(4);
    whenSignedOut(() => {});
  });

  it('posts the password as JSON', async () => {
    let sent: [string, RequestInit | undefined] | undefined;
    const get = (async (url: string, init?: RequestInit) => {
      sent = [url, init];
      return new Response('{"signed_in":true}');
    }) as typeof fetch;
    await login('made up', get);
    expect(sent?.[0]).toBe('/api/login');
    expect(sent?.[1]?.method).toBe('POST');
    expect(sent?.[1]?.body).toBe('{"password":"made up"}');
  });

  it('keeps the words of a refused password', async () => {
    await expect(login('x', answer(401, 'That is not the password.\n'))).rejects.toThrow(
      'That is not the password.',
    );
  });

  it('logs out, and asks whether it is signed in', async () => {
    await expect(logout(answer(204))).resolves.toBeUndefined();
    await expect(me(answer(200, '{"signed_in":true}'))).resolves.toStrictEqual({ signed_in: true });
  });
});
