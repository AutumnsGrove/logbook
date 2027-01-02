import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { parseHash, passwordMatches } from '../src/password.ts';

const script = fileURLToPath(new URL('hash-password.mjs', import.meta.url));

const run = (input) =>
  new Promise((done) => {
    const child = execFile(process.execPath, [script], (error, stdout, stderr) =>
      done({ code: error?.code ?? 0, stdout, stderr }),
    );
    child.stdin.end(input);
  });

test('prints only a hash that matches the password', async () => {
  const { code, stdout, stderr } = await run('made up passphrase\nmade up passphrase\n');
  assert.equal(code, 0, stderr);
  assert.ok(!stdout.includes('passphrase') && !stderr.includes('passphrase'));
  const stored = parseHash(stdout);
  assert.equal(stored.iterations, 100_000);
  assert.ok(await passwordMatches('made up passphrase', stored));
});

test('refuses a short password and two that differ', async () => {
  for (const input of ['short\nshort\n', 'made up passphrase\nanother passphrase\n', '']) {
    const { code, stdout } = await run(input);
    assert.equal(code, 1);
    assert.equal(stdout, '');
  }
});
