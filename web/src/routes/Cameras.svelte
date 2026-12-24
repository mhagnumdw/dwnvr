<script lang="ts">
  import { t } from '../lib/i18n/language.ts';
  import { onMount, onDestroy, tick, untrack } from 'svelte';
  import {
    cameras,
    loadCameras,
    loadHealth,
    health,
    pollHealth,
    REPO_URL,
  } from '../lib/state.svelte.ts';
  import { api, messageOf } from '../lib/api.ts';
  import type {
    CameraArea,
    Camera,
    AlertSchedule,
    RegisteredCamera,
    AlertWhere,
    Orphan,
    Stream,
  } from '../lib/api.ts';
  import { currentParams, write } from '../lib/route.svelte.ts';
  import {
    hhmm,
    formatDays,
    kbps,
    bytes,
    mbToBytes,
    resolution,
    ddmm,
    duration,
    recordedWithGap,
    hourOfMinute,
  } from '../lib/format.ts';
  import { LEVELS, level } from '../lib/help.ts';
  import Modal from '../components/Modal.svelte';
  import ConfirmDialog from '../components/ConfirmDialog.svelte';
  import NoCameras from '../components/NoCameras.svelte';
  import Icon from '../components/Icon.svelte';
  import HealthFooter from '../components/HealthFooter.svelte';
  import Tabs from '../components/Tabs.svelte';
  import AreaLabel from '../components/AreaLabel.svelte';
  import AreaTile from '../components/AreaTile.svelte';
  import type AreaEditorT from '../components/AreaEditor.svelte';
  import type AlertTabT from '../components/AlertTab.svelte';
  import { family, familyIcon, iconURL, byPriority, pageColor } from '../lib/icons.ts';
  import { DEFAULT_RULE, MAX_AREAS, registryPoints } from '../lib/area.ts';
  import {
    MAX_SCHEDULES,
    fromServer,
    toServer,
    hoursSummary,
    daysSummary,
    valid,
  } from '../lib/schedules.ts';
  import type { Schedule } from '../lib/schedules.ts';
  import type { Point, Rule } from '../lib/area.ts';
  import { forgetLastSegment, fullFrame, lastSegment } from '../lib/thumbs.ts';

  // The camera in the form, plus what the screen knows about its audio. Fields
  // starting with `_` are not sent to the API.
  type Draft = RegisteredCamera & {
    _new: boolean;
    _hasAudio: boolean;
    _audioCodecs: string[];
    _probing: boolean;
    _probeError: string;
  };

  // Whose recordings are about to be deleted: a registered camera or an orphan.
  interface Target {
    id: string;
    name: string;
    bytes: number;
    orphan: boolean;
  }

  let editing = $state<Draft | null>(null); // copy of the camera being edited, or null
  let removing = $state<RegisteredCamera | null>(null); // camera awaiting removal confirmation
  let deleting = $state<Target | null>(null); // recordings awaiting deletion confirmation
  let deleteRecordings = $state(false); // checkbox in the removal dialog
  let saving = $state(false);
  let error = $state('');
  // The server's rejection on save. It lives inside the form, next to "salvar":
  // the page's `error` shows up behind the Modal's dark backdrop.
  let formError = $state('');

  // The form tabs. It always opens on the first one: that's where the name and
  // the quota are, which is what you look for when registering. "Áreas" and
  // "Alerta" only work with motion marking on and the object detector
  // configured: without both, the camera has no detection, so an area would
  // have nothing to filter and an alert nothing to report. Without them the two
  // tabs stay, and say what's missing: hidden, nobody would know they exist.
  // Turning marking off deletes nothing.
  const withDetection = $derived(!!editing?.detect && !!cameras.detector);
  const TABS = $derived([
    { id: 'recording', label: t.cameras.tabs.recording },
    { id: 'detection', label: t.cameras.tabs.detection },
    {
      id: 'areas',
      label: editing?.areas?.length
        ? t.cameras.areasCount(editing.areas.length)
        : t.cameras.tabs.areas,
    },
    { id: 'alert', label: t.cameras.tabs.alert },
  ]);
  let tab = $state('recording');
  // When registering, the footer walks through the tabs one by one and "salvar"
  // only shows on the last: whoever registers goes through everything. When
  // editing you go straight to one thing, and the tabs are enough.
  const tabIndex = $derived(TABS.findIndex((a) => a.id === tab));
  const guided = $derived(!!editing?._new && tabIndex < TABS.length - 1);
  // After the switch, focus goes to the new panel: the previous one becomes
  // `inert` and the clicked button may vanish from the footer, and without this
  // focus falls to <body> and Tab restarts from the top. Moving forward, it
  // goes to the first field, so whoever was typing and pressing Enter keeps
  // typing. Moving back, it goes to the tab: on a phone, focusing the text
  // field would open the keyboard unasked.
  async function goTo(step: number) {
    tab = TABS[tabIndex + step]?.id ?? tab;
    await tick();
    const target =
      step > 0
        ? document
            .getElementById(`cam-panel-${tab}`)
            ?.querySelector<HTMLElement>('input, select, textarea, button')
        : document.getElementById(`cam-tab-${tab}`);
    target?.focus();
  }

  const newOnes = $derived(cameras.streams.filter((s) => !s.registered));
  const bounds = $derived(cameras.ranges);

  // go2rtc restart: it only reads go2rtc.yaml at startup.
  let confirmingRestart = $state(false);
  let restarting = $state(false);
  // go2rtc answers the request before restarting: asking right afterward still
  // hits the old process, with the old list.
  const RESTART_FIRST_ASK_MS = 1500;
  const RESTART_INTERVAL_MS = 1000;
  // Measured on a local go2rtc: it's back in under 2 s. Past that, give up and
  // let the screen show the connection error, which is the truth.
  const RESTART_GIVE_UP_MS = 20000;

  const registered = $derived(new Set(cameras.list.map((c) => c.id)));
  // A registered camera that left the file stops recording after the restart:
  // it's the only effect of the restart that someone might not want, and the
  // dialog repeats it.
  const willStop = $derived(
    (cameras.go2rtcConfigFile?.notInFile ?? []).filter((id) => registered.has(id)),
  );

  // While the probe hasn't answered, the audio options stay locked; if it
  // FAILS, they are unlocked. Not being able to check is not the same as
  // knowing there's no audio, and locking in that case would prevent
  // configuring a good camera that was just offline when it was registered.
  const audioBlocked = $derived(!editing?._hasAudio && !editing?._probeError);

  // `#cams?editar=<id>` opens the camera's form directly: it's the link on the
  // Diagnostics screen for someone who has detection turned off. The parameter
  // is consumed on open, otherwise reloading the page would reopen the form.
  onMount(async () => {
    const id = currentParams().get('edit');
    if (!cameras.list.length) await loadCameras();
    if (!id) return;
    write({ edit: null });
    const cam = cameras.list.find((c) => c.id === id);
    // With another form already open (the list may have arrived by another path
    // while this one was waiting), the open request does not replace it.
    if (cam && !editing) edit(cam);
  });

  // The common path for a new camera is to switch windows, edit go2rtc.yaml and
  // come back: reloading when the tab reappears saves a button click. With the
  // tab hidden there's no cost at all - the event only fires on the switch.
  function onReturnToTab() {
    if (!document.hidden) void loadCameras();
  }
  onMount(() => {
    document.addEventListener('visibilitychange', onReturnToTab);
    return () => {
      document.removeEventListener('visibilitychange', onReturnToTab);
    };
  });

  const stop = pollHealth();
  onDestroy(stop);

  function statusOf(id: string) {
    return health.cameras.find((h) => h.id === id);
  }

  // estimateDays answers "with this quota, how many days of recording fit?" -
  // and the server already answers that in retainDays, at the density of what
  // is recorded.
  //
  // Here we only lack the "what if I set 40 GB?" of the edit form, and scaling
  // is enough for that: the estimate is linear in the quota (days = quota /
  // consumption per day), so the ratio between the typed quota and the recorded
  // one gives the new number without repeating in JS the math that Go does. The
  // denominator is st.quotaMB, which is always the saved quota - cam.quotaMB is
  // what's in the form and moves while you type.
  function estimateDays(cam: Camera, quotaMB = cam.quotaMB) {
    const st = statusOf(cam.id);
    if (!st?.retainDays || !st.quotaMB || quotaMB === undefined) return undefined;
    return (st.retainDays * quotaMB) / st.quotaMB;
  }

  function newItem(streamName: string) {
    const s = cameras.streams.find((x) => x.name === streamName);
    editing = {
      id: streamName,
      // The stream name in go2rtc, untouched: "cam_frente" stays "cam_frente".
      name: streamName,
      enabled: true,
      audio: 'none',
      quotaMB: 10240,
      segmentSeconds: 30,
      maxDays: 0,
      // All three come from the server defaults, where detection starts OFF:
      // whoever only records pays nothing for it. The literal only covers a
      // response without "padrao".
      detect: cameras.defaults?.detect ?? false,
      detectMethod: cameras.defaults?.detectMethod ?? 'kleinberg-p',
      detectSensitivity: cameras.defaults?.detectSensitivity ?? 5,
      _new: true,
      ...audioKnown(s),
    };
    tab = 'recording';
    formError = '';
    openAlert();
    void probeAudio(streamName);
  }

  // `initialTab`: the card's areas or alert block opens the form directly on
  // its tab.
  function edit(cam: RegisteredCamera, initialTab = 'recording') {
    const s = cameras.streams.find((x) => x.name === cam.id);
    editing = { ...cam, _new: false, ...audioKnown(s) };
    tab = initialTab;
    formError = '';
    openAlert();
    void probeAudio(cam.id);
  }

  // The alert's "where" and "when" on the card, in the words of the "Alerta"
  // tab. A marked area that no longer exists is not shown; schedules go as the
  // tab lists them ("todo dia · 12:30 às 13:59").
  function alertWhereOnCard(cam: RegisteredCamera) {
    const ids = cam.alert?.areas ?? [];
    if (!ids.length) return t.alertTab.anywhere;
    const names = (cam.areas ?? []).filter((a) => a.id && ids.includes(a.id)).map((a) => a.name);
    return t.cameras.onlyIn(names.join(', '));
  }
  // The bell on the thumbnail: the area is among those of the enabled alert. An
  // alert on the whole image marks none, because it doesn't depend on an area.
  const alertInArea = (cam: RegisteredCamera, a: CameraArea) =>
    !!cam.alert?.enabled && !!a.id && !!cam.alert.areas?.includes(a.id);
  function alertWhenOnCard(hs: AlertSchedule[] | undefined) {
    const validItems = fromServer(hs).filter(valid);
    if (!validItems.length) return t.cameras.anyTime;
    return validItems
      .map((h) => `${daysSummary(h.days)} · ${hoursSummary(h.from, h.to)}`)
      .join('; ');
  }

  // What's already known about the audio when the form opens. On an idle stream
  // that is always "none", and it's a lie: go2rtc only lists the tracks while
  // someone is consuming the stream. That's why probeAudio() comes right after.
  const audioKnown = (s: Stream | undefined) => ({
    _hasAudio: s?.hasAudio ?? false,
    _audioCodecs: s?.audioCodecs ?? [],
    _probing: false,
    _probeError: '',
  });

  // Asks the server whether the camera delivers audio. Only worth it when the
  // answer we already have is "no": a "yes" came from medias and doesn't
  // change.
  //
  // The answer can take a few seconds (the server opens the stream to find
  // out), so the form is already on screen when it arrives - hence the check
  // that it's still the same form, which discards the answer for a form that
  // was closed or replaced by another.
  async function probeAudio(streamName: string) {
    const form = editing;
    if (!form || form._hasAudio) return;
    form._probing = true;
    try {
      const r = await api.probeStream(streamName);
      if (editing !== form) return;
      form._hasAudio = r.hasAudio;
      form._audioCodecs = r.audioCodecs ?? [];
      form._probeError = r.error ?? '';
    } catch (e) {
      if (editing !== form) return;
      form._probeError = messageOf(e);
    } finally {
      if (editing === form) form._probing = false;
    }
  }

  // Invalid field on a hidden tab: the browser rejects the submit, but it can't
  // show the bubble on an invisible field, and "salvar" seems to do nothing.
  // The first invalid field brings its tab to the front and shows the reason;
  // the following ones from the same submit wait for the next click.
  async function invalidField(e: Event) {
    const field = e.target as HTMLInputElement;
    const panel = field.closest<HTMLElement>('[role="tabpanel"]');
    const owner = panel?.dataset['tab'];
    if (!owner || owner === tab) return;
    tab = owner;
    await tick();
    field.reportValidity();
  }

  // --- the Areas tab --------------------------------------------------------

  // The background frame for the areas: the keyframe of the last segment,
  // decoded here at the camera's resolution. It's used by the editor and by the
  // area thumbnails, on this tab and on "Alerta". It's only fetched when one of
  // them opens - "Alerta", if the camera has an area - and is dropped from
  // memory when the form closes.
  let frame = $state<{
    cam: string;
    t: number | null;
    url: string;
    ratio: number;
    fetching: boolean;
    error: string;
  } | null>(null);
  // Each fetch gets its own number: the response of a fetch already replaced by
  // another, or of a form already closed, is discarded.
  let fetchSeq = 0;
  // The URL of the frame of the camera being edited, empty until it arrives:
  // the background of the area thumbnails.
  const cameraFrame = $derived(editing && frame?.cam === editing.id ? frame.url : '');

  function releaseFrame() {
    fetchSeq++;
    if (frame?.url) URL.revokeObjectURL(frame.url);
    frame = null;
  }

  async function frameUrl(bmp: ImageBitmap) {
    const c = document.createElement('canvas');
    c.width = bmp.width;
    c.height = bmp.height;
    c.getContext('2d')?.drawImage(bmp, 0, 0);
    const blob = await new Promise<Blob | null>((r) => {
      c.toBlob(r, 'image/jpeg', 0.9);
    });
    if (!blob) throw new Error(t.cameras.frameStoreFailed);
    return URL.createObjectURL(blob);
  }

  async function fetchFrame(cam: string, newItem: boolean) {
    const mine = ++fetchSeq;
    const before = frame?.cam === cam ? frame : null;
    if (!before && frame?.url) URL.revokeObjectURL(frame.url);
    frame = {
      cam,
      t: before?.t ?? null,
      url: before?.url ?? '',
      ratio: before?.ratio ?? 16 / 9,
      fetching: true,
      error: '',
    };
    const q = frame;
    // The new camera hasn't recorded yet, and the server doesn't even know it.
    if (newItem) {
      q.fetching = false;
      q.error = t.cameras.noRecordingYet;
      return;
    }
    try {
      const last = await lastSegment(cam);
      if (last === null) throw new Error(t.cameras.noRecordingToDraw);
      const bmp = await fullFrame(cam, last);
      const ratio = bmp.width / bmp.height;
      const url = await frameUrl(bmp).finally(() => {
        bmp.close();
      });
      if (mine !== fetchSeq) {
        URL.revokeObjectURL(url);
        return;
      }
      if (q.url) URL.revokeObjectURL(q.url);
      q.t = last;
      q.url = url;
      q.ratio = ratio;
    } catch (e) {
      if (mine === fetchSeq) q.error = messageOf(e);
    } finally {
      if (mine === fetchSeq) q.fetching = false;
    }
  }

  $effect(() => {
    const cam = editing?.id;
    const withThumbnails = tab === 'areas' || (tab === 'alert' && !!editing?.areas?.length);
    if (!withThumbnails || !withDetection || !cam) return;
    const newItem = !!editing?._new;
    // The frame is read and the fetch starts untracked: a fetch that failed
    // retries when entering one of the tabs, and not on every frame change,
    // which would endlessly repeat a request that fails. The fetch itself reads
    // and writes the frame before the first await.
    untrack(() => {
      const q = frame;
      if (q?.cam !== cam || (q.error && !q.fetching)) void fetchFrame(cam, newItem);
    });
  });
  $effect(() => {
    if (!editing) releaseFrame();
  });
  onDestroy(releaseFrame);

  const frameCaption = (ms: number | null) =>
    ms === null ? '' : t.cameras.frameOf(ddmm(ms), hhmm(ms));

  // The editor comes in a separate chunk, as in Detections.
  let AreaEditor = $state<typeof AreaEditorT | null>(null);
  // The area open in the editor: its index, or null for a new one.
  let openedArea = $state<{ index: number | null } | null>(null);

  function openArea(index: number | null) {
    if (!AreaEditor)
      void import('../components/AreaEditor.svelte').then((m) => {
        AreaEditor = m.default;
      });
    openedArea = { index };
  }

  function applyArea(points: Point[], rule: Rule, name: string) {
    if (!editing || !openedArea) return;
    const areas = editing.areas ?? [];
    const i = openedArea.index;
    const newOne: CameraArea = {
      ...(i === null ? { id: newAreaId(areas) } : areas[i]),
      name,
      rule,
      points: registryPoints(points),
    };
    editing.areas = i === null ? [...areas, newOne] : areas.map((a, j) => (j === i ? newOne : a));
    openedArea = null;
  }

  // The new area's id is born here, not on the server, so the alert can mark it
  // before the camera is saved. Same format as the server: 6 lowercase letters
  // and digits, no repeats within the camera.
  function newAreaId(areas: CameraArea[]) {
    const alphabet = 'abcdefghijklmnopqrstuvwxyz0123456789';
    for (;;) {
      const b = crypto.getRandomValues(new Uint8Array(6));
      const id = Array.from(b, (v) => alphabet[v % alphabet.length]).join('');
      if (!areas.some((a) => a.id === id)) return id;
    }
  }

  // The area to delete, awaiting confirmation: its index.
  let deletingArea = $state<number | null>(null);

  const usedInAlert = (id: string | undefined) =>
    !!id &&
    !!editing?.alert?.enabled &&
    alertWhere === 'areas' &&
    !!editing.alert.areas?.includes(id);

  // The list's "apagar" and the editor's "apagar área". Both confirm first: an
  // area deleted by mistake is an area to redraw. The editor sits on top of
  // everything, so it closes first, and the confirmation appears over the form.
  function deleteArea(i: number) {
    openedArea = null;
    deletingArea = i;
  }

  // removeArea deletes the area and removes it from the alert. An alert left
  // without the areas it had is turned off, and does not fall back to the whole
  // image; the families and the "só nas áreas marcadas" stay, so it can be
  // turned back on by choosing again.
  function removeArea(i: number) {
    if (!editing) return;
    const id = editing.areas?.[i]?.id;
    editing.areas = (editing.areas ?? []).filter((_, j) => j !== i);
    const al = editing.alert;
    if (id && al?.areas?.includes(id)) {
      const remain = al.areas.filter((x) => x !== id);
      editing.alert = {
        ...al,
        areas: remain,
        enabled: al.enabled && (alertWhere === 'all' || remain.length > 0),
      };
    }
  }

  // --- the Alert tab -------------------------------------------------------

  // Comes in a separate chunk, only downloaded when the tab exists.
  let AlertTab = $state<typeof AlertTabT | null>(null);
  $effect(() => {
    if (withDetection && !AlertTab)
      void import('../components/AlertTab.svelte').then((m) => {
        AlertTab = m.default;
      });
  });

  // Where the alert applies, as the tab shows it (see AlertWhere): "só nas
  // áreas marcadas" with none marked, and saving rejects.
  let alertWhere = $state<AlertWhere>('all');
  let alertError = $state('');
  // The schedules as the tab edits them, in minutes. With the box unchecked,
  // saving deletes `schedules`: empty means any time.
  let limitSchedules = $state(false);
  let alertSchedules = $state<Schedule[]>([]);

  function openAlert() {
    alertWhere = editing?.alert?.areas?.length ? 'areas' : 'all';
    alertSchedules = fromServer(editing?.alert?.schedules);
    limitSchedules = alertSchedules.length > 0;
    alertError = '';
  }

  // "America/Fortaleza (UTC−03:00)": the time zone the schedules apply in,
  // which is the server's and not the browser's.
  const serverTimezone = $derived.by(() => {
    const c = health.clock;
    if (!c) return '';
    const s = Math.abs(c.offsetSeconds);
    const utc = `UTC${c.offsetSeconds < 0 ? '−' : '+'}${hourOfMinute(Math.floor(s / 60))}`;
    return c.zone ? `${c.zone} (${utc})` : utc;
  });

  // What's missing in an enabled alert for it to be saved. With the tab hidden
  // there's nothing to check: the alert stays as it was.
  function missingInAlert() {
    const al = editing?.alert;
    if (!withDetection || !al?.enabled) return '';
    if (!al.families?.length) return t.cameras.needFamily;
    if (alertWhere === 'areas' && !al.areas?.length) return t.cameras.needArea;
    if (limitSchedules) {
      if (alertSchedules.some((h) => !valid(h))) return t.cameras.badSchedule;
      if (!alertSchedules.length) return t.cameras.needSchedule;
      if (alertSchedules.length > MAX_SCHEDULES) return t.cameras.tooManySchedules(MAX_SCHEDULES);
    }
    return '';
  }

  // How long saving waits for the server. The form stays locked while saving,
  // and without a deadline a stalled server would keep it open forever.
  const SAVE_TIMEOUT_MS = 30_000;

  async function save() {
    if (!editing) return;
    formError = '';
    const missing = missingInAlert();
    if (missing) {
      alertError = missing;
      tab = 'alert';
      return;
    }
    saving = true;
    try {
      const { _new, _hasAudio, _audioCodecs, _probing, _probeError, ...cam } = editing;
      // On the whole image, the areas marked before no longer apply.
      if (cam.alert && alertWhere === 'all') cam.alert = { ...cam.alert, areas: [] };
      if (cam.alert)
        cam.alert = {
          ...cam.alert,
          schedules: limitSchedules ? toServer(alertSchedules) : [],
        };
      await api.saveCamera(cam, AbortSignal.timeout(SAVE_TIMEOUT_MS));
      await loadCameras();
      editing = null;
    } catch (e) {
      // The form doesn't close during submit (cancel, remove and Escape wait),
      // so this is the same one that was sent.
      formError =
        e instanceof DOMException && e.name === 'TimeoutError'
          ? t.cameras.saveTimeout(SAVE_TIMEOUT_MS / 1000)
          : messageOf(e);
    } finally {
      saving = false;
    }
  }

  // The size comes from the diagnostics measurement, the same source as the
  // card's disk chip: saying "apagar 3,2 GB" only helps if the number is the
  // one the person was already seeing.
  function sizeOf(cam: Camera) {
    return statusOf(cam.id)?.diskBytes ?? 0;
  }

  // A normalized target so a single dialog serves both cases: the registered
  // camera, which has a name and status, and the orphan, which only has what
  // the disk scan found.
  const cameraTarget = (cam: RegisteredCamera): Target => ({
    id: cam.id,
    name: cam.name,
    bytes: sizeOf(cam),
    orphan: false,
  });

  const orphanTarget = (o: Orphan): Target => ({
    id: o.id,
    name: o.id,
    bytes: o.bytes,
    orphan: true,
  });

  function openRemoval(cam: RegisteredCamera) {
    // Always unchecked on open: preserving the recordings is the default, and
    // inheriting the checkbox from a previous removal would delete video nobody
    // asked to delete.
    deleteRecordings = false;
    removing = cam;
  }

  async function confirmRemoval() {
    const cam = removing;
    if (!cam) return;
    const withRecordings = deleteRecordings;
    removing = null;
    error = '';
    try {
      await api.deleteCamera(cam.id, { recordings: withRecordings });
      await loadCameras();
      await loadHealth();
    } catch (e) {
      error = messageOf(e);
    }
  }

  const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

  async function restartGo2rtc() {
    confirmingRestart = false;
    restarting = true;
    error = '';
    try {
      await api.restartGo2rtc();
      // Asks the API directly, bypassing the state: while go2rtc is down, the
      // response carries go2rtcError, and putting it on screen would flash the
      // "não foi possível falar com o go2rtc" warning in the middle of a normal
      // restart.
      const giveUp = Date.now() + RESTART_GIVE_UP_MS;
      await wait(RESTART_FIRST_ASK_MS);
      while (Date.now() < giveUp) {
        const data = await api.cameras().catch(() => null);
        if (data && !data.go2rtcError) break;
        await wait(RESTART_INTERVAL_MS);
      }
    } catch (e) {
      error = messageOf(e);
    } finally {
      await loadCameras();
      await loadHealth();
      restarting = false;
    }
  }

  async function confirmDeletion() {
    const target = deleting;
    if (!target) return;
    deleting = null;
    error = '';
    try {
      await api.deleteRecordings(target.id);
      forgetLastSegment(target.id);
      // Both: loadCameras rebuilds the orphan list, loadHealth rebuilds the
      // disk chip. Without the second, the card would keep showing the bytes
      // that are already gone.
      await loadCameras();
      await loadHealth();
    } catch (e) {
      error = messageOf(e);
    }
  }
</script>

<div class="page">
  <!-- With the list not loaded, go2rtcError is from the last good read: we
       can't claim the registered cameras are still recording. -->
  {#if cameras.go2rtcError && !cameras.error}
    <p class="card warnbox small">
      {t.cameras.go2rtcUnreachable(cameras.go2rtcError)}<br />
      {t.cameras.stillRecording}
    </p>
  {/if}

  <!-- Without this, the first load that fails left the list empty and the
       screen said "nenhuma câmera cadastrada", which is false. -->
  {#if cameras.error}
    <p class="card errbox small">{t.common.camerasLoadFailed(cameras.error)}</p>
  {/if}

  {#if error}<p class="card errbox small">{error}</p>{/if}

  <div class="list">
    {#each cameras.list as cam (cam.id)}
      {@const st = statusOf(cam.id)}
      <div class="card cam">
        <div class="row wrap head">
          <span class="dot" class:ok={st?.connected} class:bad={cam.enabled && st && !st.connected}
          ></span>
          <strong>{cam.name}</strong>
          <code class="muted small">{cam.id}</code>
          <span class="spacer"></span>
          <!-- The three in their own group so they wrap together: loose in the
               row, on a phone screen "remover" dropped alone to the left, far
               from the other two and from the corner where the thumb expects to
               find it. -->
          <div class="row actions">
            <button class="ghost small" onclick={() => edit(cam)}>{t.cameras.edit}</button>
            <!-- Full label: just "gravações" would read as "see the recordings". -->
            <button class="ghost small danger" onclick={() => (deleting = cameraTarget(cam))}>
              {t.cameras.deleteRecordings}
            </button>
            <button class="ghost small danger" onclick={() => openRemoval(cam)}
              >{t.cameras.remove}</button
            >
          </div>
        </div>

        <div class="row wrap chips">
          {#if !cam.enabled}<span class="chip">{t.cameras.disabled}</span>{/if}
          <span class="chip">{st?.videoCodec ?? '-'}</span>
          <span class="chip">{resolution(st?.width, st?.height)}</span>
          <span class="chip">{t.cameras.audioChip(cam.audio ?? '')}</span>
          {#if cam.detect}
            <span class="chip" title={t.help.sensitivity}>
              {t.cameras.motionChip(
                level(cam.detectSensitivity)?.label ?? cam.detectSensitivity ?? '',
              )}
            </span>
          {/if}
          <span class="chip">{kbps(st?.bitrateKbps)}</span>
          <span class="chip"
            >{t.cameras.usage(bytes(st?.diskBytes ?? 0), mbToBytes(cam.quotaMB))}</span
          >
          <!-- The "retido / cabem" pair is what makes the quota understandable:
               the first is the past that exists, the second is what it still
               has room for. Alone, each one misleads. The explanation is the
               same as the equivalent column in Diagnostics, and comes from
               ajudas.ts precisely so it doesn't diverge from it. The "Desde"
               goes only here and in the cell there: it's per camera, unlike the
               rest of the text, and wouldn't fit in the chip without pushing
               the others. -->
          {#if st?.oldestSegmentAt}
            {@const since = new Date(st.oldestSegmentAt)}
            {@const retained = Date.now() - since.getTime()}
            {@const recorded = recordedWithGap(retained, st.recordedMs)}
            <span
              class="chip retained"
              title="{t.help.retained} {t.cameras.since(ddmm(since.getTime()))}"
            >
              {t.cameras.retained(duration(retained))}{#if recorded}
                · {t.cameras.recorded(duration(recorded))}{/if}
            </span>
          {/if}
          {#if st?.retainDays}
            <span class="chip retain" title={t.help.fit}
              >{t.cameras.fits(formatDays(st.retainDays))}</span
            >
          {/if}
        </div>

        <!-- Where the files really are. Whenever the question leaves the
             browser - making a backup, looking at the disk over ssh, working
             out where the usage chip's bytes came from - this is the path you
             look for, and it wasn't written anywhere in the interface. Its own
             row because it's the only chip that can get long: next to the
             others it would push the retention out of alignment with every
             folder name. -->
        {#if cam.dir}
          <div class="row wrap chips">
            <span class="chip storage" title={t.cameras.storageHint}
              >{t.cameras.storage(cam.dir)}</span
            >
          </div>
        {/if}

        <!-- The areas and the alert, as their tabs show them: each block is a
             shortcut to edit the camera already on its tab. Same condition as
             the tabs, so the card doesn't talk about areas that filter nothing
             or an alert with nothing to report. They come after the storage
             because they are the largest on the card: short rows stay together. -->
        {#if cam.detect && cameras.detector}
          {#if cam.areas?.length}
            <button type="button" class="ghost block" onclick={() => edit(cam, 'areas')}>
              {@render blockTitle('area', t.cameras.tabs.areas)}
              <span class="card-areas">
                {#each cam.areas as a, i (a.id ?? i)}
                  <AreaTile cam={cam.id} area={a} alert={alertInArea(cam, a)} />
                {/each}
              </span>
            </button>
          {/if}
          {#if cam.alert}
            {@const al = cam.alert}
            <button type="button" class="ghost block" onclick={() => edit(cam, 'alert')}>
              {@render blockTitle('bell', t.cameras.tabs.alert)}
              {#if al.enabled}
                <span class="alert-rows">
                  <span class="alert-row">
                    {#each byPriority(al.families ?? []) as f (f)}
                      {@const ic = familyIcon(f)}
                      <span class="family">
                        {#if ic}<img
                            src={iconURL(ic, 14, pageColor(family(f)))}
                            alt=""
                            width="14"
                            height="14"
                          />{/if}
                        {family(f).name}
                      </span>
                    {/each}
                  </span>
                  <span class="alert-row">
                    <Icon name="area" size={16} />
                    {alertWhereOnCard(cam)}
                  </span>
                  <span class="alert-row">
                    <Icon name="clock" size={16} />
                    {alertWhenOnCard(al.schedules)}
                  </span>
                </span>
              {:else}
                <span class="muted">{t.cameras.alertOff}</span>
              {/if}
            </button>
          {/if}
        {/if}

        {#if st?.lastError && !st.connected}
          <p class="small err">{st.lastError}</p>
        {/if}
      </div>
    {/each}

    {#if !cameras.list.length && !cameras.loading && !cameras.error}
      <NoCameras link={false} />
    {/if}
  </div>

  <!-- Always visible, even when empty: while this block only appeared when
       there was a new stream, whoever reached the screen with everything
       already registered didn't find the add button and concluded it didn't
       exist. -->
  <div class="card help">
    <div class="row title">
      <h3>{t.cameras.available}</h3>
      <button
        class="ghost refresh"
        class:spinning={cameras.loading}
        onclick={loadCameras}
        disabled={cameras.loading}
        aria-label={t.cameras.refresh}
        title={t.cameras.refreshHint}
      >
        <Icon name="refresh" size={16} stroke={2.4} />
      </button>
    </div>

    {#if cameras.go2rtcConfigFile}
      {@const file = cameras.go2rtcConfigFile}
      <div class="card warnbox notice">
        <p class="small">
          {t.cameras.fileChangedBefore}<code>go2rtc.yaml</code>{t.cameras.fileChangedAfter}
        </p>
        <ul class="small">
          {#each file.added ?? [] as id (id)}
            <li>
              <code>{id}</code>
              <span class="muted">{t.cameras.fileAdded}</span>
            </li>
          {/each}
          {#each file.changed ?? [] as id (id)}
            <li><code>{id}</code> <span class="muted">{t.cameras.fileUpdated}</span></li>
          {/each}
          {#each file.notInFile ?? [] as id (id)}
            <li>
              <code>{id}</code>
              <span class="muted">
                {registered.has(id) ? t.cameras.fileLeftRegistered : t.cameras.fileLeftNew}
              </span>
            </li>
          {/each}
        </ul>
        <div class="row action">
          <button class="warn" onclick={() => (confirmingRestart = true)} disabled={restarting}>
            {restarting ? t.cameras.restarting : t.cameras.restartGo2rtc}
          </button>
        </div>
      </div>
    {/if}

    {#if newOnes.length}
      <div class="row wrap">
        {#each newOnes as s (s.name)}
          <button title={t.cameras.clickToAdd} onclick={() => newItem(s.name)}>
            + {s.name}
            {#if s.hasAudio}<span class="chip">{t.cameras.audioStream}</span>{/if}
            {#if s.transcoding}<span class="chip warn">ffmpeg</span>{/if}
          </button>
        {/each}
      </div>
    {:else if cameras.error}
      <p class="muted small streams-empty">{t.cameras.noStreamsNoDwnvr}</p>
    {:else if cameras.go2rtcError}
      <p class="muted small streams-empty">
        {t.cameras.noStreamsNoGo2rtc}
      </p>
    {:else}
      <p class="muted small streams-empty">
        {t.cameras.noNewStreams}
      </p>
    {/if}

    <!-- After the list: whoever already understands how it works wants the
         button first, and whoever doesn't reads the explanation next to what it
         explains. -->
    <p class="muted small explain">
      {t.cameras.explainBefore}<code>go2rtc.yaml</code>{t.cameras.explainAfter}
    </p>

    <!-- No warning doesn't mean the file is the same: changing the ffmpeg
         source of a camera that is recording is not detectable (see
         go2rtc.FindDrift). The restart stays within reach, discreet. -->
    {#if !cameras.go2rtcConfigFile && !cameras.go2rtcError}
      <p class="muted small restart">
        {t.cameras.notHereBefore}<code>go2rtc.yaml</code>{t.cameras.notHereAfter}
        <button class="link" onclick={() => (confirmingRestart = true)} disabled={restarting}>
          {restarting ? t.cameras.restarting : t.cameras.restartTheGo2rtc}
        </button>
      </p>
    {/if}
  </div>

  <!-- Only shows when there's something: a permanently empty section would
       suggest that leftover orphan recordings are the normal state, and they're
       not. -->
  {#if cameras.orphans.length}
    <div class="card orphans">
      <h3>{t.cameras.orphans}</h3>
      <p class="muted small">
        {t.cameras.orphansExplain}
      </p>

      {#each cameras.orphans as o (o.id)}
        <!-- The row doesn't wrap; the data block does. That way the button
             always stays in the same corner, instead of dropping to the left
             when the chips don't fit. -->
        <div class="row orphan">
          <div class="row wrap data">
            <code>{o.id}</code>
            {#if o.days}
              <span class="chip">{bytes(o.bytes)}</span>
              <span class="chip">
                {t.cameras.orphanSpan(ddmm(o.firstMs), ddmm(o.lastMs), t.format.days(o.days))}
              </span>
            {:else}
              <!-- Directory without an index: leftover from an eviction or a
                   manual copy. We can't tell the size, but hiding it would be
                   worse. -->
              <span class="chip warn">{t.cameras.noIndex}</span>
            {/if}
          </div>
          <button class="ghost small danger" onclick={() => (deleting = orphanTarget(o))}>
            {t.cameras.delete}
          </button>
        </div>
      {/each}
    </div>
  {/if}

  <HealthFooter />
</div>

<!-- The top of the card's areas and alert blocks: the icon, the name and the
     "editar", which says what clicking the block does. -->
{#snippet blockTitle(icon: 'area' | 'bell', name: string)}
  <span class="block-title">
    <Icon name={icon} size={14} />
    {name}
    <span class="ir">{t.cameras.edit} <Icon name="chevronDir" size={14} /></span>
  </span>
{/snippet}

<!-- What the "Áreas" and "Alerta" tabs show when the camera has no detection:
     what's missing and how to fix it. Marking, when off, is turned on in the
     adjacent tab; the object detector lives in dwnvr.yaml, and the screen only
     points to the docs. -->
{#snippet noDetection(toUse: string, unused: string, stored: string)}
  <div class="no-detection">
    {#if !cameras.detector}
      <p class="small">
        {t.cameras.noDetectorBefore}<code>dwnvr.yaml</code>{t.cameras.noDetectorAfter(unused)}
      </p>
      <a class="small" href="{REPO_URL}{t.cameras.detectorDocs}" target="_blank" rel="noopener"
        >{t.cameras.howToEnableDetector}</a
      >
    {:else}
      <p class="small">
        {t.cameras.noDetectionBefore}<b>{t.cameras.markMotion}</b>{t.cameras.noDetectionAfter(
          toUse,
        )}
      </p>
      <button type="button" class="ghost small" onclick={() => (tab = 'detection')}>
        {t.cameras.goToDetection}
      </button>
    {/if}
    {#if stored}<p class="muted small">{stored}</p>{/if}
  </div>
{/snippet}

{#if editing}
  <!-- Escape in the area editor closes only the editor: the form below stays. -->
  <Modal
    variableHeight
    onclose={() => {
      if (!openedArea && !saving) editing = null;
    }}
  >
    <!-- When registering, before the last tab, submit means "next": Enter in a
         field advances, and the browser's validation blocks an empty field
         before leaving its tab. -->
    <form
      class="fields"
      onsubmit={(e) => {
        e.preventDefault();
        void (guided ? goTo(1) : save());
      }}
      oninvalidcapture={invalidField}
    >
      <h3>
        {editing._new ? t.cameras.registerTitle(editing.id) : t.cameras.editTitle(editing.id)}
      </h3>

      <Tabs tabs={TABS} bind:active={tab} prefix="cam" />

      <!-- The panels stack in the same grid cell, and the hidden one just
           disappears from view, with zero height: its fields still go in the
           submit, and the form has the height of the open tab, without the gap
           the tallest one left on the others. So the tabs don't move around
           because of this, the modal has a fixed height (`variableHeight`). -->
      <div class="panels">
        <div
          class="fields"
          role="tabpanel"
          id="cam-panel-recording"
          aria-labelledby="cam-tab-recording"
          data-tab="recording"
          inert={tab !== 'recording'}
        >
          <label>
            {t.cameras.name}
            <input bind:value={editing.name} required />
          </label>

          <label class="check">
            <input type="checkbox" bind:checked={editing.enabled} />
            {t.cameras.recordThis}
          </label>

          <label>
            {t.cameras.audio}
            <select bind:value={editing.audio}>
              <option value="none">{t.cameras.audioNone}</option>
              <option value="flac" disabled={audioBlocked}>
                {t.cameras.audioFlac}
              </option>
              <option value="aac" disabled={audioBlocked}>
                {t.cameras.audioAac}
              </option>
            </select>
            {#if editing._probing}
              <small class="muted">{t.cameras.probing}</small>
            {:else if editing._probeError}
              <small class="muted">
                {t.cameras.probeFailed(editing._probeError)}
              </small>
            {:else if !editing._hasAudio}
              <small class="muted">
                {t.cameras.noAudioBefore}<code>#media=video</code>{t.cameras.noAudioAfter}
              </small>
            {:else if editing._audioCodecs.length}
              <small class="muted">
                {t.cameras.audioCodecs(editing._audioCodecs.join(', '))}
              </small>
            {/if}
          </label>

          <label>
            {t.cameras.quota}
            <!-- step=1 because on a native input the step is also the
                 validation ruler: with step=100 the browser rejected 20480 (20
                 GiB), which is exactly the kind of number you type for a quota.
                 The min comes from the API: without a response, the input has
                 no min and the server is the one that rejects. -->
            <input
              type="number"
              bind:value={editing.quotaMB}
              min={bounds?.quotaMB?.min}
              step="1"
              required
            />
            <!-- The field is in MB because that's how the quota is stored, but
                 whoever types 20480 wants to know that's 20 GB. -->
            <small class="muted">
              = {mbToBytes(editing.quotaMB)} ·
              {#if estimateDays(editing, editing.quotaMB)}
                {t.cameras.quotaEstimate(formatDays(estimateDays(editing, editing.quotaMB)))}
              {:else}
                {t.cameras.quotaNoEstimate}
              {/if}
            </small>
          </label>

          <label>
            {t.cameras.segment}
            <input
              type="number"
              bind:value={editing.segmentSeconds}
              min={bounds?.segmentSeconds?.min}
              max={bounds?.segmentSeconds?.max}
              step="10"
            />
            <small class="muted">{t.cameras.segmentHint}</small>
          </label>
        </div>

        <div
          class="fields"
          role="tabpanel"
          id="cam-panel-detection"
          aria-labelledby="cam-tab-detection"
          data-tab="detection"
          inert={tab !== 'detection'}
        >
          <label class="check">
            <input type="checkbox" bind:checked={editing.detect} />
            {t.cameras.markMotion}
          </label>

          {#if editing.detect}
            <label>
              {t.cameras.sensitivity}
              <select bind:value={editing.detectSensitivity}>
                {#each LEVELS as n, i (i)}
                  <option value={i + 1}>{i + 1} - {n.label}</option>
                {/each}
              </select>
              <!-- The cost is what the user really pays, and it's PER CAMERA:
                   with ten cameras at level 4 that's 500 inferences per hour,
                   not 50. -->
              <small class="muted">
                {t.cameras.perHour(level(editing.detectSensitivity)?.perHour ?? '')}
              </small>
            </label>

            <label>
              {t.cameras.method}
              <select bind:value={editing.detectMethod}>
                <option value="kleinberg-p">{t.cameras.methodStatistical}</option>
                <option value="periodic">{t.cameras.methodPeriodic}</option>
              </select>
              <small class="muted">
                {editing.detectMethod === 'periodic'
                  ? t.cameras.periodicHint
                  : t.cameras.statisticalHint}
              </small>
            </label>
          {/if}
        </div>

        <div
          class="fields"
          role="tabpanel"
          id="cam-panel-areas"
          aria-labelledby="cam-tab-areas"
          data-tab="areas"
          inert={tab !== 'areas'}
        >
          {#if !withDetection}
            {@const n = editing.areas?.length ?? 0}
            {@render noDetection(
              t.cameras.useAreas,
              t.cameras.areasNothing,
              n === 0 ? '' : t.cameras.areasKept(n),
            )}
          {:else}
            {@const areas = editing.areas ?? []}
            <p class="muted small explain-areas">
              {t.cameras.explainAreas}
            </p>
            {#if frame?.error}
              <p class="small areas-notice">{frame.error}</p>
            {/if}
            {#if areas.length}
              <div class="areas">
                {#each areas as a, i (a.id ?? `new-${i}`)}
                  <div class="area-item">
                    <AreaLabel cam={editing.id} area={a} width={96} bold background={cameraFrame} />
                    <button
                      type="button"
                      class="ghost small"
                      onclick={() => openArea(i)}
                      disabled={!frame || frame.fetching}>{t.cameras.edit}</button
                    >
                    <button type="button" class="ghost small danger" onclick={() => deleteArea(i)}>
                      {t.cameras.delete}
                    </button>
                  </div>
                {/each}
              </div>
            {/if}
            {#if !editing._new}
              <button
                type="button"
                class="ghost new-area"
                onclick={() => openArea(null)}
                disabled={!frame?.url || areas.length >= MAX_AREAS}
              >
                <Icon name="plus" size={16} stroke={2.4} />{t.cameras.newArea}
              </button>
              {#if areas.length >= MAX_AREAS}
                <small class="muted">{t.cameras.maxAreas(MAX_AREAS)}</small>
              {/if}
            {/if}
          {/if}
        </div>

        <div
          class="fields"
          role="tabpanel"
          id="cam-panel-alert"
          aria-labelledby="cam-tab-alert"
          data-tab="alert"
          inert={tab !== 'alert'}
        >
          {#if !withDetection}
            {@render noDetection(
              t.cameras.useAlert,
              t.cameras.alertNothing,
              editing.alert?.enabled ? t.cameras.alertKept : '',
            )}
          {:else if AlertTab}
            <AlertTab
              bind:alert={editing.alert}
              bind:where={alertWhere}
              bind:limitSchedules
              bind:schedules={alertSchedules}
              bind:error={alertError}
              areas={editing.areas ?? []}
              cam={editing.id}
              frame={cameraFrame}
              timezone={serverTimezone}
              byEmail={cameras.alertEmail}
            />
          {/if}
        </div>
      </div>

      {#if formError}<p class="small form-error" role="alert">{formError}</p>{/if}
      <div class="row">
        {#if editing._new}
          {#if tabIndex > 0}
            <button type="button" class="ghost step" onclick={() => void goTo(-1)}>
              <Icon name="chevronLeft" size={16} stroke={2.4} />{t.cameras.back}
            </button>
          {/if}
        {:else}
          <button
            type="button"
            class="danger"
            disabled={saving}
            onclick={() => {
              if (editing) openRemoval(editing);
              editing = null;
            }}>{t.cameras.remove}</button
          >
        {/if}
        <span class="spacer"></span>
        <button type="button" class="ghost" disabled={saving} onclick={() => (editing = null)}
          >{t.common.cancel}</button
        >
        {#if guided}
          <button class="primary step" type="submit">
            {t.cameras.next}<Icon name="chevronDir" size={16} stroke={2.4} />
          </button>
        {:else}
          <button class="primary" type="submit" disabled={saving}>
            {saving ? t.cameras.saving : t.cameras.save}
          </button>
        {/if}
      </div>
    </form>
  </Modal>

  {#if openedArea && AreaEditor}
    {@const areas = editing.areas ?? []}
    {@const i = openedArea.index}
    {@const current = i === null ? null : areas[i]}
    <AreaEditor
      camera={editing.name}
      title={current ? t.cameras.editArea : t.cameras.newAreaTitle}
      applyLabel={current ? t.cameras.save : t.cameras.createArea}
      background={frame?.url ? { kind: 'image', url: frame.url } : null}
      error={frame?.error ?? ''}
      initial={current ? { points: current.points, rule: current.rule ?? DEFAULT_RULE } : null}
      name={current?.name ?? ''}
      namesInUse={areas.filter((_, j) => j !== i).map((a) => a.name)}
      otherAreas={areas.filter((_, j) => j !== i).map((a) => ({ name: a.name, points: a.points }))}
      frame={frame
        ? {
            caption: frameCaption(frame.t),
            refreshing: frame.fetching,
            onrefresh: () => {
              if (editing) void fetchFrame(editing.id, false);
            },
          }
        : null}
      onapply={applyArea}
      ondelete={current && i !== null ? () => deleteArea(i) : null}
      onclose={() => (openedArea = null)}
    />
  {/if}

  {#if deletingArea !== null}
    {@const i = deletingArea}
    {@const area = editing.areas?.[i]}
    {@const inAlert = usedInAlert(area?.id)}
    {@const lastOne = inAlert && (editing.alert?.areas ?? []).length <= 1}
    <ConfirmDialog
      title={t.cameras.deleteAreaTitle(area?.name ?? '')}
      confirmLabel={lastOne ? t.cameras.deleteAndDisable : t.areaEditor.delete}
      danger
      onconfirm={() => {
        removeArea(i);
        deletingArea = null;
      }}
      oncancel={() => (deletingArea = null)}
    >
      {#if lastOne}
        {t.cameras.lastAreaBefore}<strong>{t.cameras.lastAreaStrong}</strong>{t.cameras
          .lastAreaAfter}
      {:else if inAlert}
        {t.cameras.areaInAlert}
      {:else}
        {t.cameras.areaLeaves}
      {/if}
    </ConfirmDialog>
  {/if}
{/if}

{#if removing}
  {@const size = sizeOf(removing)}
  <ConfirmDialog
    title={t.cameras.removeTitle(removing.name)}
    confirmLabel={deleteRecordings ? t.cameras.removeAndDelete(bytes(size)) : t.cameras.remove}
    danger
    onconfirm={confirmRemoval}
    oncancel={() => (removing = null)}
  >
    {t.cameras.removeLeaves}

    <!-- Unchecked by default: deleting hours of video can't be a side effect of
         clicking "remover". The button label follows the checkbox so the
         consequence is written on what you click. -->
    <label class="check delete">
      <input type="checkbox" bind:checked={deleteRecordings} />
      {t.cameras.alsoDelete(bytes(size))}
    </label>

    {#if !deleteRecordings}
      {t.cameras.keepFilesBefore}<strong>{t.cameras.orphans}</strong>{t.cameras.keepFilesAfter}
    {/if}
  </ConfirmDialog>
{/if}

{#if confirmingRestart}
  {@const activeCount = cameras.list.filter((c) => c.enabled).length}
  <ConfirmDialog
    title={t.cameras.restartTitle}
    confirmLabel={t.cameras.restart}
    onconfirm={restartGo2rtc}
    oncancel={() => (confirmingRestart = false)}
  >
    {t.cameras.rereadsBefore}<code>go2rtc.yaml</code>{t.cameras.rereadsAfter}
    {t.cameras.restartPause(activeCount)}
    {#each willStop as id (id)}
      <p class="will-stop">
        <code>{id}</code>{t.cameras.willStop}
      </p>
    {/each}
  </ConfirmDialog>
{/if}

{#if deleting}
  <ConfirmDialog
    title={t.cameras.deleteRecordingsTitle(deleting.name)}
    confirmLabel={deleting.bytes ? t.cameras.deleteSize(bytes(deleting.bytes)) : t.cameras.delete}
    danger
    onconfirm={confirmDeletion}
    oncancel={() => (deleting = null)}
  >
    {#if deleting.orphan}
      {t.cameras.orphanGoneBefore}<code>{deleting.id}</code>{t.cameras.orphanGoneAfter}
    {:else}
      {t.cameras.recordingsGone}
    {/if}
  </ConfirmDialog>
{/if}

<style>
  .page {
    display: grid;
    gap: 10px;
    padding: 10px;
    max-width: 900px;
    margin: 0 auto;
  }

  .list {
    display: grid;
    gap: 8px;
  }
  .cam {
    display: grid;
    gap: 8px;
  }
  .head {
    gap: 8px;
  }
  .actions {
    gap: 8px;
    margin-left: auto;
  }
  .chips {
    gap: 6px;
  }
  /* The chip starts out nowrap, and a long path has no room to wrap: without
     these two lines it overflows the card's width on phones. */
  .chip.storage {
    white-space: normal;
    overflow-wrap: anywhere;
  }
  /* Both talk about the same quota and so share the border; the color separates
     what is fact from what is calculation: "retido" already happened and stays
     in the normal text, "cabem" is a projection and goes in the accent tone,
     like every estimate on the screen. */
  .chip.retained,
  .chip.retain {
    border-color: color-mix(in srgb, var(--accent-fill) 40%, transparent);
  }
  .chip.retain {
    color: var(--accent);
  }
  .chip.warn {
    color: var(--warn);
  }
  /* The areas and alert blocks: the whole button leads to edit, on each one's
     tab. */
  .block {
    display: grid;
    gap: 8px;
    width: 100%;
    padding: 10px;
    text-align: left;
    background: var(--panel-2);
    font-weight: normal;
  }
  .block:hover {
    border-color: var(--accent);
  }
  .block-title {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--dim);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .block-title .ir {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    margin-left: auto;
    text-transform: none;
    letter-spacing: 0;
  }
  /* Two columns on phones: the ~160 px thumbnail is the floor at which the area
     is still readable. */
  .card-areas {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 8px;
  }
  .alert-rows {
    display: grid;
    gap: 4px;
    font-size: 14px;
  }
  .alert-rows .alert-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  .alert-rows .alert-row > :global(svg) {
    color: var(--dim);
  }
  .family {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 2px 9px;
    border: 1px solid var(--line);
    border-radius: 999px;
    font-size: 13px;
    font-weight: 600;
  }
  .err {
    color: var(--bad);
    margin: 0;
  }

  .warnbox {
    border-color: var(--warn-line);
    color: var(--warn);
  }
  .errbox {
    border-color: var(--bad-line);
    color: var(--bad);
  }
  .form-error {
    color: var(--bad);
  }

  h3 {
    margin: 0 0 4px;
    font-size: 15px;
  }

  /* The button sits next to the title, not in the list: it also applies when
     the list is empty, which is exactly when you suspect it. The negative
     margin gives back the height the 44px target adds to the row. */
  .help .title {
    justify-content: space-between;
    margin: -10px 0 0;
  }
  .help h3 {
    margin: 0;
  }
  /* No border at rest: with it, the button weighed more than the title beside
     it. The :hover border and the keyboard focus still apply. */
  .refresh {
    display: inline-flex;
    align-items: center;
    padding: 0 12px;
    color: var(--dim);
    border-color: transparent;
  }
  .refresh.spinning :global(svg) {
    animation: spin 0.8s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  /* The warning sits inside the card, between the title and the list: it's
     where you look after editing the file, and it's the list it explains. */
  .notice {
    display: grid;
    gap: 10px;
    margin: 0 0 12px;
    padding: 12px;
  }
  .notice p {
    margin: 0;
  }
  .notice ul {
    margin: 0;
    padding-left: 18px;
    color: var(--fg);
  }
  .notice li {
    margin: 2px 0;
  }
  .notice li .muted {
    font-size: 12px;
  }
  .notice .action {
    justify-content: flex-end;
  }
  button.warn {
    color: var(--warn);
    border-color: var(--warn-line);
    white-space: nowrap;
  }
  .restart {
    margin: 10px 0 0;
  }
  /* Link-like, because it's the exception exit; the touch target comes from the
     padding, since a 44px minimum height would push the line away from the
     text. */
  button.link {
    background: none;
    border: 0;
    min-height: 0;
    padding: 6px 2px;
    color: var(--accent);
    text-decoration: underline;
    font-size: inherit;
  }
  .will-stop {
    margin: 8px 0 0;
    color: var(--warn);
  }
  .help .streams-empty {
    margin: 0;
  }
  .help .explain {
    margin: 12px 0 0;
  }
  .help code {
    color: var(--fg);
  }

  .orphans {
    display: grid;
    gap: 8px;
  }
  .orphans p {
    margin: -4px 0 2px;
  }
  .orphan {
    gap: 10px;
    align-items: start;
  }
  .orphan .data {
    gap: 6px;
    flex: 1;
    min-width: 0;
  }
  .orphan code {
    color: var(--fg);
  }
  .orphan button {
    flex: none;
  }

  /* The checkbox inside ConfirmDialog: without the margin it hugs the paragraph
     above and stops looking like a separate choice. */
  label.check.delete {
    margin: 10px 0 6px;
    font-size: 14px;
  }

  /* Modal only provides the frame; the spacing between fields belongs to the form. */
  .fields {
    display: grid;
    gap: 14px;
    align-content: start;
  }
  .panels {
    display: grid;
  }
  .explain-areas,
  .areas-notice {
    margin: 0;
  }
  .no-detection {
    display: grid;
    gap: 10px;
    justify-items: start;
  }
  .no-detection p {
    margin: 0;
  }
  .areas-notice {
    color: var(--warn);
  }
  .areas {
    display: grid;
    gap: 8px;
  }
  .area-item {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  button.new-area {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    justify-self: start;
  }
  button.step {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
  .panels > * {
    grid-area: 1 / 1;
  }
  .panels > [inert] {
    visibility: hidden;
    height: 0;
    overflow: hidden;
  }

  label {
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
  small {
    font-size: 12px;
  }
</style>
