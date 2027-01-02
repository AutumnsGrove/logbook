// Mood check-ins, the monthly line and settings.
import { readFields } from '../body';
import { cleanDay, cleanText, isDay, stamp } from '../clean';
import type { Env } from '../env';
import { installId, newId } from '../ids';
import { invalid } from '../refused';
import { created, ok, type Route } from '../router';

type MoodRow = { id: string; day: string; halves: number; created_at: string };
const mood = (row: MoodRow) => ({
  id: row.id,
  day: row.day,
  value: row.halves / 2,
  created_at: row.created_at,
});

function cleanMonth(month: string): string {
  if (!isDay(`${month}-01`)) throw invalid('Say which month, as YYYY-MM.');
  return month;
}

async function checkin(env: Env, month: string) {
  const row = await env.DB.prepare('SELECT note, updated_at FROM checkins WHERE month = ?')
    .bind(month)
    .first<{ note: string; updated_at: string }>();
  return { month, note: row?.note ?? '', saved_at: row?.updated_at };
}

const appearances = ['light', 'dark', 'auto'];
const accents = ['ink', 'indigo', 'violet', 'teal', 'coral', 'amber'];
// The dashboard's parts, in their first order (mockups dashboard.html).
const widgetNames = [
  'pinned',
  'week',
  'first',
  'today',
  'again',
  'suggestion',
  'goal',
  'checkin',
  'mood',
];

const settingsShape = {
  appearance: 'string',
  accent: 'string',
  suggest_weights: 'bool',
  mood_on_open: 'bool',
  reminders: 'bool',
  quiet_from: 'string',
  quiet_to: 'string',
  timezone: 'string',
  widgets: 'strings',
  use_model: 'bool',
} as const;

const defaults = {
  appearance: 'auto',
  accent: 'ink',
  suggest_weights: true,
  mood_on_open: true,
  reminders: false,
  quiet_from: '22:00',
  quiet_to: '08:00',
  timezone: 'UTC',
  widgets: widgetNames.slice(0, -1),
  use_model: true,
};
export type Settings = typeof defaults;

/** A named zone the runtime knows. An offset says nothing about where the phone is. */
function knownZone(zone: string): boolean {
  if (!/^[A-Za-z]/.test(zone) || zone === 'Local') return false;
  try {
    new Intl.DateTimeFormat('en', { timeZone: zone });
    return true;
  } catch {
    return false;
  }
}

function check(v: Settings): Settings {
  if (!appearances.includes(v.appearance)) throw invalid('Appearance is light, dark or auto.');
  if (!accents.includes(v.accent)) throw invalid('Pick one of the accent colors.');
  for (const clock of [v.quiet_from, v.quiet_to]) {
    if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(clock)) {
      throw invalid('Quiet hours are times such as 22:00.');
    }
  }
  if (!knownZone(v.timezone)) throw invalid('That time zone is not known.');
  const known = v.widgets.every((w) => widgetNames.includes(w));
  if (!known || new Set(v.widgets).size !== v.widgets.length) {
    throw invalid('Each widget can be on the dashboard once.');
  }
  return v;
}

/** The choices, with the defaults for anything never set. */
export async function settings(env: Env): Promise<Settings> {
  const raw = await env.DB.prepare("SELECT value FROM meta WHERE key = 'settings'").first<string>(
    'value',
  );
  return { ...defaults, ...(raw ? (JSON.parse(raw) as Partial<Settings>) : {}) };
}

export const journalRoutes: Route[] = [
  [
    'GET',
    '/api/moods',
    async ({ env, url }) => {
      const from = url.searchParams.get('from') ?? '';
      const to = url.searchParams.get('to') ?? '';
      if (!isDay(from) || !isDay(to)) throw invalid('Say which days, as YYYY-MM-DD.');
      const rows = await env.DB.prepare(
        'SELECT id, day, halves, created_at FROM moods WHERE day BETWEEN ? AND ? ORDER BY created_at, id',
      )
        .bind(from, to)
        .all<MoodRow>();
      return ok(rows.results.map(mood));
    },
  ],
  [
    'POST',
    '/api/moods',
    async ({ env, request }) => {
      const f = await readFields(request, { day: 'string', value: 'number' });
      if (f.value === undefined) throw invalid('Pick a mood first.');
      const day = cleanDay(f.day ?? '');
      const halves = f.value * 2;
      if (!Number.isInteger(halves) || halves < 2 || halves > 10) {
        throw invalid('A mood is 1 to 5, in half steps.');
      }
      const row = await env.DB.prepare(
        `INSERT INTO moods (id, day, halves, origin, created_at) VALUES (?, ?, ?, ?, ?)
         RETURNING id, day, halves, created_at`,
      )
        .bind(newId(), day, halves, await installId(env), stamp())
        .first<MoodRow>();
      return created(mood(row!));
    },
  ],
  [
    'GET',
    '/api/checkins/{month}',
    async ({ env, params }) => ok(await checkin(env, cleanMonth(params['month']!))),
  ],
  [
    'PUT',
    '/api/checkins/{month}',
    async ({ env, request, params }) => {
      const f = await readFields(request, { note: 'string' });
      const month = cleanMonth(params['month']!);
      const note = cleanText(f.note ?? '');
      await env.DB.prepare(
        `INSERT INTO checkins (month, note, origin, created_at, updated_at) VALUES (?1, ?2, ?3, ?4, ?4)
         ON CONFLICT (month) DO UPDATE SET note = excluded.note, updated_at = excluded.updated_at`,
      )
        .bind(month, note, await installId(env), stamp())
        .run();
      return ok(await checkin(env, month));
    },
  ],
  ['GET', '/api/settings', async ({ env }) => ok(await settings(env))],
  [
    'PUT',
    '/api/settings',
    async ({ env, request }) => {
      // A whole replacement, as on the board: what is left out is empty or off, and then checked.
      const empty = {
        appearance: '',
        accent: '',
        suggest_weights: false,
        mood_on_open: false,
        reminders: false,
        quiet_from: '',
        quiet_to: '',
        timezone: '',
        widgets: [] as string[],
        use_model: false,
      };
      const next = check({ ...empty, ...(await readFields(request, settingsShape)) });
      await env.DB.prepare(
        `INSERT INTO meta (key, value) VALUES ('settings', ?)
         ON CONFLICT (key) DO UPDATE SET value = excluded.value`,
      )
        .bind(JSON.stringify(next))
        .run();
      return ok(next);
    },
  ],
];
