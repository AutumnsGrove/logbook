// The helper behind adding a to-do, as plain rules on this device. No model is wired yet, so
// nothing typed leaves the app, and it works offline (decision 30). It only arranges the person's
// own words and suggests (decisions 23, 27, 32).
import { addDays, dayDate, dayString, daysBetween } from './dates';

const weekdays = ['sunday', 'monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday'];
const months = [
  'january',
  'february',
  'march',
  'april',
  'may',
  'june',
  'july',
  'august',
  'september',
  'october',
  'november',
  'december',
];

const lead = '(?:\\s*\\b(?:by|before|on|due)\\b)?\\s*';
const monthName = `(${months.map((m) => `${m.slice(0, 3)}(?:${m.slice(3)})?`).join('|')})`;

// The next time a day of a month comes round, or nothing for a day the month never has.
function nextDate(today: string, dayOfMonth: number, month?: number): string | undefined {
  const now = dayDate(today);
  for (let i = 0; i < 48; i++) {
    const at =
      month === undefined
        ? new Date(now.getFullYear(), now.getMonth() + i, dayOfMonth)
        : new Date(now.getFullYear() + i, month, dayOfMonth);
    const found = at.getDate() === dayOfMonth && dayString(at);
    if (found && found >= today) return found;
  }
  return undefined;
}

type Rule = [RegExp, (m: RegExpMatchArray, today: string) => string | undefined];

const rules: Rule[] = [
  [new RegExp(`${lead}\\b(today|tonight)\\b(?!['’])`, 'i'), (_, t) => t],
  [new RegExp(`${lead}\\btomorrow\\b(?!['’])`, 'i'), (_, t) => addDays(t, 1)],
  [new RegExp(`${lead}\\bnext week\\b`, 'i'), (_, t) => addDays(t, 7)],
  [
    // A weekday is a date after "on", "by" or the like, or at the very end: not in "Sunday roast".
    new RegExp(
      `(?:\\s*\\b(?:by|before|on|due|next)\\b\\s*(?:next\\s+)?|\\s*\\b(?=\\w+\\W*$))\\b(${weekdays.join('|')})\\b(?!['’])`,
      'i',
    ),
    (m, t) => {
      const want = weekdays.indexOf((m[1] ?? '').toLowerCase());
      const gap = (want - dayDate(t).getDay() + 7) % 7;
      return addDays(t, gap || 7);
    },
  ],
  [
    new RegExp(
      `${lead}\\b(?:the\\s+)?(\\d{1,2})(?:st|nd|rd|th)?\\s+(?:of\\s+)?${monthName}\\b`,
      'i',
    ),
    (m, t) => nextDate(t, Number(m[1]), monthIndex(m[2])),
  ],
  [
    new RegExp(`${lead}\\b${monthName}\\s+(\\d{1,2})(?:st|nd|rd|th)?\\b`, 'i'),
    (m, t) => nextDate(t, Number(m[2]), monthIndex(m[1])),
  ],
  [
    new RegExp(`${lead}\\bthe\\s+(\\d{1,2})(?:st|nd|rd|th)\\b(?!\\s+\\w*(?:page|floor|time))`, 'i'),
    (m, t) => nextDate(t, Number(m[1])),
  ],
];

const monthIndex = (name = '') =>
  months.findIndex((m) => m.startsWith(name.slice(0, 3).toLowerCase()));

export const sentence = (text: string): string => {
  const t = text.trim();
  return t.charAt(0).toUpperCase() + t.slice(1);
};

/** Lifts a date out of the words. The title is what is left, in the person's own words. */
export function readDue(text: string, today: string): { title: string; due?: string } {
  for (const [pattern, day] of rules) {
    const m = text.match(pattern);
    if (!m) continue;
    const due = day(m, today);
    if (!due) continue;
    const rest = text.replace(m[0], ' ').replace(/\s+/g, ' ').trim();
    return { title: sentence(rest || text), due };
  }
  return { title: sentence(text) };
}

const heavy =
  /\b(urgent|asap|overdue|deadline|tax(es)?|renew|bill|rent|insurance|registration|passport|licence|license)\b/i;
const medium = /\b(call|ring|phone|email|book|pay|post|send|fix|return|submit|order)\b/i;

/** 1 light, 2 medium, 3 heavy. */
export function suggestWeight(title: string, due: string | undefined, today: string): 1 | 2 | 3 {
  if (heavy.test(title) || (due && daysBetween(today, due) <= 2)) return 3;
  return due || medium.test(title) ? 2 : 1;
}

const vague =
  /\b(sort(ed)?( out)?$|sort out|organi[sz]e|plan|figure out|deal with|work on|look into|get .* (done|sorted|ready)|start on|think about)\b/i;

/** Whether the words are open enough that a question or two would help (decision 33). */
export const needsQuestions = (text: string): boolean => vague.test(text.trim());

export type Bubble = { who: 'you' | 'app'; text: string };
export type Interview = {
  bubbles: Bubble[];
  asked: 'due' | 'first' | 'more';
  /** The last question was the model's, so the rules do not know what it asked. */
  byModel?: boolean;
  title: string;
  due?: string;
  first?: string;
  notes: string[];
};

const questions = {
  due: 'When do you need it done by?',
  first: 'Anything you need to do first?',
  more: 'Got it. Ready when you are.',
};

export function startInterview(text: string, today: string): Interview {
  const { title, due } = readDue(text, today);
  const asked = due ? 'first' : 'due';
  return {
    bubbles: [
      { who: 'you', text: text.trim() },
      { who: 'app', text: questions[asked] },
    ],
    asked,
    title,
    due,
    notes: [],
  };
}

const nothing = /^(no+|nope|nothing|none|not really|skip|n\/a)[.!]?$/i;

export function answer(talk: Interview, reply: string, today: string): Interview {
  const text = reply.trim();
  if (!text) return talk;
  const next: Interview = { ...talk, notes: [...talk.notes] };
  const no = nothing.test(text);
  if (talk.asked === 'due') {
    const { due } = readDue(text, today);
    if (due) next.due = due;
    // Words that are not a date are kept, never guessed at.
    else if (!no) next.notes.push(`Done by: ${text}`);
    next.asked = 'first';
  } else if (talk.asked === 'first') {
    if (!no) next.first = sentence(text);
    next.asked = 'more';
  } else if (!no) {
    next.notes.push(sentence(text));
  }
  next.bubbles = [
    ...talk.bubbles,
    { who: 'you', text },
    { who: 'app', text: questions[next.asked] },
  ];
  return next;
}

export function draft(talk: Interview) {
  return {
    title: talk.title,
    ...(talk.due ? { due_on: talk.due } : {}),
    ...(talk.first ? { first_step: talk.first } : {}),
    ...(talk.notes.length ? { notes: talk.notes.join('\n') } : {}),
  };
}
