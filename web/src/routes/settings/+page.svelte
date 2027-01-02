<script lang="ts">
  import { onMount } from 'svelte';
  import { version } from '$app/env';
  import { disablePush, enablePush, pushState, type PushState } from '@autumnsgrove/shell/push';
  import {
    askUpdate,
    backupState,
    describeUpdate,
    logout,
    SignedOut,
    pushInfo,
    pushSubscribe,
    pushTest,
    pushUnsubscribe,
    updateState,
    type Accent,
    type Appearance,
    type Backup,
    type PushInfo,
    type UpdateState,
  } from '../../lib/api';
  import { app } from '../../lib/store.svelte';
  import BackBar from '../../lib/components/BackBar.svelte';
  import PageHead from '../../lib/components/PageHead.svelte';
  import Segmented from '../../lib/components/Segmented.svelte';
  import Toggle from '../../lib/components/Toggle.svelte';

  const accents: Accent[] = ['ink', 'indigo', 'violet', 'teal', 'coral', 'amber'];

  let updates = $state<UpdateState>();
  let problem = $state('');
  let backup = $state<Backup>();
  let leaving = $state('');

  async function logOut() {
    leaving = '';
    try {
      await logout();
    } catch (error) {
      // A session that is already over is what was asked for.
      if (!(error instanceof SignedOut)) {
        leaving = 'Could not log out. Try again.';
        return;
      }
    }
    // A fresh load, so nothing of the session is left on the screen.
    location.assign('/');
  }

  async function loadUpdates() {
    try {
      updates = await updateState();
      problem = '';
    } catch {
      problem = 'Could not reach the server.';
    }
  }

  async function ask(what: 'check' | 'apply') {
    try {
      await askUpdate(what);
      // The watcher answers a little later, so look again a few times.
      for (let i = 0; i < 10; i++) {
        await loadUpdates();
        if (!updates?.pending) break;
        await new Promise((done) => setTimeout(done, 3000));
      }
    } catch {
      problem = 'Could not send the request.';
    }
  }

  let push = $state<PushInfo>();
  let notifications = $state<PushState>('unsupported');
  let notice = $state('');
  let busy = $state(false);

  async function loadPush() {
    try {
      push = await pushInfo();
      notifications = await pushState();
    } catch {
      notice = 'Could not reach the server.';
    }
  }

  async function turnOn() {
    if (!push?.public_key) return;
    busy = true;
    notice = '';
    try {
      const subscription = await enablePush(push.public_key);
      await pushSubscribe(subscription);
      notifications = await pushState();
      notice = 'Notifications are on for this phone.';
    } catch (error) {
      notice = error instanceof Error ? error.message : 'Could not turn notifications on.';
    }
    busy = false;
  }

  async function turnOff() {
    busy = true;
    notice = '';
    try {
      const endpoint = await disablePush();
      if (endpoint) await pushUnsubscribe(endpoint);
      notifications = await pushState();
      notice = 'Notifications are off for this phone.';
    } catch {
      notice = 'Could not turn notifications off.';
    }
    busy = false;
  }

  async function sendTest() {
    busy = true;
    notice = '';
    try {
      const { sent } = await pushTest();
      notice =
        sent === 0
          ? 'No phone has notifications on yet.'
          : `Sent to ${sent} ${sent === 1 ? 'phone' : 'phones'}.`;
    } catch (error) {
      notice = error instanceof Error ? error.message : 'Could not send the notification.';
    }
    busy = false;
  }

  // Reminders are timed on the server, which needs to know where this phone is in the day.
  const zone = () => Intl.DateTimeFormat().resolvedOptions().timeZone;

  const when = (at: string) =>
    new Date(at).toLocaleString('en-GB', { dateStyle: 'medium', timeStyle: 'short' });

  onMount(() => {
    void loadUpdates();
    void loadPush();
    void backupState().then(
      (b) => (backup = b),
      () => (backup = {}),
    );
  });
</script>

<svelte:head><title>Settings · Logbook</title></svelte:head>

<div class="page">
  <BackBar to="/" label="Settings" />
  <PageHead lead="Make it" tail="yours" />

  <div class="columns">
    <div class="column">
      <section class="card" aria-label="Appearance">
        <div class="cardhead">
          <h2 class="kicker">Appearance</h2>
          <span class="cardmeta">both, always</span>
        </div>
        <Segmented
          label="Appearance"
          value={app.settings.appearance}
          options={[
            { value: 'light' as Appearance, text: 'Light' },
            { value: 'dark' as Appearance, text: 'Dark' },
            { value: 'auto' as Appearance, text: 'Auto' },
          ]}
          onchange={(appearance) => app.change({ appearance })}
        />
        <div class="cardhead accent">
          <h2 class="kicker">Accent color</h2>
          <span class="cardmeta">the whole app follows</span>
        </div>
        <div class="swatches" role="group" aria-label="Accent color">
          {#each accents as accent (accent)}
            <button
              type="button"
              class={{ on: app.settings.accent === accent }}
              aria-pressed={app.settings.accent === accent}
              aria-label="Accent {accent}"
              onclick={() => app.change({ accent })}
            >
              <i class={accent}></i>
            </button>
          {/each}
        </div>
      </section>

      <section class="card" aria-label="The assistant">
        <div class="cardhead"><h2 class="kicker">The assistant</h2></div>
        <Toggle
          label="Suggest a weight"
          detail="Always a suggestion, never forced"
          checked={app.settings.suggest_weights}
          onchange={(suggest_weights) => app.change({ suggest_weights })}
        />
        <Toggle
          label="Mood check-in on open"
          detail="Optional, skip any time"
          checked={app.settings.mood_on_open}
          onchange={(mood_on_open) => app.change({ mood_on_open })}
        />
      </section>

      <section class="card" aria-label="Notifications">
        <div class="cardhead"><h2 class="kicker">Notifications</h2></div>
        <Toggle
          label="Reminders"
          detail="One a day, only what lifts you up"
          checked={app.settings.reminders}
          onchange={(reminders) => app.change({ reminders, timezone: zone() })}
        />
        <div class="tt">Quiet hours</div>
        <div class="meta">Nothing between these</div>
        <div class="rowitem">
          <input
            class="time"
            type="time"
            aria-label="Quiet from"
            value={app.settings.quiet_from}
            onchange={(e) => app.change({ quiet_from: e.currentTarget.value, timezone: zone() })}
          />
          <span class="meta">to</span>
          <input
            class="time"
            type="time"
            aria-label="Quiet until"
            value={app.settings.quiet_to}
            onchange={(e) => app.change({ quiet_to: e.currentTarget.value, timezone: zone() })}
          />
        </div>
        <hr />
        <div class="tt">This phone</div>
        {#if !push}
          <p class="meta">Loading.</p>
        {:else if !push.enabled}
          <p class="meta">Notifications are not set up on this install.</p>
        {:else if notifications === 'unsupported'}
          <p class="meta">This browser cannot show notifications.</p>
        {:else if notifications === 'install-first'}
          <p class="meta">
            Add Logbook to your Home Screen first, then turn notifications on from there.
          </p>
        {:else if notifications === 'denied'}
          <p class="meta">Allow notifications for Logbook in your browser or phone settings.</p>
        {:else if notifications === 'off'}
          <p class="meta">Turn them on to get notifications on this phone.</p>
          <button type="button" class="ghost" onclick={turnOn} disabled={busy}>
            Turn on notifications
          </button>
        {:else}
          <p class="meta">Notifications are on for this phone.</p>
          <div class="actions">
            <button type="button" class="ghost" onclick={sendTest} disabled={busy}>
              Send a test notification
            </button>
            <button type="button" class="textbtn" onclick={turnOff} disabled={busy}>
              Turn off
            </button>
          </div>
        {/if}
        <p class="meta" role="status">{notice}</p>
      </section>
    </div>

    <div class="column">
      <section class="card" aria-label="Models and cost">
        <div class="cardhead"><h2 class="kicker">Models and cost</h2></div>
        {#if app.modelStatus?.configured}
          <Toggle
            label="Let the model help"
            detail="What you type when adding, and weights you chose before, go to the model provider through OpenRouter."
            checked={app.settings.use_model}
            onchange={(use_model) => app.change({ use_model })}
          />
          <div class="rowitem">
            <div class="grow">
              <div class="tt">This month</div>
              <div class="meta">
                ${app.modelStatus.spent_usd.toFixed(2)} of ${app.modelStatus.cap_usd.toFixed(2)}
                {#if app.modelStatus.paused}<br />Paused until next month. Adding still works.{/if}
              </div>
            </div>
          </div>
          <p class="meta">
            Questions: {app.modelStatus.chat_model}. Weights: {app.modelStatus.decision_model}.
          </p>
        {:else}
          <div class="tt">No model is set up</div>
          <p class="meta">
            Questions, dates and weights come from simple rules on this device, so nothing you type
            is sent anywhere. It costs nothing.
          </p>
        {/if}
      </section>

      <section class="card" aria-label="Data">
        <div class="cardhead"><h2 class="kicker">Data</h2></div>
        <div class="rowitem">
          <div class="grow">
            <div class="tt">Backups</div>
            <div class="meta">
              {#if !backup}Loading.{:else if backup.last}Last one {when(backup.last)}{:else}None has
                run on this install{/if}
            </div>
          </div>
        </div>
        <div class="rowitem">
          <div class="grow">
            <div class="tt">Update</div>
            <div class="meta" role="status">
              {problem || (updates ? describeUpdate(updates) : 'Loading.')}
            </div>
          </div>
          {#if !updates?.hosted}
            <button
              type="button"
              class="ghost"
              onclick={() => ask('check')}
              disabled={!updates?.installed}
            >
              Check
            </button>
            <button
              type="button"
              class="primary"
              onclick={() => ask('apply')}
              disabled={!updates?.installed || !updates.available?.update_available}
            >
              Update
            </button>
          {/if}
        </div>
        {#if updates?.hosted}
          <div class="rowitem">
            <div class="grow">
              <div class="tt">This browser</div>
              <div class="meta" role="status">{leaving || 'You stay signed in for a year.'}</div>
            </div>
            <button type="button" class="ghost" onclick={logOut}>Log out</button>
          </div>
        {/if}
      </section>
      <p class="tiny">Logbook · build {version}</p>
    </div>
  </div>
</div>

<style>
  h2.kicker {
    margin: 0;
  }
  .accent {
    margin: 12px 0 0;
  }
  .swatches {
    display: flex;
  }
  .swatches button {
    flex: 1;
    min-width: 44px;
    min-height: 44px;
    padding: 0;
    border: 0;
    background: transparent;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .swatches i {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    border: 2px solid var(--line);
  }
  .swatches .on i {
    box-shadow:
      0 0 0 2px var(--card),
      0 0 0 4px var(--ink);
  }
  i.ink {
    background: var(--ink);
  }
  i.indigo {
    background: #4a55d6;
  }
  i.violet {
    background: #7c4dff;
  }
  i.teal {
    background: #0e7f70;
  }
  i.coral {
    background: #b8341d;
  }
  i.amber {
    background: #e09a4a;
  }
  .time {
    min-height: 44px;
    padding: 0 8px;
    border: 1px solid var(--edge);
    border-radius: 12px;
    background: var(--card);
    font-size: 16px;
  }
  hr {
    border: 0;
    border-top: 1px solid var(--line);
    margin: 10px 0;
  }
</style>
