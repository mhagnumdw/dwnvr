<!--
  My account: what each person changes about themselves, of any role. The photo,
  the name and the language apply to everyone; the password only to whoever is
  not the owner, whose password lives in dwnvr.yaml. The theme is this browser's,
  and the only thing here that doesn't go to the server. You get here through the avatar in
  the header: there is no tab.
-->
<script lang="ts">
  import { onMount } from 'svelte';
  import { api, messageOf } from '../lib/api.ts';
  import type { WithPerson, Account } from '../lib/api.ts';
  import { session } from '../lib/state.svelte.ts';
  import { shrinkPhoto } from '../lib/avatar.ts';
  import Avatar from '../components/Avatar.svelte';
  import PasswordField from '../components/PasswordField.svelte';
  import { followChoice, LANGUAGE_NAMES, LANGUAGES, t } from '../lib/i18n/language.ts';
  import type { Language } from '../lib/i18n/language.ts';
  import { THEME_CHOICES, setTheme, theme } from '../lib/theme.svelte.ts';

  // Null until the API answers.
  let data = $state<Account | null>(null);
  let error = $state('');

  const p = $derived(session.person);

  onMount(async () => {
    try {
      data = await api.account();
      name = data.user.name ?? '';
    } catch (e) {
      error = messageOf(e);
    }
  });

  // Every account response carries the person as they ended up: the header
  // updates along with it, without asking again.
  function refresh(r: WithPerson) {
    session.person = r.user;
  }

  // ---- photo ---------------------------------------------------------------

  let choose = $state<HTMLInputElement>(); // the <input type="file">, hidden behind the button
  let photo = $state({ busy: false, error: '' });

  async function onChoose(e: Event & { currentTarget: HTMLInputElement }) {
    const file = e.currentTarget.files?.[0];
    // Cleared right away: choosing the same photo again must fire the change.
    e.currentTarget.value = '';
    if (!file || !data) return;
    photo = { busy: true, error: '' };
    try {
      refresh(await api.uploadAvatar(await shrinkPhoto(file, data.avatar)));
      photo.busy = false;
    } catch (err) {
      photo = { busy: false, error: messageOf(err) };
    }
  }

  async function takePhoto() {
    photo = { busy: true, error: '' };
    try {
      refresh(await api.removeAvatar());
      photo.busy = false;
    } catch (err) {
      photo = { busy: false, error: messageOf(err) };
    }
  }

  // ---- name ----------------------------------------------------------------

  let name = $state('');
  let nameState = $state({ busy: false, error: '', ok: false });
  const nameChanged = $derived(name.trim() !== '' && name.trim() !== p?.name);

  async function saveName(e: SubmitEvent) {
    e.preventDefault();
    nameState = { busy: true, error: '', ok: false };
    try {
      const r = await api.changeName(name);
      refresh(r);
      name = r.user.name ?? '';
      nameState = { busy: false, error: '', ok: true };
    } catch (err) {
      nameState = { busy: false, error: messageOf(err), ok: false };
    }
  }

  // ---- language ------------------------------------------------------------

  // Null is the browser's language: the person hasn't chosen one.
  const languageChoices: readonly (Language | null)[] = [null, ...LANGUAGES];
  let languageState = $state({ busy: false, error: '' });

  async function chooseLanguage(choice: Language | null) {
    languageState = { busy: true, error: '' };
    try {
      const r = await api.changeLanguage(choice);
      refresh(r);
      // Reloading: the buttons stay disabled until the page goes away.
      if (followChoice(r.user.language)) return;
      languageState.busy = false;
    } catch (err) {
      languageState = { busy: false, error: messageOf(err) };
    }
  }

  // ---- password ------------------------------------------------------------

  let current = $state('');
  let newOne = $state('');
  // The new one again: a password typed on the phone is easy to get wrong, and
  // the error would only show on the next login. The check is only done here;
  // the API receives one.
  let repeated = $state('');
  let passwordState = $state({ busy: false, error: '', ok: false });

  async function changePassword(e: SubmitEvent) {
    e.preventDefault();
    if (newOne !== repeated) {
      passwordState = { busy: false, error: t.account.passwordsDiffer, ok: false };
      return;
    }
    passwordState = { busy: true, error: '', ok: false };
    try {
      refresh(await api.changePassword(current, newOne));
      current = newOne = repeated = '';
      passwordState = { busy: false, error: '', ok: true };
    } catch (err) {
      passwordState = { busy: false, error: messageOf(err), ok: false };
    }
  }

  const role = $derived(p?.role === 'admin' ? t.roles.admin : t.roles.viewer);
</script>

<div class="page">
  {#if error}
    <p class="card small error">{t.account.loadFailed(error)}</p>
  {:else if data && p}
    <div class="card top">
      <Avatar person={p} size={88} />
      <div class="who">
        <strong>{p.name}</strong>
        <span class="muted small">@{p.username} · {role}</span>
        <div class="row wrap buttons">
          <button
            onclick={() => {
              choose?.click();
            }}
            disabled={photo.busy}
          >
            {photo.busy ? t.account.saving : p.avatar ? t.account.changePhoto : t.account.addPhoto}
          </button>
          {#if p.avatar}
            <button class="ghost" onclick={takePhoto} disabled={photo.busy}
              >{t.account.removePhoto}</button
            >
          {/if}
        </div>
        {#if photo.error}<span class="small error">{photo.error}</span>{/if}
      </div>
      <!-- Any image the device can open. The crop and the downscale happen
           here, in the browser: the original photo never leaves the device. -->
      <input bind:this={choose} type="file" accept="image/*" hidden onchange={onChoose} />
    </div>

    <form class="card form" onsubmit={saveName}>
      <strong>{t.account.name}</strong>
      <span class="small muted">{t.account.nameHint}</span>
      <div class="row">
        <input
          bind:value={name}
          required
          maxlength={data.maxNameLength}
          placeholder={t.account.namePlaceholder}
          aria-label={t.account.nameLabel}
        />
        <button type="submit" disabled={!nameChanged || nameState.busy}>
          {nameState.busy ? t.account.saving : t.account.save}
        </button>
      </div>
      {#if nameState.error}<span class="small error">{nameState.error}</span>{/if}
      {#if nameState.ok && !nameChanged}<span class="small ok">{t.account.nameSaved}</span>{/if}
    </form>

    <div class="card form">
      <strong id="theme-title">{t.account.theme}</strong>
      <span class="small muted">{t.account.themeHint}</span>
      <div class="row wrap choices" role="group" aria-labelledby="theme-title">
        {#each THEME_CHOICES as c (c)}
          <button
            type="button"
            class:on={theme.choice === c}
            aria-pressed={theme.choice === c}
            onclick={() => {
              setTheme(c);
            }}>{t.account.themes[c]}</button
          >
        {/each}
      </div>
    </div>

    <div class="card form">
      <strong id="language-title">{t.account.language}</strong>
      <span class="small muted">{t.account.languageHint}</span>
      <div class="row wrap choices" role="group" aria-labelledby="language-title">
        {#each languageChoices as c (c)}
          {@const on = (p.language ?? null) === c}
          <button
            type="button"
            class:on
            aria-pressed={on}
            lang={c}
            disabled={languageState.busy}
            onclick={() => chooseLanguage(c)}
            >{c ? LANGUAGE_NAMES[c] : t.account.browserLanguage}</button
          >
        {/each}
      </div>
      {#if languageState.error}<span class="small error">{languageState.error}</span>{/if}
    </div>

    {#if p.owner}
      <div class="card form">
        <strong>{t.account.passwordChange}</strong>
        <span class="small muted">
          {t.account.ownerPasswordBefore}<code>dwnvr.yaml</code> (<code>server.password</code>){t
            .account.ownerPasswordAfter}
        </span>
      </div>
    {:else}
      <form class="card form" onsubmit={changePassword}>
        <strong>{t.account.passwordChange}</strong>
        <!-- The user, hidden, so the browser's password manager knows whose the
             new password is. -->
        <input
          class="hidden"
          value={p.username}
          autocomplete="username"
          readonly
          tabindex="-1"
          aria-hidden="true"
        />
        <PasswordField
          bind:value={current}
          placeholder={t.account.passwordCurrent}
          autocomplete="current-password"
        />
        <PasswordField
          bind:value={newOne}
          placeholder={t.account.newPassword(data.minPasswordLength)}
          autocomplete="new-password"
          minlength={data.minPasswordLength}
          maxlength={data.maxPasswordLength}
        />
        <PasswordField
          bind:value={repeated}
          placeholder={t.account.passwordRepeat}
          autocomplete="new-password"
          maxlength={data.maxPasswordLength}
        />
        <button class="primary" type="submit" disabled={passwordState.busy}>
          {passwordState.busy ? t.account.changing : t.account.passwordChange}
        </button>
        {#if passwordState.error}<span class="small error">{passwordState.error}</span>{/if}
        {#if passwordState.ok}
          <span class="small ok">{t.account.passwordChanged}</span>
        {:else}
          <span class="small muted">{t.account.otherDevices}</span>
        {/if}
      </form>
    {/if}
  {/if}
</div>

<style>
  .page {
    display: grid;
    gap: 10px;
    padding: 10px;
    max-width: 560px;
    margin: 0 auto;
  }

  p {
    margin: 0;
  }

  .error {
    color: var(--bad);
  }

  .ok {
    color: var(--ok);
  }

  .top {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .who {
    display: grid;
    gap: 2px;
    min-width: 0;
  }

  .who strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .buttons {
    margin-top: 8px;
    gap: 8px;
  }

  .buttons button {
    min-height: 36px;
    padding: 5px 12px;
    font-size: 13px;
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

  .form {
    position: relative;
    display: grid;
    gap: 10px;
  }

  .form input {
    width: 100%;
  }

  .form .row input {
    flex: 1;
    min-width: 0;
  }

  /* Out of view, but in the form: with display: none the password manager does
     not read it. Attached to the card, so it does not widen the page on the
     phone. */
  .form input.hidden {
    position: absolute;
    top: 0;
    left: 0;
    width: 1px;
    height: 1px;
    padding: 0;
    border: 0;
    opacity: 0;
    pointer-events: none;
  }
</style>
