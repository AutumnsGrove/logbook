// Reading a write's body, with the same refusals as internal/server.
import { plain } from './reply';

const badJSON = () => plain(400, 'that is not the expected JSON');

/** At most limit bytes of the body, or nothing when there is more. */
async function upTo(request: Request, limit: number): Promise<string | undefined> {
  const reader = request.body?.getReader();
  if (!reader) return '';
  const decoder = new TextDecoder();
  let text = '';
  let size = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) return text + decoder.decode();
    size += value.byteLength;
    if (size > limit) {
      await reader.cancel();
      return undefined;
    }
    text += decoder.decode(value, { stream: true });
  }
}

/**
 * A small JSON object with no other keys than these, or the response that refuses it. Demanding the
 * JSON type also keeps a plain HTML form from writing.
 */
export async function readObject(
  request: Request,
  keys: readonly string[],
  limit = 8 << 10,
): Promise<Record<string, unknown> | Response> {
  const type = request.headers.get('Content-Type')?.split(';')[0]?.trim().toLowerCase();
  if (type !== 'application/json') return plain(415, 'send JSON');
  const text = await upTo(request, limit);
  if (text === undefined) return plain(413, 'too large');
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch {
    return badJSON();
  }
  if (typeof value !== 'object' || value === null || Array.isArray(value)) return badJSON();
  if (Object.keys(value).some((key) => !keys.includes(key))) return badJSON();
  return value as Record<string, unknown>;
}
