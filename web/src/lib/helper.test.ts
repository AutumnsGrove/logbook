import { describe, expect, it } from 'vitest';
import { begin, judge, reply, type Models } from './helper';

const today = '2031-01-06';
const down: Models = {
  read: () => Promise.reject(new Error('the model did not answer')),
  interview: () => Promise.reject(new Error('the model did not answer')),
};
const up: Models = {
  read: async () => ({ needs_questions: true, weight: 3 }),
  interview: async (_, turns) =>
    turns.length === 1
      ? { question: 'When is it due?', title: 'Sort out the garage' }
      : { question: '', title: 'Sort out the garage', first_step: 'move the tins' },
};

describe('judge', () => {
  it('takes the model at its word', async () => {
    expect(await judge(up, 'renew it', today)).toEqual({ needs: true, weight: 3 });
  });
  it('uses the rules without a model, or when it fails', async () => {
    const rules = { needs: true, weight: undefined };
    expect(await judge(undefined, 'sort out the garage', today)).toEqual(rules);
    expect(await judge(down, 'sort out the garage', today)).toEqual(rules);
    expect((await judge(down, 'ring the bank', today)).needs).toBe(false);
  });
});

describe('the interview', () => {
  it('asks what the model asks and keeps its draft', async () => {
    let talk = await begin(up, 'sort out the garage', today);
    expect(talk.bubbles.at(-1)?.text).toBe('When is it due?');
    talk = await reply(up, talk, 'by friday, after I move the tins', today);
    expect(talk.bubbles.at(-1)?.text).toBe('Got it. Ready when you are.');
    expect(talk.first).toBe('move the tins');
    // The date is read from the words on the device, never from the model.
    expect(talk.due).toBe('2031-01-10');
  });
  it('carries on by rules when the model drops out, losing nothing', async () => {
    let talk = await begin(up, 'sort out the garage', today);
    talk = await reply(down, talk, 'the tins are heavy', today);
    expect(talk.notes).toContain('The tins are heavy');
    expect(talk.bubbles).toHaveLength(4);
  });
  it('still reads a date typed just as the model drops out', async () => {
    let talk = await begin(up, 'sort out the garage', today);
    talk = await reply(down, talk, 'by friday', today);
    expect(talk.due).toBe('2031-01-10');
  });
  it('keeps the first date when a later reply names another day', async () => {
    // By rules alone: the date came first, so a day in the first step is not the due date.
    let talk = await begin(undefined, 'plan the trip by friday', today);
    talk = await reply(down, talk, 'book the train on tuesday', today);
    expect(talk.due).toBe('2031-01-10');
    // With the model, too.
    talk = await begin(up, 'sort out the garage by friday', today);
    talk = await reply(up, talk, 'move the tins on tuesday', today);
    expect(talk.due).toBe('2031-01-10');
    talk = await reply(down, talk, 'and sweep on thursday', today);
    expect(talk.due).toBe('2031-01-10');
  });
  it('takes no date from a rules answer about the first step', async () => {
    let talk = await begin(undefined, 'plan the trip', today);
    talk = await reply(down, talk, 'not sure yet', today);
    talk = await reply(down, talk, 'book the train on tuesday', today);
    expect(talk.due).toBeUndefined();
  });
  it('starts by rules when the model is down', async () => {
    const talk = await begin(down, 'sort out the garage', today);
    expect(talk.bubbles.at(-1)?.text).toBe('When do you need it done by?');
  });
});
