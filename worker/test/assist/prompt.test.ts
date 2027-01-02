// The wording is data that was chosen by measurement: a new one is promoted only through the
// weighting bench (decision 61), in internal/assist/prompt.go. The hosted copy carries the same
// words, and this holds them byte for byte so the two cannot drift apart unnoticed.
import { describe, expect, it } from 'vitest';
import assist from '../../../internal/assist/assist.go?raw';
import go from '../../../internal/assist/prompt.go?raw';
import { defaultPrompt, system } from '../../src/assist/prompt';

const literal = /"(?:[^"\\\n]|\\.)*"/g;

/** A field of DefaultPrompt: Go's string pieces, joined. */
function field(name: string): string[] {
  const block = go.slice(go.indexOf('var DefaultPrompt'), go.indexOf('// Validate refuses'));
  const from = block.indexOf(`${name}:`);
  expect(from, name).toBeGreaterThan(0);
  const rest = block.slice(from + name.length + 1);
  const value = /^\s*(?:\[\]string\{([^}]*)\}|((?:"(?:[^"\\\n]|\\.)*"\s*\+?\s*)+))/.exec(rest)!;
  const pieces = (value[1] ?? value[2]!).match(literal)!.map((p) => JSON.parse(p) as string);
  return value[1] === undefined ? [pieces.join('')] : pieces;
}

describe('the prompt', () => {
  it('is internal/assist/prompt.go, byte for byte', () => {
    expect([defaultPrompt.name]).toStrictEqual(field('Name'));
    expect([defaultPrompt.ask]).toStrictEqual(field('Ask'));
    expect([defaultPrompt.weight]).toStrictEqual(field('Weight'));
    expect(defaultPrompt.levels).toStrictEqual(field('Levels'));
  });

  it("keeps the interview's instructions of assist.go", () => {
    expect(system).toBe(/const system = `([^`]*)`/.exec(assist)![1]);
  });
});
