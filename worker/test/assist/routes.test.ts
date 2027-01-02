// The model helper, against the cases of internal/assist. All data is made up.
import { env } from 'cloudflare:workers';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { call, send, useEmptyLogbook } from '../client';
import { calls, heavyAndClear, model } from './model';
import expected from './read-request.json';

useEmptyLogbook();
beforeEach(async () => {
  await env.DB.prepare('DELETE FROM model_calls').run();
  env.LOGBOOK_MODEL_KEY = 'test-key';
});
afterEach(() => {
  for (const name of ['KEY', 'CAP_USD', 'ZDR', 'URL'] as const) delete env[`LOGBOOK_MODEL_${name}`];
  delete env.LOGBOOK_CHAT_MODEL;
  delete env.LOGBOOK_DECISION_MODEL;
  vi.restoreAllMocks();
});

const words = { text: 'renew the car registration', today: '2031-01-06' };
const read = (status = 200, body: object = words) => send('POST', '/api/assist/read', body, status);
const status = () => send('GET', '/api/assist', undefined, 200);
const you = (text: string) => ({ who: 'you', text });
const app = (text: string) => ({ who: 'app', text });
const interview = (turns: unknown[], code = 200) =>
  send('POST', '/api/assist/interview', { today: '2031-01-06', turns }, code);
const setting = async (use_model: boolean) =>
  send('PUT', '/api/settings', { ...(await send('GET', '/api/settings', undefined, 200)), use_model }, 200);

describe('without a key', () => {
  beforeEach(() => delete env.LOGBOOK_MODEL_KEY);

  it('says so and sends nothing', async () => {
    const fake = model();
    expect(await status()).toStrictEqual({
      configured: false,
      on: false,
      paused: false,
      spent_usd: 0,
      cap_usd: 0,
    });
    expect(await read(503)).toBe('no model is set up\n');
    expect(await interview([you('x')], 503)).toBe('no model is set up\n');
    expect(fake.sent).toHaveLength(0);
  });
});

describe('reading a new to-do', () => {
  it('judges the weight and whether to ask', async () => {
    const fake = model();
    expect(await read()).toStrictEqual({ needs_questions: false, weight: 3 });
    expect(await status()).toStrictEqual({
      configured: true,
      on: true,
      paused: false,
      spent_usd: 0.001,
      cap_usd: 5,
      chat_model: 'deepseek/deepseek-v4.1-flash-1214',
      decision_model: 'typesafe/jev-1.16',
    });
    fake.answers = { needs_questions: { noul: 0.6 }, weight: { score: 0 } };
    expect(await read()).toStrictEqual({ needs_questions: true, weight: 1 });
    fake.answers = { needs_questions: { noul: 0.59 }, weight: { score: 0.5 } };
    expect(await read()).toStrictEqual({ needs_questions: false, weight: 2 });
    expect(await calls()).toHaveLength(3);
  });

  it('sends what the board sends, to the same place, asking to keep nothing', async () => {
    for (const [title, weight] of [['buy café beans', 1], ['pay the "rent"', 3]] as const) {
      await send('POST', '/api/todos', { title, weight }, 201);
    }
    // Neither a guess nor a deleted one is an example of what the person chose.
    await send('POST', '/api/todos', { title: 'guessed', weight: 2, weight_suggested: true }, 201);
    const gone = await send('POST', '/api/todos', { title: 'gone', weight: 2 }, 201);
    await send('DELETE', `/api/todos/${gone.id}`, undefined, 204);
    const fake = model();
    await read(200, { ...words, text: ' renew the car registration ' });
    const request = fake.sent[0]!;
    expect(request.url).toBe('https://openrouter.ai/api/v1/systemone');
    expect(request.headers.get('Authorization')).toBe('Bearer test-key');
    const body = (await request.json()) as { state: string };
    // Newest first, as the board reads them.
    expect(body).toStrictEqual(expected);
  });

  it('follows the ZDR switch, the model and the address', async () => {
    env.LOGBOOK_MODEL_ZDR = 'false';
    env.LOGBOOK_DECISION_MODEL = 'vendor/other';
    env.LOGBOOK_MODEL_URL = 'https://router.example.test/api/v1/';
    const fake = model();
    await read();
    expect(fake.sent[0]!.url).toBe('https://router.example.test/api/alpha/decisions');
    expect(await fake.sent[0]!.json()).not.toHaveProperty('provider');
  });

  it('never sends the key in the clear', async () => {
    env.LOGBOOK_MODEL_URL = 'http://router.example.test/api/v1';
    const fake = model();
    await read(502);
    expect(fake.sent).toHaveLength(0);
  });

  it('refuses bad input before anything is sent', async () => {
    const fake = model();
    expect(await read(400, { ...words, text: '  ' })).toBe('Write up to 500 characters.\n');
    expect(await read(400, { ...words, text: 'a'.repeat(501) })).toBe('Write up to 500 characters.\n');
    expect(await read(400, { ...words, today: 'tomorrow' })).toBe('Say which day it is, as YYYY-MM-DD.\n');
    await read(400, { ...words, extra: 1 });
    expect((await call('POST', '/api/assist/read', words, 'text/plain')).status).toBe(415);
    expect(fake.sent).toHaveLength(0);
  });

  it.each([
    ['down', { status: 500 }],
    ['answering without the answers', { answers: {} }],
    ['answering out of range', { answers: { ...heavyAndClear, weight: { score: 7 } } }],
    ['answering the wrong kind', { answers: { ...heavyAndClear, weight: { type: 'noul', score: 1 } } }],
  ])('says the model did not answer when it is %s', async (_, over) => {
    model(over);
    expect(await read(502)).toBe('the model did not answer\n');
  });

  it('gives up on a slow model, and holds nothing against the cap', async () => {
    vi.spyOn(AbortSignal, 'timeout').mockReturnValue(AbortSignal.abort(new DOMException('slow', 'TimeoutError')));
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, init) => {
      init!.signal!.throwIfAborted();
      return new Response();
    });
    expect(await read(502)).toBe('the model did not answer\n');
    expect(AbortSignal.timeout).toHaveBeenCalledWith(6000);
    expect(await calls()).toStrictEqual([]);
  });

  it('stops at the cap, and adding by hand still works', async () => {
    env.LOGBOOK_MODEL_CAP_USD = '0.001';
    const fake = model();
    await read();
    expect(await read(503)).toBe("this month's model budget is used up\n");
    expect(fake.sent).toHaveLength(1);
    expect((await status()).paused).toBe(true);
    await send('POST', '/api/todos', { title: 'by hand' }, 201);
  });

  it('counts only this month', async () => {
    env.LOGBOOK_MODEL_CAP_USD = '1';
    await env.DB.prepare(
      "INSERT INTO model_calls VALUES ('old', 'read', 'm', 9, 0, 0, 'o', '2020-01-31T23:59:59.000000000Z')",
    ).run();
    model();
    await read();
    expect((await status()).spent_usd).toBe(0.001);
  });

  it('counts calls still out against the cap', async () => {
    env.LOGBOOK_MODEL_CAP_USD = '0.0005';
    let release = () => {};
    const fake = model({ hold: new Promise<void>((resolve) => (release = resolve)) });
    const first = read();
    await vi.waitFor(() => expect(fake.sent).toHaveLength(1));
    expect(await read(503)).toBe("this month's model budget is used up\n");
    release();
    await first;
    expect(await calls()).toStrictEqual([{ purpose: 'read', model: 'typesafe/jev-1.16', cost_usd: 0.001 }]);
  });

  it('is off when switched off', async () => {
    await setting(false);
    const fake = model();
    expect(await read(503)).toBe('the model is switched off\n');
    expect(await interview([you('x')], 503)).toBe('the model is switched off\n');
    expect((await status()).on).toBe(false);
    expect(fake.sent).toHaveLength(0);
  });
});

describe('the interview', () => {
  const draft = (d: object) => JSON.stringify(d);

  it("keeps the person's own words", async () => {
    const fake = model({
      chat: `\`\`\`json\n${draft({ question: 'When do you need it done by?', title: 'Sort out the garage', due_on: '2031-01-15', first_step: '', notes: '' })}\n\`\`\``,
    });
    expect(await interview([you('sort out the garage')])).toStrictEqual({
      question: 'When do you need it done by?',
      title: 'Sort out the garage',
    });
    const request = fake.sent[0]!;
    expect(request.url).toBe('https://openrouter.ai/api/v1/chat/completions');
    const body = (await request.json()) as any;
    expect(body).toMatchObject({
      model: 'deepseek/deepseek-v4.1-flash-1214',
      max_tokens: 1500,
      reasoning_effort: 'low',
      provider: { zdr: true },
      response_format: { type: 'json_schema' },
    });
    expect(body).not.toHaveProperty('tools');
    expect(body.messages[1].content).toBe('Today is Monday 2031-01-06.\n\nPerson: sort out the garage\n');
    // Invented words are dropped (decision 23).
    fake.chat = draft({
      question: '',
      title: 'Declutter and reorganize your workshop space',
      first_step: 'Buy shelving units',
      notes: 'the old paint tins',
    });
    expect(
      await interview([you('sort out the garage'), app('Anything first?'), you('move the old paint tins')]),
    ).toStrictEqual({ question: '', title: 'Sort out the garage', notes: 'the old paint tins' });
    expect((await calls())[0]).toStrictEqual({
      purpose: 'interview',
      model: 'deepseek/deepseek-v4.1-flash-1214',
      cost_usd: 0.002,
    });
  });

  it('drops short invented words, and keeps short ones that were typed', async () => {
    const fake = model({
      chat: draft({ question: '', title: 'Sort out the garage', first_step: 'Buy gas', notes: 'Pay tax' }),
    });
    expect(await interview([you('sort out the garage')])).toStrictEqual({
      question: '',
      title: 'Sort out the garage',
    });
    fake.chat = draft({ question: '', title: 'sort out the garage', first_step: 'Buy gas' });
    expect(await interview([you('sort out the garage, but buy gas')])).toStrictEqual({
      question: '',
      title: 'Sort out the garage',
      first_step: 'Buy gas',
    });
  });

  it('stops asking after three questions', async () => {
    const fake = model({ chat: draft({ question: 'And another thing?', title: 'Sort out the garage' }) });
    const turns = [you('sort out the garage')];
    for (let i = 0; i < 3; i++) turns.push(app('?'), you('no'));
    expect((await interview(turns)).question).toBe('');
    expect(await fake.sent[0]!.text()).toContain('You have asked enough.');
  });

  it('refuses a talk that is not one', async () => {
    const fake = model();
    const start = 'Start with what you want to get done.\n';
    for (const bad of [[], [app('hi')], Array.from({ length: 13 }, () => you('x'))]) {
      expect(await interview(bad, 400)).toBe(start);
    }
    expect(await interview([you('x'), { who: 'them', text: 'x' }], 400)).toBe("Each line is yours or Logbook's.\n");
    await interview([{ who: 'you', text: 'x', more: 1 }], 400);
    await interview(['x'], 400);
    expect(fake.sent).toHaveLength(0);
  });

  it('takes twelve long lines', async () => {
    model({ chat: draft({ question: '', title: 'x' }) });
    await interview(Array.from({ length: 12 }, () => you('é'.repeat(500))));
  });

  it('says the model did not answer a reply that is not JSON', async () => {
    const fake = model({ chat: 'Sure! Here you go.' });
    expect(await interview([you('sort out the garage')], 502)).toBe('the model did not answer\n');
    // It was paid for all the same.
    expect(await calls()).toHaveLength(1);
    fake.chat = '{"title": 5}';
    await interview([you('sort out the garage')], 502);
  });
});
