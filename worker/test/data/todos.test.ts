import { env } from 'cloudflare:workers';
import { describe, expect, it } from 'vitest';
import { call, id, send, time, useEmptyLogbook } from '../client';

useEmptyLogbook();

const add = (title: string, more: object = {}) =>
  send('POST', '/api/todos', { title, ...more }, 201);

describe('to-dos', () => {
  it('are added with only what was said, in the shape of the contract', async () => {
    expect(await send('GET', '/api/todos', undefined, 200)).toStrictEqual([]);
    const made = await add('  Water the plants  ');
    expect(made).toStrictEqual({ id, title: 'Water the plants', created_at: time });
    expect(await send('GET', '/api/todos', undefined, 200)).toStrictEqual([made]);
  });

  it('carry every optional field', async () => {
    const more = {
      due_on: '2031-01-15',
      weight: 3,
      weight_suggested: true,
      pinned: true,
      notes: 'Bring the form\r\nand a pen',
      first_step: ' Find the folder ',
    };
    const made = await add('Post the parcel', more);
    expect(made).toStrictEqual({
      id,
      title: 'Post the parcel',
      created_at: time,
      ...more,
      notes: 'Bring the form\nand a pen',
      first_step: 'Find the folder',
    });
    const cleared = await send(
      'PATCH',
      `/api/todos/${made.id}`,
      { due_on: '', weight: 0, notes: '', first_step: '  ', pinned: false, weight_suggested: false },
      200,
    );
    expect(cleared).toStrictEqual({ id: made.id, title: 'Post the parcel', created_at: made.created_at });
  });

  it('keep what an edit leaves out, and null changes nothing', async () => {
    const made = await add('Post the parcel', { weight: 2, pinned: true });
    const edited = await send('PATCH', `/api/todos/${made.id}`, { title: 'Post it', pinned: null }, 200);
    expect(edited).toStrictEqual({ ...made, title: 'Post it' });
    expect(await send('PATCH', `/api/todos/${made.id}`, {}, 200)).toStrictEqual(edited);
  });

  it('are ticked, keeping the first time, and taken back', async () => {
    const made = await add('Ring the dentist');
    const done = await send('POST', `/api/todos/${made.id}/done`, { done: true }, 200);
    expect(done.done_at).toEqual(time);
    const again = await send('POST', `/api/todos/${made.id}/done`, { done: true }, 200);
    expect(again.done_at).toBe(done.done_at);
    const open = await send('POST', `/api/todos/${made.id}/done`, { done: false }, 200);
    expect(open).toStrictEqual(made);
  });

  it('list open ones oldest first, then the finished most recent first', async () => {
    const [a, b, c, d] = [await add('a'), await add('b'), await add('c'), await add('d')];
    await send('POST', `/api/todos/${a.id}/done`, { done: true }, 200);
    await new Promise((r) => setTimeout(r, 5));
    await send('POST', `/api/todos/${c.id}/done`, { done: true }, 200);
    const list = await send('GET', '/api/todos', undefined, 200);
    expect(list.map((t: any) => t.title)).toStrictEqual([b.title, d.title, c.title, a.title]);
  });

  it('keeps the order of things added in the same instant', async () => {
    const titles = Array.from({ length: 20 }, (_, i) => `thing ${i}`);
    for (const title of titles) await add(title);
    const list = await send('GET', '/api/todos', undefined, 200);
    expect(list.map((t: any) => t.title)).toStrictEqual(titles);
  });

  it('answers what was finished between two times', async () => {
    const made = await add('Post the parcel');
    await send('POST', `/api/todos/${made.id}/done`, { done: true }, 200);
    const hour = 3_600_000;
    const at = (ms: number) => encodeURIComponent(new Date(Date.now() + ms).toISOString());
    const within = await send('GET', `/api/todos/done?since=${at(-hour)}&until=${at(hour)}`, undefined, 200);
    expect(within.map((t: any) => t.id)).toStrictEqual([made.id]);
    const before = await send('GET', `/api/todos/done?since=${at(-2 * hour)}&until=${at(-hour)}`, undefined, 200);
    expect(before).toStrictEqual([]);
    const until = '&until=2031-01-03T00:00:00Z';
    for (const time of ['24:00:00Z', '12:60:00Z', '12:00:60Z', '12:00:00+24:00', '12:00:00-01:60']) {
      const query = `?since=${encodeURIComponent(`2031-01-01T${time}`)}${until}`;
      expect(await send('GET', `/api/todos/done${query}`, undefined, 400)).toBe('Say from when until when.\n');
    }
    await send('GET', `/api/todos/done?since=2031-01-01T23:59:59.999999999-23:59${until}`, undefined, 200);
    for (const bad of ['', '?since=yesterday', `?since=${at(0)}`, `?since=2031-02-30T00:00:00Z&until=${at(0)}`]) {
      expect(await send('GET', `/api/todos/done${bad}`, undefined, 400)).toBe('Say from when until when.\n');
    }
  });

  it('leave a row behind when deleted', async () => {
    const made = await add('Sort the photo box');
    await send('DELETE', `/api/todos/${made.id}`, undefined, 204);
    expect(await send('DELETE', `/api/todos/${made.id}`, undefined, 404)).toBe('That to-do is gone.\n');
    expect(await send('GET', '/api/todos', undefined, 200)).toStrictEqual([]);
    const row = await env.DB.prepare('SELECT deleted_at, origin FROM todos').first();
    expect(row).toStrictEqual({ deleted_at: time, origin: id });
  });

  it('refuse bad values in the words the board uses', async () => {
    const made = await add('Call the plumber');
    const title = 'Give it a title of up to 500 characters, on one line.\n';
    for (const bad of [{}, { title: ' ' }, { title: 'two\nlines' }, { title: 'a'.repeat(501) }]) {
      expect(await send('POST', '/api/todos', bad, 400)).toBe(title);
    }
    const patch = (body: object) => send('PATCH', `/api/todos/${made.id}`, body, 400);
    expect(await patch({ weight: 9 })).toBe('A weight is light, medium or heavy.\n');
    expect(await patch({ due_on: '2031-02-30' })).toBe('Pick a real day, or no date.\n');
    expect(await patch({ notes: 'a'.repeat(2001) })).toBe('Notes can be up to 2000 characters.\n');
    await add('a'.repeat(500));
    // Nothing was changed by the refused edits.
    expect((await send('GET', '/api/todos', undefined, 200))[0]).toStrictEqual(made);
  });

  it('refuses a body that is not the expected JSON', async () => {
    const post = async (body: string, type?: string) =>
      (await call('POST', '/api/todos', body, type)).status;
    expect(await post('{')).toBe(400);
    expect(await post('[]')).toBe(400);
    expect(await post('{"title":"a","id":"x"}')).toBe(400);
    expect(await post('{"title":5}')).toBe(400);
    expect(await post('{"title":"a","weight":1.5}')).toBe(400);
    expect(await post('{"title":"a","pinned":"yes"}')).toBe(400);
    expect(await post('{"title":"a"}', 'text/plain')).toBe(415);
    expect(await post(`{"title":"${'a'.repeat(9000)}"}`)).toBe(413);
    expect(await post('{"title":"a"}', 'application/json; charset=utf-8')).toBe(201);
  });

  it('answers 404 for one that is not there', async () => {
    const gone = 'That to-do is gone.\n';
    expect(await send('PATCH', '/api/todos/nope', { weight: 1 }, 404)).toBe(gone);
    expect(await send('POST', '/api/todos/nope/done', { done: true }, 404)).toBe(gone);
    expect(await send('POST', '/api/todos/nope/done', {}, 400)).toBe('Say whether it is done.\n');
  });

  it('knows a wrong method from an unknown path', async () => {
    expect((await call('PUT', '/api/todos', {})).status).toBe(405);
    expect((await call('GET', '/api/todos/x')).status).toBe(405);
    expect((await call('GET', '/api/nothing')).status).toBe(404);
    expect((await call('HEAD', '/api/todos')).status).toBe(200);
  });
});
