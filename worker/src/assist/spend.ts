// The monthly cap (decision 29). A call's likely cost is held in its own row while it is out, and
// the row is made only if this month's total is still under the cap, in one statement, so that
// several calls at once cannot all slip under it, whichever Worker instance they land on.
import { stamp } from '../clean';
import type { Env } from '../env';
import { installId, newId } from '../ids';
import type { Usage } from './openrouter';

// The most one call is expected to cost.
export const holds = { read: 0.0005, interview: 0.005 };

// Months are counted in UTC, as the provider counts them.
const monthStart = (now: Date) =>
  stamp(new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), 1)));

const total = 'SELECT COALESCE(sum(cost_usd), 0) AS spent FROM model_calls WHERE created_at >= ?';

export async function spent(env: Env, now = new Date()): Promise<number> {
  return (await env.DB.prepare(total)
    .bind(monthStart(now))
    .first<number>('spent'))!;
}

/** Holds a call's likely cost, or gives nothing when the month's budget is used up. */
export async function reserve(
  env: Env,
  purpose: keyof typeof holds,
  model: string,
  capUSD: number,
): Promise<string | undefined> {
  const now = new Date();
  const id = newId();
  const res = await env.DB.prepare(
    `INSERT INTO model_calls
       (id, purpose, model, cost_usd, prompt_tokens, completion_tokens, origin, created_at)
     SELECT ?, ?, ?, ?, 0, 0, ?, ? WHERE (${total}) < ?`,
  )
    .bind(id, purpose, model, holds[purpose], await installId(env), stamp(now), monthStart(now), capUSD)
    .run();
  return res.meta.changes === 0 ? undefined : id;
}

/** What the call really cost takes the place of what was held. */
export async function record(env: Env, id: string, used: Usage): Promise<void> {
  await env.DB.prepare(
    'UPDATE model_calls SET cost_usd = ?, prompt_tokens = ?, completion_tokens = ? WHERE id = ?',
  )
    .bind(used.cost, used.promptTokens, used.completionTokens, id)
    .run();
}

/** A call that never answered costs nothing. */
export async function release(env: Env, id: string): Promise<void> {
  await env.DB.prepare('DELETE FROM model_calls WHERE id = ?').bind(id).run();
}
