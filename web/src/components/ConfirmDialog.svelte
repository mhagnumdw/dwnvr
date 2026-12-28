<!--
  Confirmation of an action, in place of the browser's confirm() - which freezes
  the whole tab, ignores the theme and on the phone shows up stuck to the top,
  far from the thumb. The body text comes as a snippet because explaining the
  consequence usually takes more than a dry sentence.

  <ConfirmDialog title="Remover X?" confirmLabel="remover" danger
  onconfirm={…} oncancel={…}>
  As gravações <strong>não</strong> são apagadas.
  </ConfirmDialog>
-->
<script module lang="ts">
  // How long a destructive action stays locked after the dialog opens. It opens
  // under the finger, often with its button right where the one just tapped was:
  // without this, the second tap of a double tap confirms what nobody read.
  const LOCKED_MS = 700;
</script>

<script lang="ts">
  import { t } from '../lib/i18n/language.ts';
  import type { Snippet } from 'svelte';
  import Modal from './Modal.svelte';

  interface Props {
    title: string;
    confirmLabel?: string;
    cancelLabel?: string;
    danger?: boolean;
    onconfirm: () => void;
    oncancel: () => void;
    children?: Snippet;
  }

  let {
    title,
    confirmLabel = t.common.confirm,
    cancelLabel = t.common.cancel,
    danger = false,
    onconfirm,
    oncancel,
    children,
  }: Props = $props();

  let cancel = $state<HTMLButtonElement | null>(null);

  // Focus enters the dialog on cancel: when the action is destructive, a reflex
  // Enter should undo, not execute.
  $effect(() => {
    cancel?.focus();
  });

  let locked = $state(true);
  $effect(() => {
    const timer = setTimeout(() => (locked = false), LOCKED_MS);
    return () => {
      clearTimeout(timer);
    };
  });
</script>

<Modal onclose={oncancel}>
  <h3>{title}</h3>
  {#if children}<div class="body small">{@render children()}</div>{/if}
  <div class="row">
    <span class="spacer"></span>
    <button type="button" class="ghost" bind:this={cancel} onclick={oncancel}>
      {cancelLabel}
    </button>
    <button
      type="button"
      class:danger
      class:primary={!danger}
      disabled={danger && locked}
      onclick={onconfirm}
    >
      {confirmLabel}
    </button>
  </div>
</Modal>

<style>
  h3 {
    margin: 0;
    font-size: 15px;
  }
  .body {
    margin: -4px 0 0;
    color: var(--dim);
  }
</style>
