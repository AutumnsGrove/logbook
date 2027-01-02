import { readFields, type Fields } from '../body';
import { cleanText, cleanTitle, isDay, parseTime, stamp } from '../clean';
import type { Env } from '../env';
import { installId, newId } from '../ids';
import { invalid, missing } from '../refused';
import { created, noContent, ok, type Route } from '../router';
import { assignments, softDelete } from './shared';

const shape = {
  title: 'string',
  due_on: 'string',
  weight: 'int',
  weight_suggested: 'bool',
  pinned: 'bool',
  notes: 'string',
  first_step: 'string',
} as const;

const columns =
  'id, title, created_at, done_at, due_on, weight, weight_suggested, pinned, notes, first_step';
const gone = 'That to-do is gone.';

type Row = {
  id: string;
  title: string;
  created_at: string;
  done_at: string | null;
  due_on: string;
  weight: number;
  weight_suggested: number;
  pinned: number;
  notes: string;
  first_step: string;
};

/** A row as the contract shows it: empty fields are left out. */
function todo(row: Row) {
  return {
    id: row.id,
    title: row.title,
    created_at: row.created_at,
    done_at: row.done_at ?? undefined,
    due_on: row.due_on || undefined,
    weight: row.weight || undefined,
    weight_suggested: row.weight_suggested ? true : undefined,
    pinned: row.pinned ? true : undefined,
    notes: row.notes || undefined,
    first_step: row.first_step || undefined,
  };
}

/** The fields given, checked, as column values. */
function checked(f: Fields<typeof shape>) {
  const title = f.title === undefined ? undefined : cleanTitle(f.title);
  if (f.due_on !== undefined && f.due_on !== '' && !isDay(f.due_on)) {
    throw invalid('Pick a real day, or no date.');
  }
  if (f.weight !== undefined && (f.weight < 0 || f.weight > 3)) {
    throw invalid('A weight is light, medium or heavy.');
  }
  return {
    title,
    due_on: f.due_on,
    weight: f.weight,
    weight_suggested: f.weight_suggested === undefined ? undefined : Number(f.weight_suggested),
    pinned: f.pinned === undefined ? undefined : Number(f.pinned),
    notes: f.notes === undefined ? undefined : cleanText(f.notes),
    first_step:
      f.first_step === undefined ? undefined : f.first_step.trim() && cleanTitle(f.first_step),
  };
}

async function list(env: Env) {
  const [open, done] = await env.DB.batch<Row>([
    env.DB.prepare(
      `SELECT ${columns} FROM todos WHERE deleted_at IS NULL AND done_at IS NULL ORDER BY created_at, id`,
    ),
    env.DB.prepare(
      `SELECT ${columns} FROM todos WHERE deleted_at IS NULL AND done_at IS NOT NULL ORDER BY done_at DESC LIMIT 50`,
    ),
  ]);
  return [...open!.results, ...done!.results].map(todo);
}

export const todoRoutes: Route[] = [
  ['GET', '/api/todos', async ({ env }) => ok(await list(env))],
  [
    'POST',
    '/api/todos',
    async ({ request, env }) => {
      const f = checked(await readFields(request, shape));
      if (f.title === undefined) cleanTitle('');
      const now = stamp();
      const row = await env.DB.prepare(
        `INSERT INTO todos (id, title, origin, created_at, updated_at,
           due_on, weight, weight_suggested, pinned, notes, first_step)
         VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING ${columns}`,
      )
        .bind(
          newId(),
          f.title,
          await installId(env),
          now,
          now,
          f.due_on ?? '',
          f.weight ?? 0,
          f.weight_suggested ?? 0,
          f.pinned ?? 0,
          f.notes ?? '',
          f.first_step ?? '',
        )
        .first<Row>();
      return created(todo(row!));
    },
  ],
  [
    'GET',
    '/api/todos/done',
    async ({ env, url }) => {
      const since = parseTime(url.searchParams.get('since') ?? '');
      const until = parseTime(url.searchParams.get('until') ?? '');
      if (!since || !until) throw invalid('Say from when until when.');
      const rows = await env.DB.prepare(
        `SELECT ${columns} FROM todos
         WHERE deleted_at IS NULL AND done_at >= ? AND done_at < ? ORDER BY done_at, id`,
      )
        .bind(stamp(since), stamp(until))
        .all<Row>();
      return ok(rows.results.map(todo));
    },
  ],
  [
    'PATCH',
    '/api/todos/{id}',
    async ({ request, env, params }) => {
      const body = await readFields(request, shape);
      const live = 'FROM todos WHERE id = ? AND deleted_at IS NULL';
      if (!(await env.DB.prepare(`SELECT 1 ${live}`).bind(params['id']).first())) throw missing(gone);
      // Only what was sent is written, so two edits at once both land.
      const [set, values] = assignments({ ...checked(body), updated_at: stamp() });
      const row = await env.DB.prepare(
        `UPDATE todos SET ${set} WHERE id = ? AND deleted_at IS NULL RETURNING ${columns}`,
      )
        .bind(...values, params['id'])
        .first<Row>();
      if (!row) throw missing(gone);
      return ok(todo(row));
    },
  ],
  [
    'DELETE',
    '/api/todos/{id}',
    async ({ env, params }) => {
      await softDelete(env, 'todos', params['id']!, gone);
      return noContent();
    },
  ],
  [
    'POST',
    '/api/todos/{id}/done',
    async ({ request, env, params }) => {
      const { done } = await readFields(request, { done: 'bool' });
      if (done === undefined) throw invalid('Say whether it is done.');
      // Ticking one that is already done keeps its first time.
      const row = await env.DB.prepare(
        `UPDATE todos SET done_at = CASE WHEN ?1 THEN COALESCE(done_at, ?2) END, updated_at = ?2
         WHERE id = ?3 AND deleted_at IS NULL RETURNING ${columns}`,
      )
        .bind(Number(done), stamp(), params['id'])
        .first<Row>();
      if (!row) throw missing(gone);
      return ok(todo(row));
    },
  ],
];
