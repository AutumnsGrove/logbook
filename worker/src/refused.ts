/** What the person can do about a request, with its status: thrown anywhere under /api. */
export class Refused extends Error {
  constructor(
    readonly status: number,
    text: string,
  ) {
    super(text);
  }
}

export const invalid = (text: string) => new Refused(400, text);
export const missing = (text: string) => new Refused(404, text);
