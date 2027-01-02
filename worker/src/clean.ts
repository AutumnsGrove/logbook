// The checks of internal/store, in the same words.
import { invalid } from './refused';

const maxTitle = 500;
const maxNotes = 2000;
const length = (text: string) => [...text].length;

/** A title trimmed: one line of 1 to 500 characters. */
export function cleanTitle(title: string): string {
  const clean = title.toWellFormed().trim();
  if (clean === '' || length(clean) > maxTitle || /\p{Cc}/u.test(clean)) {
    throw invalid('Give it a title of up to 500 characters, on one line.');
  }
  return clean;
}

/** Free text that may run over several lines. Empty is fine. */
export function cleanText(text: string): string {
  const clean = text.toWellFormed().replaceAll('\r\n', '\n').trim();
  if (length(clean) > maxNotes || /[^\P{Cc}\n\t]/u.test(clean)) {
    throw invalid('Notes can be up to 2000 characters.');
  }
  return clean;
}

/** Whether this is a real calendar day written YYYY-MM-DD. */
export function isDay(day: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(day)) return false;
  const at = new Date(`${day}T00:00:00Z`);
  return !Number.isNaN(at.getTime()) && at.toISOString().startsWith(day);
}

/**
 * A day something happened: today or earlier. One day ahead of UTC is allowed because some time
 * zones are already on tomorrow.
 */
export function cleanDay(day: string, now = new Date()): string {
  const tomorrow = new Date(now.getTime() + 86_400_000).toISOString().slice(0, 10);
  if (!isDay(day) || day > tomorrow) throw invalid('Pick a real day that is not in the future.');
  return day;
}

/** RFC 3339 in UTC with the board's fixed width, so that text order is time order. */
export const stamp = (at = new Date()) => at.toISOString().replace('Z', '000000Z');

// Each part in its range: Date would roll 24:00 over to the next day, where the board refuses it.
const hhmm = '([01]\\d|2[0-3]):[0-5]\\d';
const rfc3339 = new RegExp(
  `^(\\d{4}-\\d{2}-\\d{2})T${hhmm}:[0-5]\\d(\\.\\d+)?(Z|[+-]${hhmm})$`,
);

/** An RFC 3339 time, or nothing. */
export function parseTime(text: string): Date | undefined {
  const shape = rfc3339.exec(text);
  if (!shape || !isDay(shape[1]!)) return undefined;
  const at = new Date(text);
  return Number.isNaN(at.getTime()) ? undefined : at;
}
