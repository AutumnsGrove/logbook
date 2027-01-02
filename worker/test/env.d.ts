declare module '*?raw' {
  const text: string;
  export default text;
}

declare namespace Cloudflare {
  interface GlobalProps {
    mainModule: typeof import('../src/index');
  }
  interface Env {
    DB: D1Database;
    ASSETS: Fetcher;
    BACKUPS: R2Bucket;
    SCRATCH: D1Database;
    EMPTY: D1Database;
    VERSION: string;
    LOGBOOK_PASSWORD_HASH?: string;
    LOGBOOK_VAPID_KEY?: string;
    LOGBOOK_MODEL_KEY?: string;
    LOGBOOK_MODEL_CAP_USD?: string;
    LOGBOOK_MODEL_ZDR?: string;
    LOGBOOK_MODEL_URL?: string;
    LOGBOOK_DECISION_MODEL?: string;
    LOGBOOK_CHAT_MODEL?: string;
    TEST_MIGRATIONS: import('cloudflare:test').D1Migration[];
  }
}
