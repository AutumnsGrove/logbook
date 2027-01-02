// The journeys a person takes, each in a real browser against the real server, with an axe check
// of every screen. All data is made up.
import AxeBuilder from '@axe-core/playwright';
import { expect, test, type APIRequestContext, type Page } from '@playwright/test';

const origin = process.env.E2E_ORIGIN ?? 'http://127.0.0.1:18907';
const headers = { Origin: origin };

type Item = { id: string };

async function write(api: APIRequestContext, method: string, path: string, data?: unknown) {
  const res = await api.fetch(`/api${path}`, { method, data, headers });
  expect(res.ok(), `${method} ${path}: ${res.status()}`).toBeTruthy();
  return res.status() === 204 ? undefined : res.json();
}

// Every test starts from an empty app that does not stop to ask about mood.
test.beforeEach(async ({ request }) => {
  for (const kind of ['todos', 'habits', 'last-done', 'goals']) {
    for (const item of (await write(request, 'GET', `/${kind}`)) as Item[]) {
      await write(request, 'DELETE', `/${kind}/${item.id}`);
    }
  }
  const settings = await write(request, 'GET', '/settings');
  await write(request, 'PUT', '/settings', {
    ...settings,
    appearance: 'auto',
    accent: 'ink',
    mood_on_open: false,
    widgets: ['pinned', 'week', 'first', 'today', 'again', 'suggestion', 'goal', 'checkin'],
  });
});

// Problems the page itself reports, such as a blocked font or a thrown error.
function watch(page: Page): string[] {
  const problems: string[] = [];
  page.on('pageerror', (error) => problems.push(error.message));
  page.on('console', (message) => {
    if (message.type() === 'error') problems.push(message.text());
  });
  return problems;
}

async function accessible(page: Page) {
  const { violations } = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21aa'])
    .analyze();
  const found = violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(', ')}`);
  expect(found).toEqual([]);
  const sideways = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  expect(sideways, 'the page scrolls sideways').toBeLessThanOrEqual(0);
}

const toast = (page: Page, text: string | RegExp) =>
  expect(page.getByRole('status').filter({ hasText: text })).toBeVisible();

test('a to-do is added with enter, ticked, undone, changed and deleted', async ({ page }) => {
  const problems = watch(page);
  await page.goto('/todos');
  await expect(page.getByText('Nothing to do.')).toBeVisible();
  await page.getByRole('button', { name: /^Add( a to-do)?$/ }).click();
  const box = page.getByRole('textbox', { name: 'What do you want to get done?' });
  await box.fill('renew the parcel tomorrow');
  await box.press('Enter');
  await expect(page.getByText('Suggested heavy')).toBeVisible();
  await page.getByRole('button', { name: 'Done', exact: true }).click();

  const tick = page.getByRole('checkbox', { name: 'Renew the parcel' });
  await tick.click();
  await expect(tick).toBeChecked();
  await page.getByRole('button', { name: 'Undo' }).click();
  await expect(tick).not.toBeChecked();

  await page.getByRole('link', { name: /Renew the parcel/ }).click();
  await expect(page.getByRole('heading', { name: 'Renew the parcel' })).toBeVisible();
  await accessible(page);
  await page.getByRole('textbox', { name: 'Notes' }).fill('Bring the form');
  await page.getByRole('textbox', { name: 'Notes' }).blur();
  await page.getByRole('switch', { name: 'Pin to the top' }).click();
  await expect(page.getByRole('switch', { name: 'Pin to the top' })).toBeChecked();
  await page.reload();
  await expect(page.getByRole('textbox', { name: 'Notes' })).toHaveValue('Bring the form');

  await page.getByRole('button', { name: 'Delete this to-do' }).click();
  await page.getByRole('button', { name: 'Keep it' }).click();
  await expect(page.getByRole('heading', { name: 'Renew the parcel' })).toBeVisible();
  await page.getByRole('button', { name: 'Delete this to-do' }).click();
  await page.getByRole('button', { name: 'Delete', exact: true }).click();
  await expect(page.getByText('Nothing to do.')).toBeVisible();
  expect(problems).toEqual([]);
});

test('vague words get a few questions and become your own task', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: /^Add$/ }).click();
  const box = page.getByRole('textbox', { name: 'What do you want to get done?' });
  await box.fill('get the car papers sorted');
  await box.press('Enter');
  const reply = page.getByRole('textbox', { name: 'Reply' });
  for (const words of ['tomorrow', 'find the folder']) {
    await reply.fill(words);
    await reply.press('Enter');
  }
  await expect(page.getByText('Got it. Ready when you are.')).toBeVisible();
  await accessible(page);
  await page.getByRole('button', { name: 'Make it a task' }).click();
  await expect(page.getByText('Here is what you told me')).toBeVisible();
  await page.getByRole('button', { name: 'Save it' }).click();
  await page.getByRole('button', { name: 'Done', exact: true }).click();
  // Due tomorrow, so it is on the full list and not yet on Today.
  await page.goto('/todos');
  await expect(page.getByRole('link', { name: /Get the car papers sorted/ })).toBeVisible();
});

test('a habit and a last-done item are added, counted and deleted', async ({ page }) => {
  await page.goto('/habits');
  await page.getByRole('button', { name: /^Add( a habit)?$/ }).click();
  await page.getByRole('textbox', { name: 'Name' }).fill('Stretch');
  await page.getByRole('button', { name: '5', exact: true }).click();
  await page.getByRole('button', { name: 'Add it' }).click();
  await expect(page.getByText('0 of 5 this week')).toBeVisible();
  await page.getByRole('checkbox', { name: 'Stretch, done today' }).click();
  await expect(page.getByText('1 of 5 this week')).toBeVisible();
  await accessible(page);

  await page.getByRole('link', { name: 'Last done' }).click();
  // The habits page stays up until the next one's code arrives, and it has an Add button too.
  await expect(page.getByRole('heading', { name: 'Last done', level: 1 })).toBeVisible();
  await page.getByRole('button', { name: /^Add( one)?$/ }).click();
  await page.getByRole('textbox', { name: 'Name' }).fill('Descale the kettle');
  await page.getByRole('button', { name: 'Add it' }).click();
  await page.getByRole('button', { name: 'Did it' }).click();
  await expect(page.getByRole('button', { name: 'Done today' })).toBeDisabled();
  await accessible(page);
  await page.getByRole('link', { name: /Descale the kettle/ }).click();
  await accessible(page);
  await page.getByRole('button', { name: 'Delete this item' }).click();
  await page.getByRole('button', { name: 'Delete', exact: true }).click();
  await expect(page.getByText('Nothing here yet.')).toBeVisible();
});

test('a goal takes a logged thing and moves its loop on', async ({ page }) => {
  await page.goto('/goals');
  await accessible(page);
  await page.getByRole('button', { name: 'Add a goal' }).filter({ visible: true }).first().click();
  await page.getByRole('textbox', { name: 'Name' }).fill('Bake more bread');
  await page
    .getByRole('textbox', { name: /A loop of activities/ })
    .fill('Try a loaf\nBake it again');
  await page.getByRole('button', { name: 'Add it' }).click();
  await page.getByRole('link', { name: /Bake more bread/ }).click();
  await page.getByRole('button', { name: 'I did a thing' }).filter({ visible: true }).click();
  await expect(page.getByRole('textbox', { name: 'What did you do?' })).toHaveValue('Try a loaf');
  await page.getByRole('button', { name: 'Log it' }).click();
  await toast(page, 'Logged');
  await expect(
    page.getByRole('listitem').filter({ hasText: /Bake it again\s*, next/ }),
  ).toBeVisible();
  await page.getByRole('textbox', { name: 'New step' }).fill('Buy flour');
  await page.getByRole('button', { name: 'Add', exact: true }).click();
  await page.getByRole('checkbox', { name: 'Buy flour' }).click();
  await expect(page.getByRole('checkbox', { name: 'Buy flour' })).toBeChecked();
  // Deleting anything confirms first (PLAN.md).
  await page.getByRole('button', { name: 'Remove Buy flour' }).click();
  await page.getByRole('button', { name: 'Keep it' }).click();
  await expect(page.getByRole('checkbox', { name: 'Buy flour' })).toBeVisible();
  await page.getByRole('button', { name: 'Remove Buy flour' }).click();
  await page.getByRole('button', { name: 'Delete', exact: true }).click();
  await toast(page, 'Step removed');
  await page.getByRole('button', { name: 'Take back Try a loaf' }).click();
  await page.getByRole('button', { name: 'Delete', exact: true }).click();
  await toast(page, 'Taken back');
  await accessible(page);
});

test('the check-in keeps a line and the mood shows on today', async ({ page }, info) => {
  // A check-in cannot be deleted, so each run keeps its own words.
  const line = `A calm month on the ${info.project.name}`;
  await page.goto('/check-in');
  await page.getByRole('textbox', { name: 'A line to remember' }).fill(line);
  await page.getByRole('button', { name: 'Save the check-in' }).click();
  await toast(page, 'Check-in saved');
  await page.reload();
  await expect(page.getByRole('textbox', { name: 'A line to remember' })).toHaveValue(line);
  await accessible(page);

  await page.goto('/');
  await page.getByRole('button', { name: /^Mood (Not rated|[1-5])/ }).click();
  await page.getByRole('slider', { name: 'Mood, 1 to 5 in half steps' }).fill('4.5');
  await accessible(page);
  await page.getByRole('button', { name: 'Save mood' }).click();
  await expect(page.getByRole('button', { name: /Mood 4.5/ })).toBeVisible();
});

test('widgets can be moved, removed and added back', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: /^Arrange( widgets)?$/ }).click();
  await page.getByRole('button', { name: 'Remove First things first' }).click();
  await page.getByRole('button', { name: 'Move Today up' }).click();
  await accessible(page);
  await page.getByRole('button', { name: 'Done', exact: true }).click();
  // The arrange screen closes once the save has landed; reloading sooner would cut it off.
  await expect(page.getByRole('button', { name: /^Arrange( widgets)?$/ })).toBeVisible();
  await expect(page.getByRole('region', { name: 'First things first' })).toHaveCount(0);
  await page.reload();
  await page.getByRole('button', { name: /^Arrange( widgets)?$/ }).click();
  await page.getByRole('button', { name: 'First things first', exact: true }).click();
  await page.getByRole('button', { name: 'Done', exact: true }).click();
  await expect(page.getByRole('region', { name: 'First things first' })).toBeVisible();
});

test('widgets cannot be arranged before the saved ones have arrived', async ({ page }) => {
  // A slow connection: arranging the defaults meanwhile would save over what was chosen.
  let arrive = () => {};
  const held = new Promise<void>((resolve) => (arrive = resolve));
  await page.route('**/api/settings', async (route) => {
    await held;
    await route.continue();
  });
  await page.goto('/');
  const arrange = page.getByRole('button', { name: /^Arrange( widgets)?$/ });
  await expect(arrange).toBeDisabled();
  arrive();
  await expect(arrange).toBeEnabled();
});

for (const theme of ['light', 'dark'] as const) {
  test(`every screen reads well in ${theme}, and the accent follows`, async ({ page, request }) => {
    const day = new Date().toISOString().slice(0, 10);
    await write(request, 'POST', '/todos', { title: 'Post the parcel', weight: 3, pinned: true });
    await write(request, 'POST', '/todos', { title: 'Ring the dentist', due_on: day, weight: 2 });
    const habit = await write(request, 'POST', '/habits', { title: 'Drink water', per_week: 7 });
    await write(request, 'POST', `/habits/${habit.id}/check`, { day, done: true });
    await write(request, 'POST', '/last-done', { title: 'Water the plants', usual_days: 5 });
    await write(request, 'POST', '/goals', { kind: 'project', title: 'garden plans' });

    const problems = watch(page);
    await page.emulateMedia({ colorScheme: theme });
    for (const path of [
      '/',
      '/todos',
      '/habits',
      '/last-done',
      '/goals',
      '/check-in',
      '/settings',
    ]) {
      await page.goto(path);
      await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
      await expect(page.getByText('Loading.')).toHaveCount(0);
      await accessible(page);
    }
    await page.getByRole('button', { name: 'Accent teal' }).click();
    await expect(page.locator('html')).toHaveAttribute('data-accent', 'teal');
    await accessible(page);
    expect(problems).toEqual([]);
  });
}

// The hosted copy's login. The binary here has none, so its answers are stood in for.
test('a 401 shows the sign-in screen, and the password opens the app', async ({ page }) => {
  let signedIn = false;
  await page.route('**/api/**', async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === '/api/login') {
      if (route.request().postDataJSON().password !== 'a made up passphrase') {
        return route.fulfill({ status: 401, body: 'That is not the password.\n' });
      }
      signedIn = true;
      return route.fulfill({ json: { signed_in: true } });
    }
    if (url.pathname === '/api/logout') {
      signedIn = false;
      return route.fulfill({ status: 204 });
    }
    if (!signedIn) return route.fulfill({ status: 401, body: 'Sign in first.\n' });
    if (url.pathname === '/api/update') {
      return route.fulfill({ json: { hosted: true, installed: false, pending: false } });
    }
    return route.continue();
  });

  await page.goto('/settings');
  const password = page.getByLabel('Your password');
  await expect(password).toBeVisible();
  await expect(page.getByRole('navigation')).toHaveCount(0);
  await accessible(page);

  await password.fill('not it');
  await password.press('Enter');
  await expect(page.getByRole('alert')).toHaveText('That is not the password.');
  await accessible(page);

  await password.fill('a made up passphrase');
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByText('This copy updates itself.')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Update' })).toHaveCount(0);
  await accessible(page);

  await page.getByRole('button', { name: 'Log out' }).click();
  await expect(password).toBeVisible();
});

test('a session that ends while the app is open brings the sign-in screen back', async ({
  page,
}) => {
  let state: 'in' | 'out' | 'unreachable' = 'in';
  await page.route('**/api/**', async (route) => {
    const { pathname } = new URL(route.request().url());
    if (state === 'unreachable') return route.abort();
    if (state === 'out') return route.fulfill({ status: 401, body: 'Sign in first.\n' });
    if (pathname === '/api/update') {
      return route.fulfill({ json: { hosted: true, installed: false, pending: false } });
    }
    return route.continue();
  });
  const password = page.getByLabel('Your password');

  // Only the settings screen's own calls see it: nothing reloads the rest on the way there.
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Today overview' })).toBeVisible();
  state = 'out';
  await page.getByRole('link', { name: 'Settings' }).first().click();
  await expect(password).toBeVisible();

  // Losing the network must not uncover the app again.
  state = 'unreachable';
  const retried = page.waitForEvent('requestfailed');
  await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')));
  await retried;
  await page.waitForTimeout(200);
  await expect(password).toBeVisible();
  await expect(page.getByRole('navigation')).toHaveCount(0);

  // Logging out of a session that is already gone ends up signed out, not in an error.
  state = 'in';
  await page.goto('/settings');
  await expect(page.getByRole('button', { name: 'Log out' })).toBeVisible();
  state = 'out';
  await page.getByRole('button', { name: 'Log out' }).click();
  await expect(password).toBeVisible();
});

test('a copy on a machine has no login anywhere', { tag: '@board' }, async ({ page }) => {
  await page.goto('/settings');
  await expect(page.getByRole('button', { name: 'Check' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Log out' })).toHaveCount(0);
  await expect(page.getByLabel('Your password')).toHaveCount(0);
});
