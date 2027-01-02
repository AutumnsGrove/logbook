// Habits and last-done items: two kinds of thing with a title, a number and the days it was done.
import { readFields } from '../body';
import { cleanDay, cleanTitle, stamp } from '../clean';
import type { Env } from '../env';
import { installId, newId } from '../ids';
import { invalid, missing } from '../refused';
import { created, noContent, ok, type Route } from '../router';
import { assignments, softDelete } from './shared';

type Kind = {
  path: string;
  /** Where a day is ticked, under an item's path. */
  tick: string;
  table: 'habits' | 'last_dones';
  number: 'per_week' | 'usual_days';
  days: { table: string; item: string; day: string; ownId: boolean };
  range: [number, number];
  outOfRange: string;
  /** What a new item without a number gets, or why one is needed. */
  without: number | string;
  gone: string;
};

const habits: Kind = {
  path: '/api/habits',
  tick: 'check',
  table: 'habits',
  number: 'per_week',
  days: { table: 'habit_checks', item: 'habit_id', day: 'day', ownId: false },
  range: [1, 7],
  outOfRange: 'A habit is done 1 to 7 times a week.',
  without: 'Say how many times a week, 1 to 7.',
  gone: 'That habit is gone.',
};

const lastDones: Kind = {
  path: '/api/last-done',
  tick: 'did',
  table: 'last_dones',
  number: 'usual_days',
  days: { table: 'last_done_events', item: 'item_id', day: 'done_on', ownId: true },
  range: [0, 3650],
  outOfRange: 'The usual gap is 0 to 3650 days.',
  without: 0,
  gone: 'That item is gone.',
};

type Row = { id: string; title: string; number: number; created_at: string };

const item = (kind: Kind, row: Row, days: string[]) => ({
  id: row.id,
  title: row.title,
  [kind.number]: row.number,
  created_at: row.created_at,
  days,
});

const columns = (kind: Kind) => `id, title, ${kind.number} AS number, created_at`;

/** Every live item with its days, or just the one with this id. */
async function read(env: Env, kind: Kind, id = '') {
  const { table, item: owner, day } = kind.days;
  const [items, days] = await env.DB.batch<any>([
    env.DB.prepare(
      `SELECT ${columns(kind)} FROM ${kind.table}
       WHERE deleted_at IS NULL AND (?1 = '' OR id = ?1) ORDER BY created_at, id`,
    ).bind(id),
    env.DB.prepare(
      `SELECT ${owner} AS item, ${day} AS day FROM ${table}
       WHERE ?1 = '' OR ${owner} = ?1 ORDER BY ${owner}, ${day}`,
    ).bind(id),
  ]);
  const byItem = new Map<string, string[]>();
  for (const row of days!.results as { item: string; day: string }[]) {
    byItem.set(row.item, [...(byItem.get(row.item) ?? []), row.day]);
  }
  return (items!.results as Row[]).map((row) => item(kind, row, byItem.get(row.id) ?? []));
}

async function one(env: Env, kind: Kind, id: string) {
  const [found] = await read(env, kind, id);
  if (!found) throw missing(kind.gone);
  return found;
}

function inRange(kind: Kind, value: number): number {
  if (value < kind.range[0] || value > kind.range[1]) throw invalid(kind.outOfRange);
  return value;
}

const fields = (kind: Kind) => ({ title: 'string', [kind.number]: 'int' }) as const;

async function add(env: Env, kind: Kind, request: Request) {
  const body = (await readFields(request, fields(kind))) as Record<string, string | number>;
  const given = (body[kind.number] as number | undefined) ?? kind.without;
  if (typeof given === 'string') throw invalid(given);
  const title = cleanTitle((body['title'] as string | undefined) ?? '');
  const number = inRange(kind, given);
  const now = stamp();
  const row = await env.DB.prepare(
    `INSERT INTO ${kind.table} (id, title, ${kind.number}, origin, created_at, updated_at)
     VALUES (?, ?, ?, ?, ?, ?) RETURNING ${columns(kind)}`,
  )
    .bind(newId(), title, number, await installId(env), now, now)
    .first<Row>();
  return item(kind, row!, []);
}

async function edit(env: Env, kind: Kind, id: string, request: Request) {
  const body = (await readFields(request, fields(kind))) as Record<string, string | number>;
  const title = body['title'] as string | undefined;
  const number = body[kind.number] as number | undefined;
  if (title === undefined && number === undefined) throw invalid('Nothing to change.');
  const [set, values] = assignments({
    title: title === undefined ? undefined : cleanTitle(title),
    [kind.number]: number === undefined ? undefined : inRange(kind, number),
    updated_at: stamp(),
  });
  await env.DB.prepare(`UPDATE ${kind.table} SET ${set} WHERE id = ? AND deleted_at IS NULL`)
    .bind(...values, id)
    .run();
  return one(env, kind, id);
}

/** Ticks a day or takes it back. One day counts once. */
async function tick(env: Env, kind: Kind, id: string, request: Request) {
  const body = await readFields(request, { day: 'string', done: 'bool' });
  if (body.done === undefined) throw invalid('Say whether it is done.');
  const day = cleanDay(body.day ?? '');
  await one(env, kind, id);
  const { table, item: owner, day: column, ownId } = kind.days;
  if (!body.done) {
    await env.DB.prepare(`DELETE FROM ${table} WHERE ${owner} = ? AND ${column} = ?`)
      .bind(id, day)
      .run();
  } else {
    const values = [...(ownId ? [newId()] : []), id, day, await installId(env), stamp()];
    await env.DB.prepare(
      `INSERT INTO ${table} (${ownId ? 'id, ' : ''}${owner}, ${column}, origin, created_at)
       VALUES (${values.map(() => '?').join(', ')}) ON CONFLICT DO NOTHING`,
    )
      .bind(...values)
      .run();
  }
  return one(env, kind, id);
}

const routes = (kind: Kind): Route[] => [
  ['GET', kind.path, async ({ env }) => ok(await read(env, kind))],
  ['POST', kind.path, async ({ env, request }) => created(await add(env, kind, request))],
  [
    'PATCH',
    `${kind.path}/{id}`,
    async ({ env, request, params }) => ok(await edit(env, kind, params['id']!, request)),
  ],
  [
    'DELETE',
    `${kind.path}/{id}`,
    async ({ env, params }) => {
      await softDelete(env, kind.table, params['id']!, kind.gone);
      return noContent();
    },
  ],
  [
    'POST',
    `${kind.path}/{id}/${kind.tick}`,
    async ({ env, request, params }) => ok(await tick(env, kind, params['id']!, request)),
  ],
];

export const kindRoutes: Route[] = [...routes(habits), ...routes(lastDones)];
