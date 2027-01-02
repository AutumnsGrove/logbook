// Signs in once, so every journey starts with the session cookie.
import { request } from '@playwright/test';

export default async function signIn() {
  const origin = process.env.E2E_ORIGIN!;
  const api = await request.newContext({ baseURL: origin, ignoreHTTPSErrors: true });
  const res = await api.post('/api/login', {
    data: { password: 'a made up passphrase' },
    headers: { Origin: origin },
  });
  if (!res.ok()) throw new Error(`could not sign in: ${res.status()} ${await res.text()}`);
  await api.storageState({ path: 'test-results/hosted-session.json' });
  await api.dispose();
}
