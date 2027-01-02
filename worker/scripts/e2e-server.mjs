// Serves the Worker for the browser tests: `go run ./tools/task e2e-hosted`. A fresh local D1 in a
// temporary folder and a throwaway password, so nothing of yours is touched.
import { spawn, spawnSync } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { createInterface } from 'node:readline';
import { fileURLToPath } from 'node:url';
import { hashPassword } from '../src/password.ts';

const [port, password] = process.argv.slice(2);
const cwd = fileURLToPath(new URL('..', import.meta.url));
const wrangler = join(cwd, 'node_modules', 'wrangler', 'bin', 'wrangler.js');
const state = mkdtempSync(join(tmpdir(), 'logbook-hosted-e2e-'));
const env = { ...process.env, CI: 'true' };
const local = ['--persist-to', state];

const migrate = spawnSync(
  process.execPath,
  [wrangler, 'd1', 'migrations', 'apply', 'DB', '--local', ...local],
  { cwd, env, stdio: 'inherit' },
);
if (migrate.status !== 0) process.exit(1);

// HTTPS, as in production: every browser sends the Secure session cookie back only over it.
const serve = ['dev', '--ip', '127.0.0.1', '--port', port, '--local-protocol', 'https'];
const hash = `LOGBOOK_PASSWORD_HASH:${await hashPassword(password)}`;
const server = spawn(process.execPath, [wrangler, ...serve, ...local, '--var', hash], {
  cwd,
  env,
  stdio: ['ignore', 'inherit', 'pipe'],
});
// A browser's own first look at wrangler's certificate is reported each time, and means nothing here.
createInterface({ input: server.stderr }).on('line', (line) => {
  if (!line.includes('CertificateUnknown')) process.stderr.write(`${line}\n`);
});
for (const signal of ['SIGINT', 'SIGTERM']) process.on(signal, () => server.kill(signal));
server.on('exit', (code) => process.exit(code ?? 1));
