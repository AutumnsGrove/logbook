/** The bindings of wrangler.jsonc, and the Worker secrets. */
export interface Env {
  DB: D1Database;
  ASSETS: Fetcher;
  /** The nightly backups' bucket (docs/HOSTED.md). */
  BACKUPS: R2Bucket;
  VERSION: string;
  /** What scripts/hash-password.mjs prints. Without it nobody can sign in. */
  LOGBOOK_PASSWORD_HASH?: string;
}
