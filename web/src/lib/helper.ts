// Adding a to-do asks the model when this install has one, and the rules on the device when it does
// not, is slow or fails. What was typed is never lost (decision 30).
import { assistInterview, assistRead, type Draft, type Reading, type Turn } from './api';
import { answer, needsQuestions, readDue, startInterview, type Interview } from './assist';

export type Models = {
  read: (text: string, today: string) => Promise<Reading>;
  interview: (today: string, turns: Turn[]) => Promise<Draft>;
};

// Adding by hand never waits long on a model.
const within =
  (ms: number): typeof fetch =>
  (url, init) =>
    fetch(url, { ...init, signal: AbortSignal.timeout(ms) });

export const models: Models = {
  read: (text, today) => assistRead(text, today, within(4000)),
  interview: (today, turns) => assistInterview(today, turns, within(12000)),
};

const enough = 'Got it. Ready when you are.';

export async function judge(
  model: Models | undefined,
  words: string,
  today: string,
): Promise<{ needs: boolean; weight: number | undefined }> {
  try {
    if (model) {
      const got = await model.read(words.trim(), today);
      return { needs: got.needs_questions, weight: got.weight };
    }
  } catch {
    // The rules answer instead.
  }
  return { needs: needsQuestions(words), weight: undefined };
}

async function modelTurn(model: Models, talk: Interview, today: string): Promise<Interview> {
  const turns: Turn[] = talk.bubbles.map(({ who, text }) => ({ who, text }));
  const got = await model.interview(today, turns);
  const said = talk.bubbles.filter((b) => b.who === 'you').map((b) => b.text);
  // Dates come from the words, read here, so a model can never invent one.
  const read = said.map((text) => readDue(text, today).due).find(Boolean);
  return {
    ...talk,
    asked: 'more',
    byModel: true,
    title: got.title,
    // The first date given stays: a later one is usually about a step.
    due: talk.due || read,
    first: got.first_step || talk.first,
    notes: got.notes ? got.notes.split('\n') : talk.notes,
    bubbles: [...talk.bubbles, { who: 'app', text: got.question || enough }],
  };
}

export async function begin(
  model: Models | undefined,
  words: string,
  today: string,
): Promise<Interview> {
  const rules = startInterview(words, today);
  if (!model) return rules;
  try {
    return await modelTurn(model, { ...rules, bubbles: rules.bubbles.slice(0, 1) }, today);
  } catch {
    return rules;
  }
}

export async function reply(
  model: Models | undefined,
  talk: Interview,
  text: string,
  today: string,
): Promise<Interview> {
  const said = text.trim();
  if (!said) return talk;
  if (model) {
    try {
      const heard: Interview = {
        ...talk,
        bubbles: [...talk.bubbles, { who: 'you', text: said }],
      };
      return await modelTurn(model, heard, today);
    } catch {
      // The rules take the reply instead.
    }
  }
  const next = answer(talk, said, today);
  if (!talk.byModel) return next;
  // The model may have asked when, which the rules cannot tell, so look for a date if none is set.
  return { ...next, byModel: false, due: next.due ?? readDue(said, today).due };
}
