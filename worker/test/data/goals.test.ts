import { describe, expect, it } from 'vitest';
import { id, send, time, today, useEmptyLogbook } from '../client';

useEmptyLogbook();

const bread = {
  kind: 'yearly',
  title: 'Bake more bread',
  year: 2031,
  loop: ['Try a loaf', 'Bake it again'],
  steps: ['Buy flour', 'Find a tin'],
};
const add = (body: object = bread) => send('POST', '/api/goals', body, 201);

describe('goals', () => {
  it('start with their loop and steps, in order, with no score', async () => {
    const goal = await add();
    expect(goal).toStrictEqual({
      id,
      kind: 'yearly',
      title: 'Bake more bread',
      year: 2031,
      loop: ['Try a loaf', 'Bake it again'],
      steps: [
        { id, title: 'Buy flour' },
        { id, title: 'Find a tin' },
      ],
      entries: [],
      created_at: time,
    });
    expect(await send('GET', '/api/goals', undefined, 200)).toStrictEqual([goal]);
  });

  it('that are projects have no year', async () => {
    const goal = await add({ kind: 'project', title: 'garden plans', year: 2031, note: 'beds' });
    expect(goal).toStrictEqual({
      id,
      kind: 'project',
      title: 'garden plans',
      note: 'beds',
      loop: [],
      steps: [],
      entries: [],
      created_at: time,
    });
  });

  it('change only what is sent', async () => {
    const goal = await add();
    const path = `/api/goals/${goal.id}`;
    const noted = await send('PATCH', path, { note: 'why not', loop: null }, 200);
    expect(noted).toStrictEqual({ ...goal, note: 'why not' });
    const looped = await send('PATCH', path, { loop: [], title: 'Bake', note: '' }, 200);
    expect(looped).toStrictEqual({ ...goal, title: 'Bake', loop: [] });
  });

  it('keep entries newest first and take one back', async () => {
    const goal = await add();
    const log = (title: string, day: string) =>
      send('POST', `/api/goals/${goal.id}/entries`, { title, day }, 201);
    await log('older', '2020-01-01');
    await log('first today', today());
    const after = await log('second today', today());
    expect(after.entries.map((e: any) => e.title)).toStrictEqual(['second today', 'first today', 'older']);
    expect(after.entries[2]).toStrictEqual({ id, title: 'older', day: '2020-01-01' });
    const path = `/api/goals/${goal.id}/entries/${after.entries[0].id}`;
    expect((await send('DELETE', path, undefined, 200)).entries).toHaveLength(2);
    expect(await send('DELETE', path, undefined, 404)).toBe('That entry is gone.\n');
  });

  it('add, tick and remove steps', async () => {
    const goal = await add();
    const steps = `/api/goals/${goal.id}/steps`;
    expect((await send('POST', steps, { title: 'Proof it' }, 201)).steps).toHaveLength(3);
    const step = `${steps}/${goal.steps[0].id}`;
    const ticked = await send('POST', step, { done: true }, 200);
    expect(ticked.steps[0]).toStrictEqual({ ...goal.steps[0], done_at: time });
    expect((await send('POST', step, { done: true }, 200)).steps[0]).toStrictEqual(ticked.steps[0]);
    expect((await send('POST', step, { done: false }, 200)).steps[0]).toStrictEqual(goal.steps[0]);
    expect(await send('POST', step, {}, 400)).toBe('Say whether it is done.\n');
    expect((await send('DELETE', step, undefined, 200)).steps).toHaveLength(2);
    expect(await send('DELETE', step, undefined, 404)).toBe('That step is gone.\n');
    expect(await send('POST', step, { done: true }, 404)).toBe('That step is gone.\n');
  });

  it('hold at most a hundred steps and twelve in a loop', async () => {
    const many = Array.from({ length: 100 }, (_, i) => `step ${i}`);
    const goal = await add({ ...bread, steps: many });
    expect(goal.steps.map((s: any) => s.title)).toStrictEqual(many);
    expect(await send('POST', `/api/goals/${goal.id}/steps`, { title: 'one more' }, 400)).toBe(
      'This goal has all the steps it can hold.\n',
    );
    const over = await send('POST', '/api/goals', { ...bread, loop: many.slice(0, 13) }, 400);
    expect(over).toBe('That is more than 12. Trim the list.\n');
  });

  it('are deleted, and then nothing can be hung on them', async () => {
    const goal = await add();
    await send('DELETE', `/api/goals/${goal.id}`, undefined, 204);
    const gone = 'That goal is gone.\n';
    expect(await send('DELETE', `/api/goals/${goal.id}`, undefined, 404)).toBe(gone);
    expect(await send('PATCH', `/api/goals/${goal.id}`, { title: 'x' }, 404)).toBe(gone);
    expect(await send('POST', `/api/goals/${goal.id}/entries`, { title: 'x', day: today() }, 404)).toBe(gone);
    expect(await send('POST', `/api/goals/${goal.id}/steps`, { title: 'x' }, 404)).toBe(gone);
    expect(await send('DELETE', `/api/goals/${goal.id}/steps/${goal.steps[0].id}`, undefined, 404)).toBe(gone);
    expect(await send('GET', '/api/goals', undefined, 200)).toStrictEqual([]);
  });

  it('refuse bad values', async () => {
    const post = (body: object) => send('POST', '/api/goals', body, 400);
    expect(await post({ title: 'x' })).toBe('A goal is yearly or a project.\n');
    expect(await post({ kind: 'yearly', title: 'x' })).toBe('Pick the year for this goal.\n');
    await post({ ...bread, title: ' ' });
    await post({ ...bread, steps: [''] });
    await post({ ...bread, loop: [5] });
    await post({ ...bread, loop: 'round' });
    await post({ ...bread, score: 1 });
    expect(await send('GET', '/api/goals', undefined, 200)).toStrictEqual([]);
  });
});
