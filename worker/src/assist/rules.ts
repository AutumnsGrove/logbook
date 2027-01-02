// A prompt is only a request, so a model's draft is held to the person's own words (decision 23).
// A port of clean() and its helpers in internal/assist.

export type Draft = { question: string; title: string; first_step: string; notes: string };

/** Finds the object in a reply, which some models wrap in a code fence. */
export function parseDraft(reply: string): Draft {
  const from = reply.indexOf('{');
  const to = reply.lastIndexOf('}');
  if (from < 0 || to < from) throw new Error('no JSON object');
  const value = JSON.parse(reply.slice(from, to + 1)) as Record<string, unknown>;
  const text = (key: string) => {
    const field = value[key] ?? '';
    if (typeof field !== 'string') throw new Error(`${key} is not text`);
    return field;
  };
  return {
    question: text('question'),
    title: text('title'),
    first_step: text('first_step'),
    notes: text('notes'),
  };
}

/** One line: runs of space become one, and no more than limit characters. */
export const oneLine = (text: string) => text.split(/\s+/).filter(Boolean).join(' ');
const line = (text: string, limit: number) =>
  [...oneLine(text)].slice(0, limit).join('').trim();

const words = (text: string) => text.toLowerCase().split(/[^\p{L}\p{N}]+/u).filter(Boolean);
const length = (word: string) => [...word].length;

/**
 * Whether at least two in three of the longer words came from the person. A shared start counts, so
 * "tins" matches "tin" and "painting" matches "paint".
 */
function mostlySaid(text: string, said: string[]): boolean {
  const long = words(text).filter((w) => length(w) >= 4);
  if (long.length > 0) {
    const found = long.filter((w) =>
      said.some((s) => s === w || (length(s) >= 3 && (w.startsWith(s) || s.startsWith(w)))),
    );
    return found.length * 3 >= long.length * 2;
  }
  // Nothing long to judge by, so every word has to be one they typed.
  return words(text).every((w) => said.includes(w));
}

function sentence(text: string): string {
  const [first = '', ...rest] = [...text];
  return first.toUpperCase() + rest.join('');
}

export function clean(draft: Draft, first: string, own: string, mayAsk: boolean): Draft {
  const said = words(own);
  const ownWords = (text: string) => (mostlySaid(text, said) ? text : '');
  return {
    question: mayAsk ? line(draft.question, 160) : '',
    title: sentence(ownWords(line(draft.title, 500)) || line(first, 500)),
    first_step: ownWords(line(draft.first_step, 500)),
    notes: ownWords(line(draft.notes, 2000)),
  };
}
