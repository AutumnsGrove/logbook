declare namespace Cloudflare {
  interface GlobalProps {
    mainModule: typeof import('../src/index');
  }
  interface Env {
    DB: D1Database;
    ASSETS: Fetcher;
    VERSION: string;
    LOGBOOK_PASSWORD_HASH?: string;
    TEST_MIGRATIONS: import('cloudflare:test').D1Migration[];
  }
}
