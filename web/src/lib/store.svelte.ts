// What the screens share. Every write goes through run(), which reloads afterwards and keeps the
// server's own sentence when it refuses.
import {
  doneBetween,
  getSettings,
  listGoals,
  listHabits,
  listLastDone,
  listMoods,
  listTodos,
  saveSettings,
  type Goal,
  type Habit,
  type LastDone,
  type Mood,
  type Settings,
  type Todo,
} from './api';
import { addDays, dayDate, dayString, monthDays, monthOf, weekDays } from './dates';
import { applyLook } from './theme';

type Toast = { text: string; undo?: () => Promise<unknown>; bad?: boolean };
export type Kind = 'todo' | 'habit' | 'last' | 'goal';

const fallback: Settings = {
  appearance: 'auto',
  accent: 'ink',
  suggest_weights: true,
  mood_on_open: true,
  reminders: false,
  quiet_from: '22:00',
  quiet_to: '08:00',
  timezone: 'UTC',
  widgets: ['pinned', 'week', 'first', 'today', 'again', 'suggestion', 'goal', 'checkin'],
};

class App {
  todos = $state<Todo[]>([]);
  /** Finished since the start of last week, or of this month, whichever is earlier. */
  recent = $state<Todo[]>([]);
  habits = $state<Habit[]>([]);
  lastDones = $state<LastDone[]>([]);
  goals = $state<Goal[]>([]);
  moods = $state<Mood[]>([]);
  settings = $state<Settings>(fallback);
  loaded = $state(false);
  offline = $state(false);
  toast = $state<Toast>();
  today = $state(dayString(new Date()));
  adding = $state<Kind>();
  /** A to-do getting details through the few questions. */
  detailing = $state<Todo>();
  askingMood = $state(false);

  /** The latest mood given today. */
  get mood(): number | undefined {
    return this.moods.findLast((m) => m.day === this.today)?.value;
  }

  private timer: ReturnType<typeof setTimeout> | undefined;
  private latest = 0;

  say(toast: Toast): void {
    clearTimeout(this.timer);
    this.toast = toast;
    // Long enough to reach an Undo.
    this.timer = setTimeout(() => (this.toast = undefined), toast.undo || toast.bad ? 7000 : 3000);
  }

  async load(): Promise<void> {
    const turn = ++this.latest;
    this.today = dayString(new Date());
    const lastWeek = addDays(weekDays(this.today)[0]!, -7);
    const month = monthDays(monthOf(this.today)).from;
    const since = lastWeek < month ? lastWeek : month;
    try {
      const [todos, recent, habits, lastDones, goals, moods, settings] = await Promise.all([
        listTodos(),
        doneBetween(dayDate(since), dayDate(addDays(this.today, 1))),
        listHabits(),
        listLastDone(),
        listGoals(),
        listMoods(since, this.today),
        getSettings(),
      ]);
      // A slower, older load must not overwrite a newer one.
      if (turn !== this.latest) return;
      Object.assign(this, { todos, recent, habits, lastDones, goals, moods, settings });
      applyLook(settings);
      this.offline = false;
      this.loaded = true;
    } catch {
      if (turn === this.latest) this.offline = true;
    }
  }

  /** Runs a write. False when it was refused, so the caller keeps what was typed. */
  async run(write: () => Promise<unknown>, said?: Toast): Promise<boolean> {
    try {
      await write();
    } catch (error) {
      const why = error instanceof TypeError ? 'Could not reach the server.' : undefined;
      this.say({ text: why ?? (error as Error).message, bad: true });
      await this.load();
      return false;
    }
    if (said) this.say(said);
    await this.load();
    return true;
  }

  async change(part: Partial<Settings>): Promise<boolean> {
    // Before the first load these are only defaults, and saving them would undo the real ones.
    if (!this.loaded) return false;
    const next = { ...this.settings, ...part };
    this.settings = next;
    applyLook(next);
    return this.run(() => saveSettings(next));
  }
}

export const app = new App();
