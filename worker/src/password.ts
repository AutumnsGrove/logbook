// The password is stored only as pbkdf2-sha256$<rounds>$<salt>$<hash>. This file imports nothing,
// so scripts/hash-password.mjs can use it under Node as it is.

/** The most the Workers runtime allows for PBKDF2. */
export const rounds = 100_000;

const scheme = 'pbkdf2-sha256';

export function toBase64Url(bytes: Uint8Array): string {
  return btoa(String.fromCharCode(...bytes))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replaceAll('=', '');
}

function fromBase64Url(text: string): Uint8Array {
  const plain = atob(text.replaceAll('-', '+').replaceAll('_', '/'));
  return Uint8Array.from(plain, (c) => c.charCodeAt(0));
}

async function derive(password: string, salt: Uint8Array, iterations: number): Promise<Uint8Array> {
  const key = await crypto.subtle.importKey('raw', new TextEncoder().encode(password), 'PBKDF2', false, [
    'deriveBits',
  ]);
  const bits = await crypto.subtle.deriveBits(
    { name: 'PBKDF2', hash: 'SHA-256', salt, iterations },
    key,
    256,
  );
  return new Uint8Array(bits);
}

export async function hashPassword(password: string, iterations = rounds): Promise<string> {
  const salt = crypto.getRandomValues(new Uint8Array(16));
  const hash = await derive(password, salt, iterations);
  return [scheme, iterations, toBase64Url(salt), toBase64Url(hash)].join('$');
}

export type Stored = { iterations: number; salt: Uint8Array; hash: Uint8Array };

/** The parts of a stored value, or nothing when it is not one. */
export function parseHash(stored: string): Stored | undefined {
  const [name, count, salt, hash, ...rest] = stored.trim().split('$');
  const iterations = Number(count);
  if (name !== scheme || rest.length > 0 || !salt || !hash) return undefined;
  if (!Number.isInteger(iterations) || iterations < 1 || iterations > rounds) return undefined;
  try {
    return { iterations, salt: fromBase64Url(salt), hash: fromBase64Url(hash) };
  } catch {
    return undefined;
  }
}

/** Compares in the same time wherever the first difference is. */
function same(a: Uint8Array, b: Uint8Array): boolean {
  if (a.length !== b.length) return false;
  let different = 0;
  for (let i = 0; i < a.length; i++) different |= a[i]! ^ b[i]!;
  return different === 0;
}

export async function passwordMatches(password: string, stored: Stored): Promise<boolean> {
  return same(await derive(password, stored.salt, stored.iterations), stored.hash);
}
