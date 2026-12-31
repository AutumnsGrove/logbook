// Calendar days are the phone's own, written YYYY-MM-DD, so weeks and months are the person's.

const pad = (n: number) => String(n).padStart(2, '0');

export const dayString = (d: Date): string =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

/** Local midnight of a day. */
export function dayDate(day: string): Date {
  const [y = 0, m = 1, d = 1] = day.split('-').map(Number);
  return new Date(y, m - 1, d);
}

export function addDays(day: string, n: number): string {
  const d = dayDate(day);
  d.setDate(d.getDate() + n);
  return dayString(d);
}

// Rounded, because a day is 23 or 25 hours when the clocks change.
export const daysBetween = (from: string, to: string): number =>
  Math.round((dayDate(to).getTime() - dayDate(from).getTime()) / 86_400_000);

/** The Monday to Sunday week holding a day. */
export function weekDays(day: string): string[] {
  const monday = addDays(day, -((dayDate(day).getDay() + 6) % 7));
  return Array.from({ length: 7 }, (_, i) => addDays(monday, i));
}

/** "Wednesday 30 December". */
export function longDate(day: string): string {
  const d = dayDate(day);
  const weekday = d.toLocaleDateString('en-GB', { weekday: 'long' });
  const month = d.toLocaleDateString('en-GB', { month: 'long' });
  return `${weekday} ${d.getDate()} ${month}`;
}

export function dueLabel(due: string | undefined, today: string): string {
  if (!due) return 'No date';
  const n = daysBetween(today, due);
  if (n === 0) return 'Due today';
  if (n === 1) return 'Due tomorrow';
  if (n < 0) return n === -1 ? '1 day late' : `${-n} days late`;
  return longDate(due);
}

export function ago(day: string, today: string): string {
  const n = daysBetween(day, today);
  if (n <= 0) return 'Today';
  return n === 1 ? 'Yesterday' : `${n} days ago`;
}

export const monthOf = (day: string): string => day.slice(0, 7);

export function monthDays(month: string): { from: string; to: string } {
  const [y = 0, m = 1] = month.split('-').map(Number);
  return { from: `${month}-01`, to: dayString(new Date(y, m, 0)) };
}

export function addMonths(month: string, n: number): string {
  const [y = 0, m = 1] = month.split('-').map(Number);
  return monthOf(dayString(new Date(y, m - 1 + n, 1)));
}

export const monthName = (month: string): string =>
  dayDate(`${month}-01`).toLocaleDateString('en-GB', { month: 'long', year: 'numeric' });
