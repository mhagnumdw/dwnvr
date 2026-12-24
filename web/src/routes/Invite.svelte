<!--
  The invite link screen (`#invite?token=…`): whoever received the link sets
  their own password and is signed in right away. The token stays in the URL
  fragment, which does not leave the browser, and goes to the server in the body
  of a POST.
-->
<script lang="ts">
  import { onMount } from 'svelte';
  import { api, ApiError, messageOf } from '../lib/api.ts';
  import type { InviteLink, Person } from '../lib/api.ts';
  import { currentParams } from '../lib/route.svelte.ts';
  import { hhmm } from '../lib/format.ts';
  import PasswordField from '../components/PasswordField.svelte';
  import { t } from '../lib/i18n/language.ts';

  interface Props {
    onSuccess: (person: Person) => void;
  }

  let { onSuccess }: Props = $props();

  const token = currentParams().get('token') ?? '';

  // null while checking; true with the link valid; false with it expired or
  // already used.
  let link = $state<InviteLink | false | null>(null);
  let checkError = $state('');
  let password = $state('');
  // The password again, as in My account: a password typed on the phone is easy
  // to get wrong, and the error would only show on the first login. The check
  // is only done here.
  let repeated = $state('');
  let error = $state('');
  let sending = $state(false);

  onMount(async () => {
    try {
      link = await api.checkInvite(token);
    } catch (e) {
      if (e instanceof ApiError && (e.status === 410 || e.status === 400)) link = false;
      else checkError = messageOf(e);
    }
  });

  async function define(e: SubmitEvent) {
    e.preventDefault();
    if (password !== repeated) {
      error = t.invite.passwordsDiffer;
      return;
    }
    sending = true;
    error = '';
    try {
      const r = await api.setPassword(token, password);
      onSuccess(r.user);
    } catch (err) {
      if (err instanceof ApiError && err.status === 410) link = false;
      else error = messageOf(err);
    } finally {
      sending = false;
    }
  }
</script>

<div class="screen">
  <form class="card" onsubmit={define}>
    <h1>
      <img class="mark" src="/favicon.svg" alt="" width="32" height="32" />
      dwnvr
    </h1>

    {#if link}
      <p>{t.invite.helloBefore}<strong>{link.name}</strong>{t.invite.helloAfter}</p>
      <!-- The user goes in a field, and not only in the text, so the browser's
           password manager saves it together with the password. -->
      <label>
        {t.invite.username}
        <input value={link.username} autocomplete="username" readonly />
      </label>
      <label>
        {t.invite.newPassword(link.minPasswordLength)}
        <PasswordField
          bind:value={password}
          placeholder={t.invite.passwordPlaceholder}
          autocomplete="new-password"
          minlength={link.minPasswordLength}
          maxlength={link.maxPasswordLength}
        />
      </label>
      <PasswordField
        bind:value={repeated}
        placeholder={t.invite.passwordRepeat}
        autocomplete="new-password"
        maxlength={link.maxPasswordLength}
        aria-label={t.invite.passwordRepeat}
      />
      <button class="primary" type="submit" disabled={sending}>
        {sending ? t.invite.saving : t.invite.passwordSet}
      </button>
      <p class="muted small">{t.invite.validUntil(hhmm(link.inviteExpiresAtMs))}</p>
      <p class="error small">{error}</p>
    {:else if link === false}
      <p>{t.invite.invalid}</p>
      <p class="muted small">
        {t.invite.invalidHint}
      </p>
      <a class="enter" href="#live">{t.invite.goToSignIn}</a>
    {:else if checkError}
      <p class="error small">{t.invite.checkFailed(checkError)}</p>
    {:else}
      <p class="muted small">{t.invite.checking}</p>
    {/if}
  </form>
</div>

<style>
  /* The same frame as the login screen. */
  .screen {
    display: grid;
    place-items: center;
    /* The whole #app column, which has the window height (see app.css). */
    flex: 1;
    padding: 20px;
  }

  form {
    width: 100%;
    max-width: 320px;
    display: grid;
    gap: 12px;
  }

  h1 {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 0;
    font-size: 22px;
  }

  .mark {
    display: block;
    flex: none;
  }

  p {
    margin: 0;
  }

  label {
    display: grid;
    gap: 5px;
    font-size: 13px;
    color: var(--dim);
  }

  label input {
    width: 100%;
    color: var(--fg);
  }

  input[readonly] {
    background: var(--bg);
  }

  .enter {
    justify-self: start;
  }

  .error {
    color: var(--bad);
    min-height: 1.2em;
  }
</style>
