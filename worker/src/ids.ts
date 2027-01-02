// UUIDv7 ids, as on the board: unique across installs, and in the order they were made. The Workers
// clock stands still between requests to the outside, so a counter orders what shares a millisecond.
import type { Env } from './env';

let lastMs = 0;
let count = 0;

export function newId(now = Date.now()): string {
  if (now > lastMs) {
    lastMs = now;
    count = 0;
  } else if (++count > 0xfff) {
    lastMs++;
    count = 0;
  }
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  for (let i = 0; i < 6; i++) bytes[i] = Math.floor(lastMs / 2 ** (8 * (5 - i))) & 0xff;
  bytes[6] = 0x70 | (count >> 8);
  bytes[7] = count & 0xff;
  bytes[8] = 0x80 | (bytes[8]! & 0x3f);
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

/** This install's id, stamped on what it creates (docs/COLLABORATION.md). Made on first use. */
export async function installId(env: Env): Promise<string> {
  const read = () =>
    env.DB.prepare("SELECT value FROM meta WHERE key = 'install_id'").first<string>('value');
  const known = await read();
  if (known) return known;
  await env.DB.prepare("INSERT INTO meta (key, value) VALUES ('install_id', ?) ON CONFLICT DO NOTHING")
    .bind(newId())
    .run();
  return (await read())!;
}
