// The wording sent to the models, as in internal/assist. A new weighting prompt is promoted there,
// through the bench (decision 61), and copied here; test/assist/prompt.test.ts holds the two together.

export const defaultPrompt = {
  name: 'v4',
  ask:
    'Would one short follow-up question help before this is written down? Answer true when the task ' +
    'is vague about what to do or where to start (for example "renew the passport" or "get fit"), or ' +
    'when it is a big multi-step job that needs a plan (a wedding, a house move, clearing out a loft) even ' +
    'if the wording sounds concrete. Answer false for a clear, single task or errand, even if it is ' +
    'important or takes some effort.',
  weight:
    'How heavy is the newest to-do? Pick the level that fits best. If the state lists weights this ' +
    'person chose for earlier to-dos, copy the level they used for similar tasks; that overrides your ' +
    'first instinct. Light is for quick or easy things: a small errand, a quick message, a five-minute ' +
    'chore. Medium takes real effort (cleaning, fixing, writing), or has a date that matters a little, ' +
    'but nothing costly rides on it. Heavy is urgent, costly to miss, or a big multi-step job, even when ' +
    'it is a single concrete task. A vague task is not heavy just because it is vague.',
  levels: [
    'light: quick or easy, like a small errand, a quick message or a five-minute chore, and nothing happens if it waits',
    'medium: takes real effort like cleaning, fixing or writing, or has a date that matters a little, but is not urgent or costly to miss',
    'heavy: urgent, costly to miss, or a big multi-step job, even when it is one concrete task',
  ],
};

export const system = `You help one person turn their own words into one to-do. You never do the task and you never add ideas.
Reply with one JSON object and nothing else, with these string fields:
"question": one short, plain follow-up question, or "" when you have enough. Ask about one thing at a time: when it is due, or what has to happen first.
"title": a short title made from the person's own words.
"first_step": what they said has to happen first, in their words, else "".
"notes": anything else worth keeping, in their words, else "".
Never invent a date, a step or a detail. Dates are read elsewhere: never work one out. No em dashes and no emoji.`;
