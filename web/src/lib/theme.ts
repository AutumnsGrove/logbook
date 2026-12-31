import type { Accent, Appearance } from './api';

type Look = { appearance: Appearance; accent: Accent };

const key = 'logbook-look';
const dark = () => window.matchMedia('(prefers-color-scheme: dark)').matches;

/** Puts the chosen look on the page, and remembers it for the next first paint. */
export function applyLook(look: Look): void {
  const theme = look.appearance === 'auto' ? (dark() ? 'dark' : 'light') : look.appearance;
  const root = document.documentElement;
  root.dataset.theme = theme;
  root.dataset.accent = look.accent;
  document
    .querySelector('meta[name="theme-color"]')
    ?.setAttribute('content', theme === 'dark' ? '#0d0d10' : '#eaeaee');
  localStorage.setItem(key, JSON.stringify(look));
}

export function rememberedLook(): Look {
  try {
    const saved = JSON.parse(localStorage.getItem(key) ?? '') as Look;
    if (saved.appearance && saved.accent) return saved;
  } catch {
    // Nothing remembered yet.
  }
  return { appearance: 'auto', accent: 'ink' };
}
