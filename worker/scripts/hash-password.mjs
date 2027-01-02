// Prints the value for the LOGBOOK_PASSWORD_HASH secret: `node scripts/hash-password.mjs`.
// The password is asked for twice and never shown, stored or taken from the command line. Only the
// hash goes to stdout, so it can be piped or substituted. Needs Node 22.18 or newer.
import { createInterface } from 'node:readline';
import { Writable } from 'node:stream';
import { hashPassword } from '../src/password.ts';

const shortest = 12;

// Readline echoes what is typed to its output, so that goes nowhere.
const silent = new Writable({ write: (_chunk, _encoding, done) => done() });
const input = createInterface({
  input: process.stdin,
  output: silent,
  terminal: process.stdin.isTTY === true,
});
const lines = input[Symbol.asyncIterator]();

async function ask(question) {
  process.stderr.write(question);
  const { value = '' } = await lines.next();
  process.stderr.write('\n');
  return value;
}

const password = await ask('Password: ');
const again = await ask('Again: ');
input.close();

if (password.length < shortest) {
  console.error(`Use at least ${shortest} characters. A few unrelated words work well.`);
  process.exit(1);
}
if (password !== again) {
  console.error('The two do not match.');
  process.exit(1);
}
console.log(await hashPassword(password));
