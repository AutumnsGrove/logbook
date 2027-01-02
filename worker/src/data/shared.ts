import { stamp } from '../clean';
import type { Env } from '../env';
import { missing } from '../refused';

/** Marks a row deleted: it stays, so that a delete can be told from "never existed". */
export async function softDelete(
  env: Env,
  table: 'todos' | 'habits' | 'last_dones' | 'goals',
  id: string,
  gone: string,
): Promise<void> {
  const now = stamp();
  const res = await env.DB.prepare(
    `UPDATE ${table} SET deleted_at = ?1, updated_at = ?1 WHERE id = ?2 AND deleted_at IS NULL`,
  )
    .bind(now, id)
    .run();
  if (res.meta.changes === 0) throw missing(gone);
}

/** "a = ?, b = ?" and its values, for the columns that were given. Names are always our own. */
export function assignments(columns: Record<string, unknown>): [string, unknown[]] {
  const given = Object.entries(columns).filter(([, value]) => value !== undefined);
  return [given.map(([name]) => `${name} = ?`).join(', '), given.map(([, value]) => value)];
}
