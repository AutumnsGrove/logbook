import { describe, expect, it } from 'vitest';
import { answer, draft, needsQuestions, readDue, startInterview, suggestWeight } from './assist';

const today = '2031-01-05'; // Sunday

describe('reading a date out of the words', () => {
  it('takes the date and leaves the rest as said', () => {
    expect(readDue('renew the car registration before the 15th', today)).toEqual({
      title: 'Renew the car registration',
      due: '2031-01-15',
    });
    expect(readDue('post the parcel tomorrow', today)).toEqual({
      title: 'Post the parcel',
      due: '2031-01-06',
    });
    expect(readDue('Call the plumber on Friday', today).due).toBe('2031-01-10');
    expect(readDue('pay rent by the 3rd', today).due).toBe('2031-02-03');
    expect(readDue('book flights by 2 March', today).due).toBe('2031-03-02');
    expect(readDue('send the form january 2nd', today).due).toBe('2032-01-02');
    expect(readDue('tidy up today', today).due).toBe('2031-01-05');
  });

  it('leaves words alone when they are not a date', () => {
    expect(readDue('Water the plants', today)).toEqual({ title: 'Water the plants' });
    expect(readDue('read the 100th page', today).due).toBeUndefined();
    expect(readDue('cook sunday roast', today)).toEqual({ title: 'Cook sunday roast' });
    expect(readDue("read today's paper", today)).toEqual({ title: "Read today's paper" });
    expect(readDue('ring the bank friday', today).due).toBe('2031-01-10');
    // Nothing but a date is still a title.
    expect(readDue('tomorrow', today).title).toBe('Tomorrow');
  });
});

describe('weight', () => {
  it('is a guess from the words and the date', () => {
    expect(suggestWeight('renew the car registration', undefined, today)).toBe(3);
    expect(suggestWeight('water the plants', '2031-01-06', today)).toBe(3);
    expect(suggestWeight('ring the dentist', undefined, today)).toBe(2);
    expect(suggestWeight('sort the photo box', undefined, today)).toBe(1);
  });
});

describe('the few questions', () => {
  it('asks only when the words are vague', () => {
    expect(needsQuestions('get the car registration sorted')).toBe(true);
    expect(needsQuestions('plan the trip')).toBe(true);
    expect(needsQuestions('post the parcel')).toBe(false);
  });

  it('arranges the answers and invents nothing', () => {
    let talk = startInterview('get the car registration sorted', today);
    expect(talk.bubbles.at(-1)).toEqual({ who: 'app', text: 'When do you need it done by?' });
    talk = answer(talk, 'the 15th', today);
    talk = answer(talk, 'find the insurance details', today);
    talk = answer(talk, 'bring the old certificate', today);
    expect(draft(talk)).toEqual({
      title: 'Get the car registration sorted',
      due_on: '2031-01-15',
      first_step: 'Find the insurance details',
      notes: 'Bring the old certificate',
    });
  });

  it('takes no for an answer and keeps what it cannot read', () => {
    let talk = startInterview('plan the trip', today);
    talk = answer(talk, 'before the summer', today);
    talk = answer(talk, 'no', today);
    expect(draft(talk)).toEqual({ title: 'Plan the trip', notes: 'Done by: before the summer' });
  });

  it('skips the date question when the words already have one', () => {
    const talk = startInterview('plan the trip by friday', today);
    expect(talk.bubbles.at(-1)?.text).toBe('Anything you need to do first?');
    expect(draft(talk).due_on).toBe('2031-01-10');
  });
});
