// The model helper (docs/API.md), a port of internal/assist. It only answers: nothing here writes a
// to-do (decision 27), and the browser falls back to its own rules whenever it fails (decision 30).
import { readFields } from '../body';
import { isDay } from '../clean';
import { settings } from '../data/journal';
import type { Env } from '../env';
import { invalid, Refused } from '../refused';
import { ok, type Route } from '../router';
import { access, chat, decide, type Access, type Usage } from './openrouter';
import { defaultPrompt, system } from './prompt';
import { clean, oneLine, parseDraft } from './rules';
import { record, release, reserve, spent, holds } from './spend';

const maxWords = 500;
const maxTurns = 12;
const maxQuestions = 3;
const maxExamples = 8;
// Twelve lines of 500 characters, each of which JSON may escape to twelve bytes.
const maxInterview = 128 << 10;
// The probability above which the person is asked. Leaning high keeps plain errands from nagging.
const askAt = 0.6;

const noAnswer = () => new Refused(502, 'the model did not answer');

function checkInput(today: string, text: string): void {
  if (!isDay(today)) throw invalid('Say which day it is, as YYYY-MM-DD.');
  if (text.trim() === '' || [...text].length > maxWords) throw invalid('Write up to 500 characters.');
}

const weekday = (day: string) =>
  ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'][
    new Date(`${day}T00:00:00Z`).getUTCDay()
  ];

function configured(env: Env): Access {
  const to = access(env);
  if (!to) throw new Refused(503, 'no model is set up');
  return to;
}

/**
 * One call under the cap: refused before anything is sent when the helper is off or the month is
 * spent, recorded when the provider answers, forgotten when it does not.
 */
async function capped<T extends { usage: Usage }>(
  env: Env,
  to: Access,
  purpose: keyof typeof holds,
  model: string,
  ask: () => Promise<T>,
): Promise<T> {
  if (!(await settings(env)).use_model) throw new Refused(503, 'the model is switched off');
  const held = await reserve(env, purpose, model, to.capUSD);
  if (!held) throw new Refused(503, "this month's model budget is used up");
  let answer: T;
  try {
    answer = await ask();
  } catch (err) {
    console.warn(`${purpose} model`, err);
    await release(env, held);
    throw noAnswer();
  }
  await record(env, held, answer.usage);
  return answer;
}

async function status(env: Env) {
  const to = access(env);
  if (!to) return { configured: false, on: false, paused: false, spent_usd: 0, cap_usd: 0 };
  const total = await spent(env);
  return {
    configured: true,
    on: (await settings(env)).use_model,
    paused: total >= to.capUSD,
    spent_usd: total,
    cap_usd: to.capUSD,
    chat_model: to.chatModel,
    decision_model: to.decisionModel,
  };
}

/** The latest weights set by hand, which tune later guesses (decision 32). */
async function examples(env: Env): Promise<string> {
  const { results } = await env.DB.prepare(
    `SELECT title, weight FROM todos WHERE weight > 0 AND weight_suggested = 0 AND deleted_at IS NULL
     ORDER BY created_at DESC, id DESC LIMIT ?`,
  )
    .bind(maxExamples)
    .all<{ title: string; weight: number }>();
  if (results.length === 0) return '';
  const names = ['light', 'medium', 'heavy'];
  return (
    '\n\nWeights this person chose for earlier to-dos:' +
    results.map((e) => `\n- ${JSON.stringify(e.title)}: ${names[e.weight - 1]}`).join('')
  );
}

const inRange = (value: unknown, max: number) =>
  typeof value === 'number' && value >= 0 && value <= max;

async function read(env: Env, text: string, today: string) {
  const to = configured(env);
  checkInput(today, text);
  const state =
    `Today is ${weekday(today)} ${today}. A person is adding this to their own to-do list:\n` +
    text.trim() +
    (await examples(env));
  const questions = {
    needs_questions: { type: 'noul', instructions: defaultPrompt.ask },
    weight: { type: 'score', instructions: defaultPrompt.weight, criteria: defaultPrompt.levels },
  };
  const { answers } = await capped(env, to, 'read', to.decisionModel, () =>
    decide(to, state, questions),
  );
  const { needs_questions: ask, weight } = answers ?? {};
  const kind = (answer: any, wanted: string) => !answer?.type || answer.type === wanted;
  // A provider that leaves out a zero means zero.
  if (!ask || !weight || !kind(ask, 'noul') || !kind(weight, 'score')) throw noAnswer();
  const noul: unknown = ask.noul ?? 0;
  const score: unknown = weight.score ?? 0;
  if (!inRange(noul, 1) || !inRange(score, 2)) throw noAnswer();
  return {
    needs_questions: (noul as number) >= askAt,
    weight: 1 + Math.floor((score as number) + 0.5),
  };
}

type Turn = { who: string; text: string };

function turnsOf(value: unknown[]): Turn[] {
  return value.map((turn) => {
    if (typeof turn !== 'object' || turn === null || Array.isArray(turn)) {
      throw invalid('that is not the expected JSON');
    }
    const { who = '', text = '', ...extra } = turn as Record<string, unknown>;
    if (typeof who !== 'string' || typeof text !== 'string' || Object.keys(extra).length > 0) {
      throw invalid('that is not the expected JSON');
    }
    return { who, text };
  });
}

const draftFormat = {
  type: 'json_schema',
  json_schema: {
    name: 'draft',
    strict: true,
    schema: {
      type: 'object',
      additionalProperties: false,
      required: ['question', 'title', 'first_step', 'notes'],
      properties: {
        question: { type: 'string' },
        title: { type: 'string' },
        first_step: { type: 'string' },
        notes: { type: 'string' },
      },
    },
  },
};

async function interview(env: Env, today: string, turns: Turn[]) {
  const to = configured(env);
  const first = turns[0];
  if (turns.length > maxTurns || first?.who !== 'you') {
    throw invalid('Start with what you want to get done.');
  }
  let talk = '';
  let own = '';
  let asked = 0;
  for (const { who, text } of turns) {
    if (who !== 'you' && who !== 'app') throw invalid("Each line is yours or Logbook's.");
    checkInput(today, text);
    const line = oneLine(text);
    if (who === 'app') {
      asked++;
      talk += `Logbook: ${line}\n`;
    } else {
      talk += `Person: ${line}\n`;
      own += `${line} `;
    }
  }
  let prompt = `Today is ${weekday(today)} ${today}.\n\n${talk}`;
  if (asked >= maxQuestions) prompt += '\nYou have asked enough. Leave "question" empty.';
  const messages = [
    { role: 'system', content: system },
    { role: 'user', content: prompt },
  ];
  const { content } = await capped(env, to, 'interview', to.chatModel, () =>
    chat(to, messages, draftFormat),
  );
  let draft;
  try {
    draft = parseDraft(content);
  } catch (err) {
    console.warn('chat model reply', err);
    throw noAnswer();
  }
  const { question, title, first_step, notes } = clean(draft, first.text, own, asked < maxQuestions);
  // As on the board, an empty step or note is left out.
  return { question, title, first_step: first_step || undefined, notes: notes || undefined };
}

export const assistRoutes: Route[] = [
  ['GET', '/api/assist', async ({ env }) => ok(await status(env))],
  [
    'POST',
    '/api/assist/read',
    async ({ env, request }) => {
      const f = await readFields(request, { text: 'string', today: 'string' });
      return ok(await read(env, f.text ?? '', f.today ?? ''));
    },
  ],
  [
    'POST',
    '/api/assist/interview',
    async ({ env, request }) => {
      const f = await readFields(request, { today: 'string', turns: 'array' }, maxInterview);
      return ok(await interview(env, f.today ?? '', turnsOf(f.turns ?? [])));
    },
  ],
];
