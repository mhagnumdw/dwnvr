<!--
  Settings of the whole installation, for the admin: the options of dwnvr.yaml
  worth changing by watching the effect. A list of the values in use; a tap on
  one opens the sheet of its group, so nothing changes by accident. You get here
  through the icon in the header: there is no tab.

  The server knows the options, their ranges and where each value came from
  (internal/config/settings.go). Here are the labels and how each one is edited.
-->
<script lang="ts">
  import { onMount } from 'svelte';
  import { api, DeletesRecordings, messageOf } from '../lib/api.ts';
  import type {
    CameraLoss,
    SettingChanges,
    SettingName,
    Settings,
    SettingValues,
  } from '../lib/api.ts';
  import { loadCameras } from '../lib/state.svelte.ts';
  import { notify } from '../lib/snackbar.svelte.ts';
  import { serverError } from '../lib/server-text.ts';
  import { bytes, mbToBytes } from '../lib/format.ts';
  import { level, LEVELS } from '../lib/help.ts';
  import { LANGUAGE_NAMES, LANGUAGES, t } from '../lib/i18n/language.ts';
  import type { Language } from '../lib/i18n/language.ts';
  import ConfirmDialog from '../components/ConfirmDialog.svelte';
  import Icon from '../components/Icon.svelte';
  import Modal from '../components/Modal.svelte';

  const GROUPS = [
    { id: 'recording', names: ['defaults.maxDays', 'storage.minFreeMB'] },
    { id: 'detection', names: ['defaults.detect', 'defaults.detectSensitivity'] },
    { id: 'emails', names: ['alerts.email.to', 'server.publicUrl', 'language'] },
  ] as const satisfies readonly { id: string; names: readonly SettingName[] }[];
  type Group = (typeof GROUPS)[number];

  // Null until the API answers.
  let data = $state<Settings | null>(null);
  let error = $state('');

  onMount(async () => {
    try {
      data = await api.settings();
    } catch (e) {
      error = messageOf(e);
    }
  });

  // How each value reads, in the list and in the line that says where it came
  // from.
  const SHOW: { [K in SettingName]: (v: SettingValues[K]) => string } = {
    'defaults.maxDays': (v) => (v ? t.format.days(v) : t.settings.noLimit),
    'storage.minFreeMB': (v) => (v ? mbToBytes(v) : t.settings.off),
    'defaults.detect': (v) => (v ? t.settings.on : t.settings.off),
    'defaults.detectSensitivity': (v) => `${v} - ${level(v)?.label ?? ''}`,
    'alerts.email.to': (v) => v.join(', ') || t.settings.nobody,
    'server.publicUrl': (v) => v || t.settings.none,
    language: (v) => LANGUAGE_NAMES[v],
  };
  const show = <K extends SettingName>(name: K, v: SettingValues[K]) => SHOW[name](v);

  // ---- the sheet -----------------------------------------------------------

  let open = $state<Group | null>(null);
  // What the fields hold, as the inputs give it: the addresses are a line of
  // text, and an emptied number is null.
  interface Draft {
    'defaults.maxDays': number | null;
    'storage.minFreeMB': number | null;
    'defaults.detect': boolean;
    'defaults.detectSensitivity': number;
    'alerts.email.to': string;
    'server.publicUrl': string;
    language: Language;
  }
  const draft = $state<Draft>({
    'defaults.maxDays': 0,
    'storage.minFreeMB': 0,
    'defaults.detect': false,
    'defaults.detectSensitivity': 0,
    'alerts.email.to': '',
    'server.publicUrl': '',
    language: 'pt-BR',
  });
  // The options asked to go back to dwnvr.yaml. Editing one takes it out.
  let back = $state<Partial<Record<SettingName, boolean>>>({});
  let saving = $state(false);
  let saveError = $state('');
  // What saving would delete, waiting for the confirmation, and the changes it
  // was computed for: the confirmation sends these, and not what the fields hold
  // by then.
  let loss = $state<{ cameras: CameraLoss[]; changes: SettingChanges } | null>(null);
  // Which opening of the sheet this is. A save that comes back after the person
  // closed it doesn't touch the one open by then.
  let opening = 0;

  function put(name: SettingName, v: SettingValues[SettingName]) {
    Object.assign(draft, { [name]: Array.isArray(v) ? v.join(', ') : v });
  }

  function openGroup(g: Group) {
    if (!data) return;
    for (const n of g.names) put(n, data.settings[n].value);
    back = {};
    saveError = '';
    saving = false;
    opening++;
    open = g;
  }

  function closeSheet() {
    opening++;
    open = null;
  }

  function goBack(name: SettingName) {
    const fallback = data?.settings[name].fallback;
    if (!fallback) return;
    put(name, fallback.value);
    back[name] = true;
  }

  // The value of a field as the API takes it.
  function valueOf(name: SettingName): SettingValues[SettingName] | null {
    if (name !== 'alerts.email.to') return draft[name];
    return draft[name]
      .split(/[\s,;]+/)
      .map((a) => a.trim())
      .filter(Boolean);
  }

  const changed = (name: SettingName) =>
    !!back[name] || JSON.stringify(valueOf(name)) !== JSON.stringify(data?.settings[name].value);
  // The ceiling is for a number chosen here. dwnvr.yaml has none: a value from
  // there may be over it, and mustn't hold back the rest of the sheet.
  const maxOf = (name: SettingName) =>
    changed(name) && !back[name] ? data?.settings[name].range?.max : undefined;
  const changes = $derived(
    Object.fromEntries(
      (open?.names ?? []).filter(changed).map((n) => [n, back[n] ? null : valueOf(n)]),
    ) as SettingChanges,
  );
  const dirty = $derived(Object.keys(changes).length > 0);

  async function save(what: SettingChanges, confirmDelete: boolean) {
    const mine = opening;
    saving = true;
    saveError = '';
    loss = null;
    try {
      const saved = await api.saveSettings(what, confirmDelete);
      // Another sheet may be open by now. Its untouched fields follow what was
      // just saved, or they would count as edits back to the old values.
      const untouched = mine === opening ? [] : (open?.names ?? []).filter((n) => !changed(n));
      data = saved;
      for (const n of untouched) put(n, saved.settings[n].value);
      if (mine === opening) closeSheet();
      notify({ text: t.settings.saved });
      // The Cameras screen shows the inherited values, and its form starts from
      // the defaults.
      void loadCameras();
    } catch (e) {
      // Closed while waiting: nothing was saved, and there's no one to ask.
      if (mine !== opening) return;
      if (e instanceof DeletesRecordings) loss = { cameras: e.loss, changes: what };
      else saveError = messageOf(e);
      saving = false;
    }
  }

  const lostDays = $derived((loss?.cameras ?? []).reduce((n, c) => n + c.days, 0));
  const lostBytes = $derived((loss?.cameras ?? []).reduce((n, c) => n + c.bytes, 0));
  const own = (name: SettingName) => data?.ownDetection[name] ?? [];
</script>

{#snippet source(name: SettingName)}
  {@const info = data?.settings[name]}
  {#if info}
    <span class="source">
      {#if changed(name)}
        <span class="unsaved">{t.settings.unsaved}</span>
      {:else if info.fallback}
        {@const inFile = info.fallback.source === 'file'}
        <span class="here">
          {inFile
            ? t.settings.hereOverFile(show(name, info.fallback.value))
            : t.settings.hereOverDefault(show(name, info.fallback.value))}
        </span>
        <button
          type="button"
          class="link"
          onclick={() => {
            goBack(name);
          }}
        >
          {inFile ? t.settings.backToFile : t.settings.backToDefault}
        </button>
      {:else}
        {info.source === 'file' ? t.settings.fromFile : t.settings.fromDefault}
      {/if}
    </span>
  {/if}
{/snippet}

<div class="page">
  {#if error}
    <p class="card small error">{t.settings.loadFailed(error)}</p>
  {:else if data}
    {#if data.problem}<p class="card small error">{serverError(data.problem)}</p>{/if}
    {#each GROUPS as g (g.id)}
      <h2>{t.settings.groups[g.id]}</h2>
      <div class="card rows">
        {#each g.names as name (name)}
          <button
            onclick={() => {
              openGroup(g);
            }}
          >
            <span class="name">
              {t.settings.names[name]}
              {#if data.settings[name].source === 'screen'}
                <span class="tag">{t.settings.here}</span>
              {/if}
            </span>
            <span class="value">{show(name, data.settings[name].value)}</span>
            <span class="go"><Icon name="chevronDir" size={16} /></span>
          </button>
        {/each}
      </div>
    {/each}
  {/if}
</div>

{#if open && data}
  {@const s = data.settings}
  <Modal onclose={closeSheet}>
    <h3>{t.settings.groups[open.id]}</h3>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void save(changes, false);
      }}
    >
      {#if open.id === 'recording'}
        <div class="field">
          <label>
            {t.settings.maxDaysLabel}
            <input
              type="number"
              inputmode="numeric"
              bind:value={draft['defaults.maxDays']}
              oninput={() => (back['defaults.maxDays'] = false)}
              min={s['defaults.maxDays'].range?.min}
              max={maxOf('defaults.maxDays')}
              step="1"
              required
            />
          </label>
          <small class="muted">
            {draft['defaults.maxDays'] ? t.settings.maxDaysHint : t.settings.maxDaysOff}
          </small>
          {@render source('defaults.maxDays')}
        </div>
        <div class="field">
          <label>
            {t.settings.minFreeLabel}
            <input
              type="number"
              inputmode="numeric"
              bind:value={draft['storage.minFreeMB']}
              oninput={() => (back['storage.minFreeMB'] = false)}
              min={s['storage.minFreeMB'].range?.min}
              max={maxOf('storage.minFreeMB')}
              step="1"
              required
            />
          </label>
          <small class="muted">
            {draft['storage.minFreeMB']
              ? t.settings.minFreeHint(mbToBytes(draft['storage.minFreeMB']))
              : t.settings.minFreeOff}
            {#if data.disk}
              {t.settings.disk(bytes(data.disk.freeBytes), bytes(data.disk.totalBytes))}
            {/if}
          </small>
          {@render source('storage.minFreeMB')}
        </div>
      {:else if open.id === 'detection'}
        <div class="field">
          <label class="check">
            <input
              type="checkbox"
              bind:checked={draft['defaults.detect']}
              onchange={() => (back['defaults.detect'] = false)}
            />
            {t.settings.names['defaults.detect']}
          </label>
          <small class="muted">
            {t.settings.forWhoInherits}
            {#if own('defaults.detect').length}
              {t.settings.ownValue(own('defaults.detect'))}
            {/if}
          </small>
          {@render source('defaults.detect')}
        </div>
        <!-- Not hidden with the detection off: a camera may have it on by itself
             and take the sensitivity from here. -->
        <div class="field">
          <label>
            {t.settings.names['defaults.detectSensitivity']}
            <select
              bind:value={draft['defaults.detectSensitivity']}
              onchange={() => (back['defaults.detectSensitivity'] = false)}
            >
              {#each LEVELS as n, i (i)}
                <option value={i + 1}>{i + 1} - {n.label}</option>
              {/each}
            </select>
          </label>
          <small class="muted">
            {t.settings.perHour(level(draft['defaults.detectSensitivity'])?.perHour ?? 0)}
            {#if own('defaults.detectSensitivity').length}
              {t.settings.ownValue(own('defaults.detectSensitivity'))}
            {/if}
          </small>
          {@render source('defaults.detectSensitivity')}
        </div>
      {:else}
        {#if !data.smtp}<p class="small warn">{t.settings.noSmtp}</p>{/if}
        <div class="field">
          <label>
            {t.settings.names['alerts.email.to']}
            <input
              inputmode="email"
              autocapitalize="off"
              autocomplete="off"
              spellcheck="false"
              placeholder={t.settings.toPlaceholder}
              bind:value={draft['alerts.email.to']}
              oninput={() => (back['alerts.email.to'] = false)}
            />
          </label>
          <small class="muted">{t.settings.toHint}</small>
          {@render source('alerts.email.to')}
        </div>
        <div class="field">
          <label>
            {t.settings.names['server.publicUrl']}
            <input
              inputmode="url"
              autocapitalize="off"
              autocomplete="off"
              spellcheck="false"
              placeholder="https://dwnvr.example.ts.net"
              bind:value={draft['server.publicUrl']}
              oninput={() => (back['server.publicUrl'] = false)}
            />
          </label>
          <small class="muted">
            {t.settings.publicUrlHint}
            <!-- The address in use is almost always the one wanted. -->
            {#if draft['server.publicUrl'] !== location.origin}
              <button
                type="button"
                class="link"
                onclick={() => {
                  draft['server.publicUrl'] = location.origin;
                  back['server.publicUrl'] = false;
                }}>{t.settings.useThisAddress(location.host)}</button
              >
            {/if}
          </small>
          {@render source('server.publicUrl')}
        </div>
        <div class="field">
          <span class="label">{t.settings.names.language}</span>
          <div class="row wrap choices">
            {#each LANGUAGES as l (l)}
              <button
                type="button"
                class:on={draft.language === l}
                aria-pressed={draft.language === l}
                onclick={() => {
                  draft.language = l;
                  back.language = false;
                }}>{LANGUAGE_NAMES[l]}</button
              >
            {/each}
          </div>
          <small class="muted">{t.settings.languageHint}</small>
          {@render source('language')}
        </div>
      {/if}

      {#if saveError}<p class="small error" role="alert">{saveError}</p>{/if}
      <div class="row">
        <span class="spacer"></span>
        <button type="button" class="ghost" onclick={closeSheet}>
          {t.common.cancel}
        </button>
        <button class="primary" disabled={!dirty || saving || !!data.problem}>
          {saving ? t.account.saving : t.account.save}
        </button>
      </div>
    </form>
  </Modal>
{/if}

{#if loss}
  <ConfirmDialog
    title={t.settings.deleteTitle}
    confirmLabel={t.settings.deleteConfirm}
    danger
    onconfirm={() => {
      if (loss) void save(loss.changes, true);
    }}
    oncancel={() => {
      loss = null;
    }}
  >
    <p>
      {t.settings.deleteBefore}<strong
        >{t.settings.deleteWhat(lostDays, loss.cameras.length)}</strong
      >
      ({bytes(lostBytes)}):
    </p>
    <ul>
      {#each loss.cameras as c (c.id)}
        <li>{c.name}: {t.format.days(c.days)} ({bytes(c.bytes)})</li>
      {/each}
    </ul>
    <p>{t.settings.deleteWhen}</p>
  </ConfirmDialog>
{/if}

<style>
  /* minmax(0, …): a long address must not widen the page. */
  .page {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
    padding: 10px;
    max-width: 560px;
    margin: 0 auto;
  }

  p {
    margin: 0;
  }

  h2 {
    margin: 8px 4px -4px;
    font-size: 12px;
    font-weight: 400;
    color: var(--dim);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  h3 {
    margin: 0;
    font-size: 15px;
  }

  .error {
    color: var(--bad);
  }

  .warn {
    color: var(--warn);
  }

  .rows {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    padding: 4px 14px;
  }

  .rows button {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    min-height: 52px;
    padding: 8px 0;
    border: 0;
    border-bottom: 1px solid var(--line-soft);
    border-radius: 0;
    background: none;
    text-align: left;
  }

  .rows button:last-child {
    border-bottom: 0;
  }

  .name {
    flex: 1;
    min-width: 0;
  }

  .tag {
    display: block;
    font-size: 12px;
    color: var(--accent);
  }

  .value {
    max-width: 55%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--dim);
  }

  .go {
    display: flex;
    flex: none;
    color: var(--faint);
  }

  form {
    display: grid;
    gap: 16px;
  }

  .field {
    display: grid;
    gap: 5px;
    min-width: 0;
  }

  label,
  .label {
    display: grid;
    gap: 5px;
    font-size: 13px;
    color: var(--dim);
  }

  label input:not([type='checkbox']),
  label select {
    width: 100%;
    color: var(--fg);
    font-size: 15px;
  }

  label.check {
    display: flex;
    align-items: center;
    gap: 9px;
    color: var(--fg);
    font-size: 15px;
  }

  label.check input {
    width: 18px;
    height: 18px;
    min-height: 0;
    accent-color: var(--accent);
  }

  small,
  .source {
    font-size: 12px;
    color: var(--dim);
  }

  .source {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0 8px;
    overflow-wrap: anywhere;
  }

  .here {
    color: var(--accent);
  }

  .unsaved {
    color: var(--warn);
  }

  .link {
    min-height: 0;
    padding: 4px 0;
    border: 0;
    background: none;
    color: var(--accent);
    font-size: inherit;
    text-align: left;
    text-decoration: underline;
  }

  .choices {
    gap: 8px;
  }

  .choices button {
    min-height: 36px;
    padding: 5px 12px;
    font-size: 13px;
    color: var(--dim);
  }

  .choices button.on {
    color: var(--fg);
    border-color: var(--accent);
    background: var(--active-bg);
  }

  ul {
    margin: 8px 0;
    padding-left: 18px;
  }
</style>
