/** A refused request replies in plain words; the app shows the text as it is (docs/API.md). */
export function plain(status: number, text: string): Response {
  return new Response(`${text}\n`, {
    status,
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
  });
}

export const notFound = () => plain(404, '404 page not found');

export const notAllowed = () => plain(405, 'Method Not Allowed');

/** The same response with these headers set. Responses from bindings cannot be changed in place. */
export function withHeaders(res: Response, headers: Record<string, string>): Response {
  const copy = new Response(res.body, res);
  for (const [name, value] of Object.entries(headers)) copy.headers.set(name, value);
  return copy;
}

export const reads = (method: string) => method === 'GET' || method === 'HEAD';
