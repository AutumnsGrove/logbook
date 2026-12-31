import { readFileSync } from 'node:fs';
import { expect, test } from 'vitest';

const read = (path: string) => readFileSync(new URL(path, import.meta.url), 'utf8');
const master = read('../../../design/icon/logbook.svg');
const ground = '#100f17';
const framing = /scale\([\d.]+\)/;

test('the maskable master differs from the master only in its scale', () => {
  const maskable = read('../../../design/icon/logbook-maskable.svg');
  expect(maskable).not.toBe(master);
  expect(maskable.replace(framing, '')).toBe(master.replace(framing, ''));
});

test('the favicon is the master', () => {
  expect(read('../../static/favicon.svg')).toBe(master);
});

test('the icon, the manifest and the page share one ground', () => {
  const manifest = JSON.parse(read('../../static/manifest.webmanifest'));
  expect(master).toContain(`fill="${ground}"`);
  expect(manifest.theme_color).toBe(ground);
  expect(manifest.background_color).toBe(ground);
  expect(read('../app.html')).toContain(`name="theme-color" content="${ground}"`);
});
