// The two calls to OpenRouter, direct (decision 65): a decision request for the weight, and one chat
// completion for the interview. No tools and no agent loop (decisions 23 and 58).
import type { Env } from '../env';

export type Access = {
  key: string;
  base: string;
  zdr: boolean;
  capUSD: number;
  decisionModel: string;
  chatModel: string;
};

/** This copy's model access, with the board's defaults. Without a key there is none. */
export function access(env: Env): Access | undefined {
  const key = env.LOGBOOK_MODEL_KEY?.trim();
  if (!key) return undefined;
  const cap = Number(env.LOGBOOK_MODEL_CAP_USD || '5');
  return {
    key,
    base: (env.LOGBOOK_MODEL_URL || 'https://openrouter.ai/api/v1').replace(/\/+$/, ''),
    // Anything but a clear "false" keeps to providers that keep nothing.
    zdr: env.LOGBOOK_MODEL_ZDR !== 'false',
    // A cap that is not a number of dollars spends nothing.
    capUSD: Number.isFinite(cap) && cap >= 0 ? cap : 0,
    decisionModel: env.LOGBOOK_DECISION_MODEL || 'typesafe/jev-1.16',
    chatModel: env.LOGBOOK_CHAT_MODEL || 'deepseek/deepseek-v4.1-flash-1214',
  };
}

export type Usage = { cost: number; promptTokens: number; completionTokens: number };

// Used only when a reply reports tokens and no price, so the cap is never blind.
const unpricedPerToken = 5 / 1e6;

function usage(raw: any, prompt: string, completion: string): Usage {
  const count = (value: unknown) => (Number.isFinite(value) && (value as number) > 0 ? (value as number) : 0);
  const promptTokens = Math.round(count(raw?.[prompt]));
  const completionTokens = Math.round(count(raw?.[completion]));
  const cost = Number.isFinite(raw?.cost)
    ? count(raw.cost)
    : (promptTokens + completionTokens) * unpricedPerToken;
  return { cost, promptTokens, completionTokens };
}

async function post(to: Access, url: string, body: object, timeout: number): Promise<any> {
  const { protocol, hostname } = new URL(url);
  // The key never travels in the clear, except to a stand-in on this machine.
  if (protocol !== 'https:' && !['localhost', '127.0.0.1'].includes(hostname)) {
    throw new Error('LOGBOOK_MODEL_URL must be an https address');
  }
  const res = await fetch(url, {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${to.key}`,
      'Content-Type': 'application/json',
      'HTTP-Referer': 'https://github.com/AutumnsGrove/logbook',
      'X-Title': 'Logbook',
    },
    body: JSON.stringify(to.zdr ? { ...body, provider: { zdr: true } } : body),
    redirect: 'manual',
    signal: AbortSignal.timeout(timeout),
  });
  if (!res.ok) {
    await res.body?.cancel();
    throw new Error(`the model provider answered ${res.status}`);
  }
  return res.json();
}

/** The Jev models have the older System One path; every other id uses the Decisions API. */
function decisionURL({ base, decisionModel }: Access): string {
  const name = decisionModel.replace(/^~/, '').split('/').pop()!.toLowerCase();
  if (name.startsWith('jev')) return `${base}/systemone`;
  return `${new URL(base).origin}/api/alpha/decisions`;
}

export async function decide(to: Access, state: string, questions: object) {
  const res = await post(
    to,
    decisionURL(to),
    { model: to.decisionModel, state, questions },
    6_000,
  );
  return { answers: res?.answers, usage: usage(res?.usage, 'input_tokens', 'output_tokens') };
}

export async function chat(to: Access, messages: object[], format: object) {
  const res = await post(
    to,
    `${to.base}/chat/completions`,
    {
      model: to.chatModel,
      messages,
      // Room for a model that thinks first: too little and it answers with nothing.
      max_tokens: 1500,
      reasoning_effort: 'low',
      response_format: format,
    },
    20_000,
  );
  const content: unknown = res?.choices?.[0]?.message?.content;
  return {
    content: typeof content === 'string' ? content : '',
    usage: usage(res?.usage, 'prompt_tokens', 'completion_tokens'),
  };
}
