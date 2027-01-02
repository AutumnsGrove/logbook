// Yearly goals and project boards. There is no progress score (decision 35).
import { readFields } from '../body';
import { cleanDay, cleanText, cleanTitle, stamp } from '../clean';
import type { Env } from '../env';
import { installId, newId } from '../ids';
import { invalid, missing } from '../refused';
import { created, noContent, ok, type Route } from '../router';
import { assignments, softDelete } from './shared';

const maxLoop = 12;
const maxSteps = 100;
const gone = 'That goal is gone.';
const stepGone = 'That step is gone.';

function cleanTitles(titles: string[], limit: number): string[] {
  if (titles.length > limit) throw invalid(`That is more than ${limit}. Trim the list.`);
  return titles.map(cleanTitle);
}

type GoalRow = {
  id: string;
  kind: string;
  title: string;
  year: number;
  note: string;
  loop: string;
  created_at: string;
};
type StepRow = { goal_id: string; id: string; title: string; done_at: string | null };
type EntryRow = { goal_id: string; id: string; title: string; day: string };

/** Every live goal with its steps and entries, or just the one with this id. */
async function read(env: Env, id = '') {
  const query = (sql: string) => env.DB.prepare(sql).bind(id);
  const [goals, steps, entries] = await env.DB.batch<any>([
    query(`SELECT id, kind, title, year, note, loop, created_at FROM goals
      WHERE deleted_at IS NULL AND (?1 = '' OR id = ?1) ORDER BY created_at, id`),
    query(`SELECT goal_id, id, title, done_at FROM goal_steps
      WHERE deleted_at IS NULL AND (?1 = '' OR goal_id = ?1) ORDER BY created_at, id`),
    query(`SELECT goal_id, id, title, day FROM goal_entries
      WHERE deleted_at IS NULL AND (?1 = '' OR goal_id = ?1)
      ORDER BY day DESC, created_at DESC, id DESC`),
  ]);
  return (goals!.results as GoalRow[]).map((g) => ({
    id: g.id,
    kind: g.kind,
    title: g.title,
    year: g.year || undefined,
    note: g.note || undefined,
    loop: JSON.parse(g.loop) as string[],
    steps: (steps!.results as StepRow[])
      .filter((s) => s.goal_id === g.id)
      .map((s) => ({ id: s.id, title: s.title, done_at: s.done_at ?? undefined })),
    entries: (entries!.results as EntryRow[])
      .filter((e) => e.goal_id === g.id)
      .map((e) => ({ id: e.id, title: e.title, day: e.day })),
    created_at: g.created_at,
  }));
}

async function one(env: Env, id: string) {
  const [found] = await read(env, id);
  if (!found) throw missing(gone);
  return found;
}

/** One statement for any number of steps, so a long list stays inside D1's limits. */
function insertSteps(env: Env, goal: string, titles: string[], origin: string) {
  const rows = titles.map((title) => ({ id: newId(), title }));
  const now = stamp();
  return env.DB.prepare(
    `INSERT INTO goal_steps (id, goal_id, title, origin, created_at, updated_at)
     SELECT value ->> 'id', ?1, value ->> 'title', ?2, ?3, ?3 FROM json_each(?4)`,
  ).bind(goal, origin, now, JSON.stringify(rows));
}

async function add(env: Env, request: Request) {
  const f = await readFields(request, {
    kind: 'string',
    title: 'string',
    year: 'int',
    note: 'string',
    loop: 'strings',
    steps: 'strings',
  });
  if (f.kind !== 'yearly' && f.kind !== 'project') throw invalid('A goal is yearly or a project.');
  const year = f.kind === 'project' ? 0 : (f.year ?? 0);
  if (f.kind === 'yearly' && (year < 2000 || year > 2200)) {
    throw invalid('Pick the year for this goal.');
  }
  const title = cleanTitle(f.title ?? '');
  const note = cleanText(f.note ?? '');
  const loop = cleanTitles(f.loop ?? [], maxLoop);
  const steps = cleanTitles(f.steps ?? [], maxSteps);
  const id = newId();
  const origin = await installId(env);
  const now = stamp();
  await env.DB.batch([
    env.DB.prepare(
      `INSERT INTO goals (id, kind, title, year, note, loop, origin, created_at, updated_at)
       VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
    ).bind(id, f.kind, title, year, note, JSON.stringify(loop), origin, now, now),
    insertSteps(env, id, steps, origin),
  ]);
  return one(env, id);
}

async function edit(env: Env, id: string, request: Request) {
  const f = await readFields(request, { title: 'string', note: 'string', loop: 'strings' });
  await one(env, id);
  const [set, values] = assignments({
    title: f.title === undefined ? undefined : cleanTitle(f.title),
    note: f.note === undefined ? undefined : cleanText(f.note),
    loop: f.loop === undefined ? undefined : JSON.stringify(cleanTitles(f.loop, maxLoop)),
    updated_at: stamp(),
  });
  await env.DB.prepare(`UPDATE goals SET ${set} WHERE id = ? AND deleted_at IS NULL`)
    .bind(...values, id)
    .run();
  return one(env, id);
}

/** Runs one update on a part of a live goal and returns the goal as it now is. */
async function change(env: Env, goal: string, gonePart: string, update: D1PreparedStatement) {
  await one(env, goal);
  const res = await update.run();
  if (res.meta.changes === 0) throw missing(gonePart);
  return one(env, goal);
}

export const goalRoutes: Route[] = [
  ['GET', '/api/goals', async ({ env }) => ok(await read(env))],
  ['POST', '/api/goals', async ({ env, request }) => created(await add(env, request))],
  [
    'PATCH',
    '/api/goals/{id}',
    async ({ env, request, params }) => ok(await edit(env, params['id']!, request)),
  ],
  [
    'DELETE',
    '/api/goals/{id}',
    async ({ env, params }) => {
      await softDelete(env, 'goals', params['id']!, gone);
      return noContent();
    },
  ],
  [
    'POST',
    '/api/goals/{id}/entries',
    async ({ env, request, params }) => {
      const f = await readFields(request, { title: 'string', day: 'string' });
      const title = cleanTitle(f.title ?? '');
      const day = cleanDay(f.day ?? '');
      const goal = params['id']!;
      await one(env, goal);
      await env.DB.prepare(
        'INSERT INTO goal_entries (id, goal_id, title, day, origin, created_at) VALUES (?, ?, ?, ?, ?, ?)',
      )
        .bind(newId(), goal, title, day, await installId(env), stamp())
        .run();
      return created(await one(env, goal));
    },
  ],
  [
    'DELETE',
    '/api/goals/{id}/entries/{entry}',
    async ({ env, params }) =>
      ok(
        await change(
          env,
          params['id']!,
          'That entry is gone.',
          env.DB.prepare(
            'UPDATE goal_entries SET deleted_at = ? WHERE id = ? AND goal_id = ? AND deleted_at IS NULL',
          ).bind(stamp(), params['entry'], params['id']),
        ),
      ),
  ],
  [
    'POST',
    '/api/goals/{id}/steps',
    async ({ env, request, params }) => {
      const f = await readFields(request, { title: 'string' });
      const title = cleanTitle(f.title ?? '');
      const goal = params['id']!;
      if ((await one(env, goal)).steps.length >= maxSteps) {
        throw invalid('This goal has all the steps it can hold.');
      }
      await insertSteps(env, goal, [title], await installId(env)).run();
      return created(await one(env, goal));
    },
  ],
  [
    'POST',
    '/api/goals/{id}/steps/{step}',
    async ({ env, request, params }) => {
      const { done } = await readFields(request, { done: 'bool' });
      if (done === undefined) throw invalid('Say whether it is done.');
      const update = env.DB.prepare(
        `UPDATE goal_steps SET done_at = CASE WHEN ?1 THEN COALESCE(done_at, ?2) END, updated_at = ?2
         WHERE id = ?3 AND goal_id = ?4 AND deleted_at IS NULL`,
      ).bind(Number(done), stamp(), params['step'], params['id']);
      return ok(await change(env, params['id']!, stepGone, update));
    },
  ],
  [
    'DELETE',
    '/api/goals/{id}/steps/{step}',
    async ({ env, params }) => {
      const update = env.DB.prepare(
        `UPDATE goal_steps SET deleted_at = ?1, updated_at = ?1
         WHERE id = ?2 AND goal_id = ?3 AND deleted_at IS NULL`,
      ).bind(stamp(), params['step'], params['id']);
      return ok(await change(env, params['id']!, stepGone, update));
    },
  ],
];
