// The nightly backup (docs/HOSTED.md): the whole database as one SQL file in this copy's own bucket,
// the same idea as the board's snapshot (docs/BACKUP.md). It restores into an empty database.
import { stamp } from './clean';
import type { Env } from './env';
import { ok, type Route } from './router';

const keep = 30;
const ours = /^db\/logbook-\d{4}-\d{2}-\d{2}\.sql$/;
// Their rows are not copied: a backup signs nobody in, and holds no count of password tries.
const leftEmpty = ['sessions', 'login_attempts'];

function literal(value: unknown): string {
  if (value === null) return 'NULL';
  if (typeof value === 'number' && Number.isFinite(value)) return String(value);
  if (typeof value === 'string') return `'${value.replaceAll("'", "''")}'`;
  throw new Error(`backup: cannot write a ${typeof value}`);
}

const quote = (name: string) => `"${name.replaceAll('"', '""')}"`;

type Part = { type: string; name: string; sql: string };

/** The database as statements: the tables in the order they were made, their rows, the indexes. */
export async function dump(db: D1Database): Promise<string[]> {
  const { results: parts } = await db
    .prepare(
      `SELECT type, name, sql FROM sqlite_schema
       WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite!_%' ESCAPE '!'
         AND name NOT LIKE '!_cf!_%' ESCAPE '!'
       ORDER BY rowid`,
    )
    .all<Part>();
  const tables = parts.filter((p) => p.type === 'table');
  if (tables.length === 0) throw new Error('backup: the database has no tables');
  const copied = tables.filter((t) => !leftEmpty.includes(t.name));
  // One batch is one transaction, so the rows are all from the same moment.
  const rows = await db.batch<Record<string, unknown>>(
    copied.map((t) => db.prepare(`SELECT * FROM ${quote(t.name)}`)),
  );
  return [
    ...tables.map((t) => `${t.sql};`),
    ...copied.flatMap((t, i) =>
      rows[i]!.results.map(
        (row) =>
          `INSERT INTO ${quote(t.name)} (${Object.keys(row).map(quote).join(', ')}) ` +
          `VALUES (${Object.values(row).map(literal).join(', ')});`,
      ),
    ),
    ...parts.filter((p) => p.type !== 'table').map((p) => `${p.sql};`),
  ];
}

const hex = (bytes: ArrayBuffer) =>
  Array.from(new Uint8Array(bytes), (b) => b.toString(16).padStart(2, '0')).join('');
const sha256 = async (bytes: BufferSource) => hex(await crypto.subtle.digest('SHA-256', bytes));

/** Deletes all but the newest dated files. Anything else in the bucket is left alone. */
async function prune(bucket: R2Bucket): Promise<void> {
  const names: string[] = [];
  let cursor: string | undefined;
  do {
    const page = await bucket.list({ prefix: 'db/', cursor });
    names.push(...page.objects.map((o) => o.key).filter((key) => ours.test(key)));
    cursor = page.truncated ? page.cursor : undefined;
  } while (cursor);
  const old = names.sort().slice(0, -keep);
  if (old.length) await bucket.delete(old);
}

/**
 * One night. An upload that reported success is not a backup until the bytes read back the same; only
 * then is the night recorded and an old file deleted.
 */
export async function backup(env: Env, now = new Date()): Promise<void> {
  const key = `db/logbook-${now.toISOString().slice(0, 10)}.sql`;
  const bytes = new TextEncoder().encode(`${(await dump(env.DB)).join('\n')}\n`);
  const sum = await sha256(bytes);
  await env.BACKUPS.put(key, bytes, { sha256: sum });
  const back = await env.BACKUPS.get(key);
  if (
    !back ||
    back.size !== bytes.byteLength ||
    (await sha256(await back.arrayBuffer())) !== sum
  ) {
    // A file that cannot be trusted must not count as one of the thirty.
    await env.BACKUPS.delete(key);
    throw new Error(`backup: ${key} did not read back as written`);
  }
  await env.DB.prepare(
    `INSERT INTO meta (key, value) VALUES ('backup_last', ?)
     ON CONFLICT (key) DO UPDATE SET value = excluded.value`,
  )
    .bind(stamp(now))
    .run();
  await prune(env.BACKUPS);
}

export const backupRoutes: Route[] = [
  [
    'GET',
    '/api/backup',
    async ({ env }) => {
      const last = await env.DB.prepare(
        "SELECT value FROM meta WHERE key = 'backup_last'",
      ).first<string>('value');
      return ok({ last: last ?? undefined });
    },
  ],
];
