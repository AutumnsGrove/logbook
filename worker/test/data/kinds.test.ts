import { describe, expect, it } from 'vitest';
import { call, daysAhead, id, send, time, today, useEmptyLogbook } from '../client';

useEmptyLogbook();

const badDay = 'Pick a real day that is not in the future.\n';

describe('habits', () => {
  const add = () => send('POST', '/api/habits', { title: ' Drink water ', per_week: 7 }, 201);

  it('count a day once and take it back', async () => {
    const habit = await add();
    expect(habit).toStrictEqual({ id, title: 'Drink water', per_week: 7, created_at: time, days: [] });
    const check = (day: string, done: boolean) =>
      send('POST', `/api/habits/${habit.id}/check`, { day, done }, 200);
    await check(today(), true);
    expect((await check(today(), true)).days).toStrictEqual([today()]);
    expect((await check('2020-02-29', true)).days).toStrictEqual(['2020-02-29', today()]);
    // A phone already on tomorrow.
    expect((await check(daysAhead(1), true)).days).toHaveLength(3);
    expect((await send('GET', '/api/habits', undefined, 200))[0].days).toHaveLength(3);
    await check(daysAhead(1), false);
    await check('2020-02-29', false);
    expect((await check(today(), false)).days).toStrictEqual([]);
  });

  it('change only what is sent', async () => {
    const habit = await add();
    const path = `/api/habits/${habit.id}`;
    expect(await send('PATCH', path, { per_week: 3 }, 200)).toStrictEqual({ ...habit, per_week: 3 });
    expect((await send('PATCH', path, { title: 'Water' }, 200)).per_week).toBe(3);
    expect(await send('PATCH', path, {}, 400)).toBe('Nothing to change.\n');
    expect(await send('PATCH', path, { per_week: 8 }, 400)).toBe('A habit is done 1 to 7 times a week.\n');
  });

  it('are deleted', async () => {
    const habit = await add();
    await send('DELETE', `/api/habits/${habit.id}`, undefined, 204);
    const gone = 'That habit is gone.\n';
    expect(await send('DELETE', `/api/habits/${habit.id}`, undefined, 404)).toBe(gone);
    expect(await send('PATCH', `/api/habits/${habit.id}`, { per_week: 3 }, 404)).toBe(gone);
    expect(await send('POST', `/api/habits/${habit.id}/check`, { day: today(), done: true }, 404)).toBe(gone);
    expect(await send('GET', '/api/habits', undefined, 200)).toStrictEqual([]);
  });

  it('refuse bad values', async () => {
    const habit = await add();
    const post = (body: object) => send('POST', '/api/habits', body, 400);
    expect(await post({ title: 'Stretch' })).toBe('Say how many times a week, 1 to 7.\n');
    expect(await post({ title: 'Stretch', per_week: 0 })).toBe('A habit is done 1 to 7 times a week.\n');
    await post({ title: ' ', per_week: 5 });
    await post({ title: 'Stretch', per_week: 5, id: 'x' });
    const check = (body: object) => send('POST', `/api/habits/${habit.id}/check`, body, 400);
    expect(await check({ day: today() })).toBe('Say whether it is done.\n');
    for (const day of ['yesterday', '2021-2-3', '2021-02-30', daysAhead(3)]) {
      expect(await check({ day, done: true })).toBe(badDay);
    }
    expect((await call('POST', '/api/habits', '{}', 'text/plain')).status).toBe(415);
  });
});

describe('last done', () => {
  const add = (body: object = { title: 'Water the plants', usual_days: 5 }) =>
    send('POST', '/api/last-done', body, 201);

  it('records a day once and takes it back', async () => {
    const item = await add();
    expect(item).toStrictEqual({ id, title: 'Water the plants', usual_days: 5, created_at: time, days: [] });
    const did = (done: boolean) =>
      send('POST', `/api/last-done/${item.id}/did`, { day: today(), done }, 200);
    await did(true);
    expect((await did(true)).days).toStrictEqual([today()]);
    expect((await send('GET', '/api/last-done', undefined, 200))[0].days).toStrictEqual([today()]);
    expect((await did(false)).days).toStrictEqual([]);
  });

  it('may have no usual gap, and changes only what is sent', async () => {
    const item = await add({ title: 'Sort the photo box' });
    expect(item.usual_days).toBe(0);
    const path = `/api/last-done/${item.id}`;
    expect(await send('PATCH', path, { usual_days: 30 }, 200)).toStrictEqual({ ...item, usual_days: 30 });
    expect((await send('PATCH', path, { title: 'Sort photos' }, 200)).usual_days).toBe(30);
    expect(await send('PATCH', path, {}, 400)).toBe('Nothing to change.\n');
  });

  it('is deleted, and refuses bad values', async () => {
    const item = await add();
    const gap = 'The usual gap is 0 to 3650 days.\n';
    for (const usual_days of [-1, 3651]) {
      expect(await send('POST', '/api/last-done', { title: 'Descale', usual_days }, 400)).toBe(gap);
      expect(await send('PATCH', `/api/last-done/${item.id}`, { usual_days }, 400)).toBe(gap);
    }
    await send('POST', '/api/last-done', { title: '', usual_days: 5 }, 400);
    await send('POST', `/api/last-done/${item.id}/did`, { day: 'soon', done: true }, 400);
    await send('DELETE', `/api/last-done/${item.id}`, undefined, 204);
    const gone = 'That item is gone.\n';
    expect(await send('DELETE', `/api/last-done/${item.id}`, undefined, 404)).toBe(gone);
    expect(await send('POST', `/api/last-done/${item.id}/did`, { day: today(), done: true }, 404)).toBe(gone);
    expect(await send('PATCH', `/api/last-done/${item.id}`, { usual_days: 1 }, 404)).toBe(gone);
  });
});
