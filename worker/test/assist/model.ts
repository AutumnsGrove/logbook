// A made-up OpenRouter: decisions at /systemone, chat at /chat/completions.
import { env } from 'cloudflare:workers';
import { vi } from 'vitest';

export const heavyAndClear = {
  needs_questions: { type: 'noul', noul: 0.1 },
  weight: { type: 'score', score: 1.8 },
};

export type Model = {
  answers: unknown;
  chat: string;
  status: number;
  sent: Request[];
  /** Resolves when the call may answer. */
  hold?: Promise<void>;
};

export function model(over: Partial<Model> = {}): Model {
  const fake: Model = { answers: heavyAndClear, chat: '', status: 200, sent: [], ...over };
  vi.spyOn(globalThis, 'fetch').mockImplementation(async (input, init) => {
    const request = new Request(input as RequestInfo, init);
    fake.sent.push(request.clone());
    await fake.hold;
    if (fake.status !== 200) {
      return Response.json({ error: { message: 'no' } }, { status: fake.status });
    }
    if (request.url.endsWith('/chat/completions')) {
      return Response.json({
        choices: [{ message: { role: 'assistant', content: fake.chat } }],
        usage: { prompt_tokens: 200, completion_tokens: 50, cost: 0.002 },
      });
    }
    return Response.json({
      answers: fake.answers,
      usage: { input_tokens: 100, output_tokens: 0, cost: 0.001 },
    });
  });
  return fake;
}

export const calls = async () =>
  (await env.DB.prepare('SELECT purpose, model, cost_usd FROM model_calls ORDER BY id').all())
    .results;
