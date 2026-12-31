import { describe, expect, it } from 'vitest';
import type { Goal, Habit, LastDone, Todo } from './api';
import {
  doneCount,
  groupTodos,
  isDue,
  nextInLoop,
  openForToday,
  pinnedTodo,
  receipt,
  splitTitle,
  suggestion,
  weekCount,
} from './view';

const today = '2031-01-08'; // Wednesday
const at = (day: string) => new Date(`${day}T12:00:00`).toISOString();
const todo = (id: string, more: Partial<Todo> = {}): Todo => ({
  id,
  title: id,
  created_at: at('2031-01-01'),
  ...more,
});
const habit: Habit = {
  id: 'h',
  title: 'Stretch',
  per_week: 5,
  created_at: at('2031-01-01'),
  days: ['2031-01-02', '2031-01-06', '2031-01-08'],
};
const plants: LastDone = {
  id: 'l',
  title: 'Water the plants',
  usual_days: 5,
  created_at: at('2031-01-01'),
  days: ['2031-01-02'],
};
const goal: Goal = {
  id: 'g',
  kind: 'yearly',
  title: 'Bake more bread',
  year: 2031,
  loop: ['Try a new loaf', 'Bake it again'],
  steps: [],
  entries: [{ id: 'e', title: 'Try a new loaf', day: '2031-01-07' }],
  created_at: at('2031-01-01'),
};

describe('to-dos on screen', () => {
  const todos = [
    todo('later', { due_on: '2031-02-01' }),
    todo('undated', { weight: 1 }),
    todo('due', { due_on: today, weight: 2 }),
    todo('late', { due_on: '2031-01-06', weight: 3, pinned: true }),
    todo('done', { done_at: at(today) }),
    todo('old', { done_at: at('2030-12-01') }),
  ];

  it('groups them', () => {
    const groups = groupTodos(todos, today);
    expect(groups.today.map((t) => t.id)).toEqual(['late', 'due']);
    expect(groups.later.map((t) => t.id)).toEqual(['later', 'undated']);
    expect(groups.doneToday.map((t) => t.id)).toEqual(['done']);
    expect(groups.doneEarlier.map((t) => t.id)).toEqual(['old']);
    expect(groups.late).toBe(1);
  });

  it('puts the pinned one in front and fills a quiet day with undated ones', () => {
    expect(pinnedTodo(todos, today)?.todo.id).toBe('late');
    expect(pinnedTodo(todos, today)?.pinned).toBe(true);
    expect(openForToday(todos, today).map((t) => t.id)).toEqual(['due', 'undated']);
    expect(pinnedTodo([todo('a')], today)).toBeUndefined();
  });
});

describe('the rest of the day', () => {
  const data = {
    todos: [todo('done', { done_at: at('2031-01-07') })],
    habits: [habit],
    lastDones: [plants],
    goals: [goal],
  };

  it('counts what got done', () => {
    expect(weekCount(habit.days, today)).toBe(2);
    // This week: a to-do, two habit days and a goal entry.
    expect(doneCount(data, '2031-01-06', '2031-01-12')).toBe(4);
    expect(doneCount(data, '2030-12-30', '2031-01-05')).toBe(2);
  });

  it('knows when something is due again', () => {
    expect(isDue(plants, today)).toBe(true);
    expect(isDue({ ...plants, usual_days: 0 }, today)).toBe(false);
    expect(isDue({ ...plants, days: [today] }, today)).toBe(false);
  });

  it('follows the loop round', () => {
    expect(nextInLoop(goal)).toBe('Bake it again');
    expect(nextInLoop({ ...goal, entries: [] })).toBe('Try a new loaf');
    expect(nextInLoop({ ...goal, loop: [] })).toBeUndefined();
  });

  it('suggests an easy one on a good day, otherwise the goal', () => {
    const todos = [todo('easy', { weight: 1 }), todo('hard', { weight: 3 })];
    expect(suggestion(todos, [goal], 4.5)?.title).toBe('A good day for an easy one: easy');
    expect(suggestion(todos, [goal], 3)).toEqual({
      title: 'You could bake it again today.',
      why: 'For your goal · Bake more bread',
      about: 'goal',
      id: 'g',
    });
    expect(suggestion(todos, [], undefined)).toBeUndefined();
  });

  it('splits a headline', () => {
    expect(splitTitle('Renew the car registration')).toEqual(['Renew the', 'car registration']);
    expect(splitTitle('Bake more bread')).toEqual(['Bake more', 'bread']);
    expect(splitTitle('Stretch')).toEqual(['Stretch', '']);
  });

  it('writes the month receipt', () => {
    const got = receipt('2031-01', data);
    expect(got.rows).toEqual([
      { title: 'done', value: 'done' },
      { title: 'Stretch', value: '3 times' },
      { title: 'Water the plants', value: 'once' },
      { title: 'Try a new loaf', value: 'once' },
    ]);
    expect(got.total).toBe(6);
  });
});
