// What the screens show, worked out from the data. Counts say what happened, never a score
// (decision 35).
import type { Goal, Habit, LastDone, Todo } from './api';
import { dayString, daysBetween, monthDays, weekDays } from './dates';

export type Data = { todos: Todo[]; habits: Habit[]; lastDones: LastDone[]; goals: Goal[] };

export const doneDay = (t: Todo): string | undefined =>
  t.done_at ? dayString(new Date(t.done_at)) : undefined;

// Heaviest first so what matters sorts up (decision 32), then the nearest date, then the oldest.
const byPressure = (a: Todo, b: Todo): number =>
  Number(!!b.pinned) - Number(!!a.pinned) ||
  (b.weight ?? 0) - (a.weight ?? 0) ||
  (a.due_on ?? '9999').localeCompare(b.due_on ?? '9999') ||
  a.created_at.localeCompare(b.created_at);

export function groupTodos(todos: Todo[], today: string) {
  const open = todos.filter((t) => !t.done_at).sort(byPressure);
  const done = todos.filter((t) => t.done_at);
  return {
    today: open.filter((t) => t.due_on && t.due_on <= today),
    later: open
      .filter((t) => !t.due_on || t.due_on > today)
      .sort((a, b) => (a.due_on ?? '9999').localeCompare(b.due_on ?? '9999') || byPressure(a, b)),
    doneToday: done.filter((t) => doneDay(t) === today),
    doneEarlier: done.filter((t) => doneDay(t) !== today),
    late: open.filter((t) => t.due_on && t.due_on < today).length,
    open: open.length,
  };
}

/** What the orange card holds: a pinned to-do, else the most pressing one that is due. */
export function pinnedTodo(todos: Todo[], today: string) {
  const open = todos.filter((t) => !t.done_at).sort(byPressure);
  const pinned = open.find((t) => t.pinned);
  if (pinned) return { todo: pinned, pinned: true };
  const due = open.find((t) => t.due_on && t.due_on <= today);
  return due ? { todo: due, pinned: false } : undefined;
}

/** Today's list on the dashboard: due first, then a few undated ones on a quiet day. */
export function openForToday(todos: Todo[], today: string, fill = 3): Todo[] {
  const front = pinnedTodo(todos, today)?.todo.id;
  const open = todos.filter((t) => !t.done_at && t.id !== front).sort(byPressure);
  const due = open.filter((t) => t.due_on && t.due_on <= today);
  const undated = open.filter((t) => !t.due_on);
  return [...due, ...undated.slice(0, Math.max(0, fill - due.length))];
}

const within = (day: string, from: string, to: string) => day >= from && day <= to;

export const weekCount = (days: string[], today: string): number => {
  const week = weekDays(today);
  return days.filter((d) => week.includes(d)).length;
};

export function doneCount(data: Data, from: string, to: string): number {
  const count = (days: string[]) => days.filter((d) => within(d, from, to)).length;
  return (
    data.todos.filter((t) => t.done_at && within(doneDay(t)!, from, to)).length +
    data.habits.reduce((n, h) => n + count(h.days), 0) +
    data.lastDones.reduce((n, l) => n + count(l.days), 0) +
    data.goals.reduce((n, g) => n + count(g.entries.map((e) => e.day)), 0)
  );
}

export const lastDay = (item: LastDone): string | undefined => item.days.at(-1);

export function isDue(item: LastDone, today: string): boolean {
  const last = lastDay(item);
  return !!last && item.usual_days > 0 && daysBetween(last, today) > item.usual_days;
}

/** The activity after the last one logged, going back to the start at the end (decision 31). */
export function nextInLoop(goal: Goal): string | undefined {
  if (goal.loop.length === 0) return undefined;
  // Entries are newest first.
  for (const entry of goal.entries) {
    const at = goal.loop.indexOf(entry.title);
    if (at >= 0) return goal.loop[(at + 1) % goal.loop.length];
  }
  return goal.loop[0];
}

export type Suggestion = { title: string; why: string; about: 'todo' | 'goal'; id: string };

export function suggestion(
  todos: Todo[],
  goals: Goal[],
  mood: number | undefined,
): Suggestion | undefined {
  // A good mood surfaces easy things (decision 36).
  if (mood !== undefined && mood >= 4) {
    const easy = todos.find((t) => !t.done_at && t.weight === 1);
    if (easy) {
      return {
        title: `A good day for an easy one: ${easy.title}`,
        why: 'Only if you feel like it',
        about: 'todo',
        id: easy.id,
      };
    }
  }
  for (const goal of goals) {
    const next = nextInLoop(goal);
    if (next) {
      return {
        title: `You could ${next.charAt(0).toLowerCase()}${next.slice(1)} today.`,
        why: `For your goal · ${goal.title}`,
        about: 'goal',
        id: goal.id,
      };
    }
  }
  return undefined;
}

/** The headline's two weights: the first words bold, the rest soft (mockups). */
export function splitTitle(title: string): [string, string] {
  const words = title.split(' ');
  const lead = words.length > 2 ? 2 : 1;
  return [words.slice(0, lead).join(' '), words.slice(lead).join(' ')];
}

const times = (n: number) => (n === 1 ? 'once' : `${n} times`);

/** The month as a receipt. `todos` must hold everything finished in that month. */
export function receipt(month: string, data: Data) {
  const { from, to } = monthDays(month);
  const counts = new Map<string, number>();
  const tally = (title: string, n: number) => {
    if (n) counts.set(title, (counts.get(title) ?? 0) + n);
  };
  const count = (days: string[]) => days.filter((d) => within(d, from, to)).length;
  const finished = new Set<string>();
  for (const t of data.todos) {
    if (!t.done_at || !within(doneDay(t)!, from, to)) continue;
    finished.add(t.title);
    tally(t.title, 1);
  }
  for (const h of data.habits) tally(h.title, count(h.days));
  for (const l of data.lastDones) tally(l.title, count(l.days));
  for (const g of data.goals) {
    for (const e of g.entries) if (within(e.day, from, to)) tally(e.title, 1);
  }
  const rows = [...counts].map(([title, n]) => ({
    title,
    value: n === 1 && finished.has(title) ? 'done' : times(n),
  }));
  const total = [...counts.values()].reduce((a, b) => a + b, 0);
  return { rows, total };
}
