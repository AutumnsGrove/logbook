import { describe, expect, it } from 'vitest';
import {
  addDays,
  ago,
  dayString,
  daysBetween,
  dueLabel,
  monthDays,
  monthName,
  weekDays,
} from './dates';

describe('days', () => {
  it('counts in the local calendar, across months and years', () => {
    expect(dayString(new Date(2031, 0, 5, 23, 59))).toBe('2031-01-05');
    expect(addDays('2030-12-31', 1)).toBe('2031-01-01');
    expect(daysBetween('2031-03-28', '2031-04-02')).toBe(5);
  });

  it('starts the week on Monday', () => {
    const week = weekDays('2031-01-05'); // a Sunday
    expect(week[0]).toBe('2030-12-30');
    expect(week[6]).toBe('2031-01-05');
  });

  it('says when something is due', () => {
    expect(dueLabel(undefined, '2031-01-05')).toBe('No date');
    expect(dueLabel('2031-01-05', '2031-01-05')).toBe('Due today');
    expect(dueLabel('2031-01-06', '2031-01-05')).toBe('Due tomorrow');
    expect(dueLabel('2031-01-04', '2031-01-05')).toBe('1 day late');
    expect(dueLabel('2031-01-02', '2031-01-05')).toBe('3 days late');
    expect(dueLabel('2031-01-16', '2031-01-05')).toBe('Thursday 16 January');
  });

  it('says how long ago', () => {
    expect(ago('2031-01-05', '2031-01-05')).toBe('Today');
    expect(ago('2031-01-04', '2031-01-05')).toBe('Yesterday');
    expect(ago('2030-12-30', '2031-01-05')).toBe('6 days ago');
  });

  it('knows a month', () => {
    expect(monthDays('2032-02')).toEqual({ from: '2032-02-01', to: '2032-02-29' });
    expect(monthName('2031-01')).toBe('January 2031');
  });
});
