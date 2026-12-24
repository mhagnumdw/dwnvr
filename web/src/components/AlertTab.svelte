<!--
  The Alert tab of the camera form: turn on, the families that alert, where (the
  whole image or only the marked areas), when (AlertSchedules) and where it
  goes.

  It comes in a separate chunk (`import()`), like the area editor: whoever has
  no detection does not download the tab. The form checks the incomplete alert
  on save, because "save" is its own; the reason comes back here in `error`.
-->
<script lang="ts">
  import { t } from '../lib/i18n/language.ts';
  import type { CameraAlert, EmailAlert, CameraArea, AlertWhere } from '../lib/api.ts';
  import { since } from '../lib/notices.ts';
  import { serverError } from '../lib/server-text.ts';
  import { FAMILIES, FAMILY_NAMES, iconURL, pageColor } from '../lib/icons.ts';
  import type { FamilyName } from '../lib/icons.ts';
  import type { Schedule } from '../lib/schedules.ts';
  import AlertSchedules from './AlertSchedules.svelte';
  import AreaTile from './AreaTile.svelte';

  interface Props {
    alert: CameraAlert | undefined;
    // These three live in the form, not in `alert`: the form's save is what
    // checks them.
    where?: AlertWhere;
    limitSchedules?: boolean;
    schedules?: Schedule[];
    areas: CameraArea[];
    cam: string;
    // The URL of the camera frame, empty until it arrives: the background of
    // the area tiles.
    frame: string;
    timezone: string;
    // The "Para onde vai", from /api/cameras. Null against a server older than
    // it.
    byEmail: EmailAlert | null;
    error?: string;
  }

  let {
    alert = $bindable(),
    where = $bindable('all'),
    limitSchedules = $bindable(false),
    schedules = $bindable([]),
    areas,
    cam,
    frame,
    timezone,
    byEmail,
    error = $bindable(''),
  }: Props = $props();

  // The tab only touches families and areas once the alert has been created by
  // the toggle; this only saves the `!`.
  const current = (): CameraAlert => alert ?? { enabled: false };

  const isEnabled = $derived(!!alert?.enabled);
  const families = $derived(alert?.families ?? []);
  const checkedList = $derived(alert?.areas ?? []);

  // Turning on for the first time starts with `person`, the highest priority:
  // with `vehicle`, a camera facing the street would alert hundreds of times a
  // day. Turning off keeps the rest, so turning on again needs no redo.
  function enable(sim: boolean) {
    alert = { ...(alert ?? { families: ['person'] }), enabled: sim };
    error = '';
  }

  function toggleFamily(f: FamilyName) {
    const newOne = families.includes(f) ? families.filter((x) => x !== f) : [...families, f];
    // In priority order, as the server lists them.
    alert = { ...current(), families: FAMILY_NAMES.filter((x) => newOne.includes(x)) };
    error = '';
  }

  function toggleArea(id: string, sim: boolean) {
    const newOne = sim ? [...checkedList, id] : checkedList.filter((x) => x !== id);
    alert = {
      ...current(),
      areas: areas.flatMap((a) => (a.id && newOne.includes(a.id) ? [a.id] : [])),
    };
    error = '';
  }

  function chooseWhere(v: AlertWhere) {
    where = v;
    error = '';
  }

  const addresses = $derived(byEmail?.to ?? []);
  const noList = $derived(!!byEmail?.missing?.includes('alerts.email.to'));
  const noSmtp = $derived(!!byEmail?.missing?.includes('smtp'));
  // The missing smtp section, or the rejected one, with the reason the boot
  // gave, and whatever else is missing for the alert to go out by email.
  const smtpDisabled = $derived(t.alertTab.emailOff(serverError(byEmail?.smtpError) ?? '', noList));
  const nAddresses = $derived(t.alertTab.addresses(addresses.length));
</script>

<label class="check">
  <input type="checkbox" checked={isEnabled} onchange={(e) => enable(e.currentTarget.checked)} />
  {t.alertTab.enable}
</label>

<div class="body" class:disabled={!isEnabled} inert={!isEnabled}>
  <div class="families" role="group" aria-label={t.alertTab.families}>
    {#each FAMILY_NAMES as f (f)}
      {@const on = families.includes(f)}
      <button
        type="button"
        class="ghost family"
        class:on
        aria-pressed={on}
        onclick={() => toggleFamily(f)}
      >
        <img src={iconURL(f, 14, pageColor(FAMILIES[f]))} alt="" width="14" height="14" />
        {FAMILIES[f].name}
      </button>
    {/each}
  </div>

  <div class="where" role="radiogroup" aria-label={t.alertTab.where}>
    <label class="check">
      <input
        type="radio"
        name="onde-do-alerta"
        checked={where === 'all'}
        onchange={() => chooseWhere('all')}
      />
      {t.alertTab.anywhere}
    </label>
    <label class="check" class:without={!areas.length}>
      <input
        type="radio"
        name="onde-do-alerta"
        checked={where === 'areas'}
        disabled={!areas.length}
        onchange={() => chooseWhere('areas')}
      />
      {t.alertTab.inAreas}
    </label>
    {#if !areas.length}
      <small class="muted">{t.alertTab.drawAreasFirst}</small>
    {:else if where === 'areas'}
      <div class="tiles" role="group" aria-label={t.alertTab.areas}>
        {#each areas as a, i (a.id ?? `new-${i}`)}
          {@const on = !!a.id && checkedList.includes(a.id)}
          <AreaTile
            {cam}
            area={a}
            {on}
            background={frame}
            onclick={() => {
              if (a.id) toggleArea(a.id, !on);
            }}
          />
        {/each}
      </div>
    {/if}
  </div>

  <AlertSchedules
    bind:limits={limitSchedules}
    bind:schedules
    {timezone}
    markIncomplete={!!error}
    onchange={() => (error = '')}
  />

  <div class="destination">
    <div class="title">{t.alertTab.destination}</div>
    {#if addresses.length && byEmail?.failingSince}
      <p class="failing">
        {t.alertTab.failing(
          nAddresses,
          since(byEmail.failingSince, Date.now()),
          serverError(byEmail) ?? '',
        )}
      </p>
      <p class="muted">{t.alertTab.alsoMarked}</p>
    {:else if addresses.length}
      <div>
        {t.alertTab.byEmailTo(nAddresses)}
        <ul class="addresses">
          {#each addresses as e (e)}<li>{e}</li>{/each}
        </ul>
      </div>
      <p class="muted">{t.alertTab.alsoMarked}</p>
    {:else}
      <p>{t.alertTab.onlyMarked}</p>
      {#if noSmtp}
        <small class="muted">{smtpDisabled}</small>
      {:else if noList}
        <small class="muted">{t.alertTab.noList}</small>
      {/if}
    {/if}
  </div>
  <small class="limit">{t.alertTab.limit}</small>
</div>

{#if error}<p class="small error" role="alert">{error}</p>{/if}

<style>
  .body {
    display: grid;
    gap: 14px;
  }
  .body.disabled {
    opacity: 0.45;
  }

  .families {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  /* The same button as the Detections families, with the label always visible. */
  .family {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 8px 11px;
    color: var(--dim);
  }
  .family.on {
    color: var(--fg);
    border-color: var(--accent);
  }
  .family img {
    display: block;
    flex: none;
  }
  .family:not(.on) img {
    opacity: 0.4;
  }

  .where {
    display: grid;
    gap: 10px;
  }
  .tiles {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }

  label.check {
    display: flex;
    align-items: center;
    gap: 9px;
    color: var(--fg);
    font-size: 15px;
  }
  label.check.without {
    color: var(--dim);
  }
  label.check input {
    width: 18px;
    height: 18px;
    min-height: 0;
    flex: none;
    accent-color: var(--accent);
  }
  small {
    font-size: 12px;
  }

  .destination {
    display: grid;
    gap: 8px;
    padding-top: 12px;
    border-top: 1px solid var(--line);
    font-size: 15px;
  }
  .destination p {
    margin: 0;
  }
  .title {
    color: var(--dim);
    font-size: 13px;
    font-weight: 600;
  }
  .addresses {
    margin: 2px 0 0;
    padding: 0;
    list-style: none;
    color: var(--dim);
    font-family: ui-monospace, monospace;
    font-size: 13px;
    overflow-wrap: anywhere;
  }
  .failing {
    color: var(--bad);
    overflow-wrap: anywhere;
  }

  .limit {
    color: var(--warn);
  }
  .error {
    margin: 0;
    color: var(--bad);
  }
</style>
