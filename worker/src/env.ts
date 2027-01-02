/** The bindings of wrangler.jsonc, and the Worker secrets. */
export interface Env {
  DB: D1Database;
  ASSETS: Fetcher;
  /** The nightly backups' bucket (docs/HOSTED.md). */
  BACKUPS: R2Bucket;
  VERSION: string;
  /** What scripts/hash-password.mjs prints. Without it nobody can sign in. */
  LOGBOOK_PASSWORD_HASH?: string;
  /** What scripts/vapid-key.mjs prints. Without it there are no notifications. */
  LOGBOOK_VAPID_KEY?: string;
  /** This copy's own OpenRouter key. Without it there is no model helper. */
  LOGBOOK_MODEL_KEY?: string;
  /** The rest are optional, with the board's defaults (README.md). */
  LOGBOOK_MODEL_CAP_USD?: string;
  LOGBOOK_MODEL_ZDR?: string;
  LOGBOOK_MODEL_URL?: string;
  LOGBOOK_DECISION_MODEL?: string;
  LOGBOOK_CHAT_MODEL?: string;
}
