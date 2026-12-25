// What the recording machine is going through, for the "Este servidor" card on
// Diagnostics. The numbers come from GET /api/health/server; here they become
// the same { title, items } groups as the browser card, with `alert` flagging
// the value that, by itself, is already a probable explanation for a defect.
//
// The alert limits are deliberately wide: the target is small hardware, which
// works near the ceiling day to day, and a red card for nothing teaches people
// to ignore red.

import {
  alertNotifier,
  type LogLine,
  type AlertNotifier,
  type ServerProcess,
  type PressureResource,
  type Server,
} from './api.ts';
import { bytes, duration, timezoneClock } from './format.ts';
import { language, t } from './i18n/language.ts';
import { serverError } from './server-text.ts';
import type { CardGroup, CardItem } from './browser.ts';

// Above this most ARM SoCs start throttling the frequency to cool down, and the
// Orange Pi Zero 3 gets there without a heatsink.
const HIGH_TEMPERATURE = 80;

// PSI, 60s average, as % of the time stalled waiting for the resource. Memory
// is the most sensitive: 10% is already the kernel reclaiming pages instead of
// working.
const HIGH_PRESSURE: Readonly<Record<PressureResource, number>> = { cpu: 50, memory: 10, io: 25 };

// A 4 KB fsync above this means a disk in trouble.
const SLOW_WRITE_MS = 1000;

// Fraction of the ceiling - container memory, open files - from which the
// process is one scare away from hitting it.
const NEAR_CEILING = 0.9;

function num(v: number, decimals = 0) {
  return v.toLocaleString(language, {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  });
}

function machine(m: Server['machine']) {
  const items: CardItem[] = [];
  if (m.board) items.push({ label: t.serverInfo.board, value: m.board });
  if (m.processor) items.push({ label: t.serverInfo.processor, value: m.processor });
  if (m.kernel) items.push({ label: t.serverInfo.kernel, value: m.kernel });
  // The container's ceiling goes along with the cores, and not on a separate
  // line: it is what says how many dwnvr actually sees.
  const allowed = m.allowedCores
    ? t.serverInfo.allowedCores(num(m.allowedCores, m.allowedCores % 1 ? 1 : 0))
    : '';
  items.push({ label: t.serverInfo.cores, value: `${m.cores}${allowed}` });
  if (m.load) {
    // Load above the number of cores is a queue: there are processes waiting
    // for CPU.
    items.push({
      label: t.serverInfo.load,
      value: m.load.map((c) => num(c, 2)).join(' · '),
      alert: (m.load[0] ?? 0) > m.cores,
    });
  }
  const sensors = m.sensors ?? [];
  for (const s of sensors) {
    items.push({
      label: sensors.length > 1 ? t.serverInfo.temperatureOf(s.name) : t.serverInfo.temperature,
      value: `${num(s.celsius, 1)} °C`,
      alert: s.celsius >= HIGH_TEMPERATURE,
    });
  }
  if (m.mhz) {
    const mhz = m.mhzMax ? t.serverInfo.of(num(m.mhz), num(m.mhzMax)) : num(m.mhz);
    items.push({ label: t.serverInfo.cpuFrequency, value: `${mhz} MHz` });
  }
  if (m.governor) items.push({ label: t.serverInfo.governor, value: m.governor });
  return items;
}

// processInfo is dwnvr seen by itself. `previous` is the earlier reading, from
// which the current CPU comes; without it, the average since dwnvr booted
// applies.
function processInfo(
  p: ServerProcess,
  cores: number,
  limitBytes: number | undefined,
  previous: ServerProcess | undefined,
) {
  const items: CardItem[] = [];
  if (p.cpuMs != null && p.aliveMs > 0) {
    // A reading from before dwnvr's last boot is no good: the CPU time
    // restarted from zero.
    const a =
      previous?.cpuMs != null && p.aliveMs > previous.aliveMs && p.cpuMs >= previous.cpuMs
        ? { cpuMs: previous.cpuMs, aliveMs: previous.aliveMs }
        : null;
    const used = a ? (p.cpuMs - a.cpuMs) / (p.aliveMs - a.aliveMs) : p.cpuMs / p.aliveMs;
    const when = a
      ? t.serverInfo.cpuLast(duration(p.aliveMs - a.aliveMs))
      : t.serverInfo.cpuAverage;
    // As a fraction of the whole machine, and not of one core, to compare
    // directly with the load and the pressure beside it.
    items.push({
      label: t.serverInfo.cpu,
      value: t.serverInfo.cpuUsage(num((used / cores) * 100, 1), when),
    });
  }
  if (p.memoryBytes) {
    items.push({
      label: t.serverInfo.processMemory,
      value: limitBytes
        ? t.serverInfo.ofLimit(bytes(p.memoryBytes), bytes(limitBytes))
        : bytes(p.memoryBytes),
      alert: !!limitBytes && p.memoryBytes >= limitBytes * NEAR_CEILING,
    });
  }
  items.push({ label: t.serverInfo.goroutines, value: num(p.goroutines) });
  if (p.openFiles) {
    const l = p.fileLimit;
    items.push({
      label: t.serverInfo.openFiles,
      value: l ? t.serverInfo.of(num(p.openFiles), num(l)) : num(p.openFiles),
      alert: !!l && p.openFiles >= l * NEAR_CEILING,
    });
  }
  if (p.uid != null)
    items.push({ label: t.serverInfo.userAndGroup, value: `${p.uid}:${p.gid ?? '?'}` });
  items.push({
    label: t.serverInfo.binary,
    value: `Go ${p.go.replace(/^go/, '')} · ${p.architecture}`,
  });
  return items;
}

// The container limit goes on the process's memory line, which is what hits it;
// here it only appears if that line is missing.
function memory(m: NonNullable<Server['memory']>, processLimit: boolean) {
  const free = m.totalBytes ? m.availableBytes / m.totalBytes : 1;
  const items: CardItem[] = [
    {
      label: t.serverInfo.availableMemory,
      value: t.serverInfo.of(bytes(m.availableBytes), bytes(m.totalBytes)),
      alert: free < 0.1,
    },
  ];
  if (m.swapTotalBytes) {
    // Swap used by itself is not a problem - the kernel sends there what nobody
    // uses. Half full is what is already really missing memory.
    items.push({
      label: t.serverInfo.swapUsed,
      value: t.serverInfo.of(bytes(m.swapUsedBytes), bytes(m.swapTotalBytes)),
      alert: m.swapUsedBytes > m.swapTotalBytes / 2,
    });
  } else {
    items.push({ label: t.serverInfo.swap, value: t.serverInfo.noSwap });
  }
  if (m.limitBytes && !processLimit)
    items.push({ label: t.serverInfo.containerLimit, value: bytes(m.limitBytes) });
  if (m.oomKills != null) {
    items.push({
      label: t.serverInfo.oomKills,
      value: t.serverInfo.oomKillsSinceBoot(m.oomKills),
      alert: m.oomKills > 0,
    });
  }
  return items;
}

const RESOURCES: readonly PressureResource[] = ['cpu', 'memory', 'io'];

function pressure(p: NonNullable<Server['pressure']>): CardItem[] {
  return RESOURCES.flatMap((k) => {
    const some = p[k]?.some;
    if (!some) return [];
    return [
      {
        label: t.serverInfo.waiting[k],
        value: t.serverInfo.ofTheTime(num(some.avg60, 1)),
        alert: some.avg60 >= HIGH_PRESSURE[k],
      },
    ];
  });
}

function storage(s: Server['storage']) {
  const items: CardItem[] = [{ label: t.serverInfo.path, value: s.path }];
  if (s.type) items.push({ label: t.serverInfo.fileSystem, value: s.type });
  if (s.origin) items.push({ label: t.serverInfo.device, value: s.origin });
  if (s.options) {
    items.push({
      label: t.serverInfo.mountedAs,
      value: s.readOnly ? t.serverInfo.readOnly : t.serverInfo.readWrite,
      alert: s.readOnly,
    });
  }
  const e = s.write;
  items.push({
    label: t.serverInfo.writeTest,
    value: e.ok ? t.serverInfo.writeOk(num(e.ms)) : (serverError(e) ?? t.serverInfo.writeFailed),
    alert: !e.ok || e.ms >= SLOW_WRITE_MS,
  });
  return items;
}

function go2rtc(g: Server['go2rtc']) {
  const items: CardItem[] = [
    {
      label: t.serverInfo.responds,
      value: g.ok
        ? t.serverInfo.respondsIn(num(g.ms))
        : t.serverInfo.noResponse(serverError(g) ?? '?'),
      alert: !g.ok,
    },
  ];
  if (g.version) items.push({ label: t.serverInfo.version, value: g.version });
  if (g.url) items.push({ label: t.serverInfo.address, value: g.url });
  return items;
}

function detector(d: NonNullable<Server['detector']>) {
  const items: CardItem[] = [
    {
      label: t.serverInfo.responds,
      value: d.ok
        ? t.serverInfo.respondsIn(num(d.ms))
        : t.serverInfo.noResponse(serverError(d) ?? '?'),
      alert: !d.ok,
    },
  ];
  if (d.model)
    items.push({
      label: t.serverInfo.model,
      value: d.inputSize ? t.serverInfo.modelInput(d.model, d.inputSize) : d.model,
    });
  if (d.threads) items.push({ label: t.serverInfo.threads, value: String(d.threads) });
  items.push({ label: t.serverInfo.address, value: d.url });
  return items;
}

// security names the `security` of the smtp section; a value the screen doesn't
// know shows as it came.
function security(s: string | undefined) {
  if (s === 'starttls') return 'STARTTLS';
  if (s === 'tls') return t.serverInfo.directTls;
  if (s === 'none') return t.serverInfo.noTls;
  return s ?? '?';
}

// smtp is the smtp section as it ended up in effect; if rejected, only the
// reason. The real check is the test email, right below in the card.
function smtp(s: NonNullable<Server['smtp']>): CardItem[] {
  const problem = serverError(s);
  if (problem)
    return [{ label: t.serverInfo.status, value: t.serverInfo.emailOff(problem), alert: true }];
  return [
    { label: t.serverInfo.server, value: `${s.host ?? '?'}:${s.port ?? '?'}` },
    { label: t.serverInfo.security, value: security(s.security) },
    { label: t.serverInfo.sender, value: s.from ?? '?' },
  ];
}

// middle is the deliveries of an alert notifier since dwnvr booted. The last
// one goes on the server's clock, like the card's "Coletado em".
function middle(m: AlertNotifier, offsetSeconds: number): CardItem[] {
  const ms = m.last ? Date.parse(m.last) : NaN;
  const at = isNaN(ms) ? '' : timezoneClock(ms, offsetSeconds);
  const problem = serverError(m);
  return [
    { label: t.serverInfo.sent, value: num(m.sent) },
    { label: t.serverInfo.failures, value: num(m.failures) },
    !at
      ? { label: t.serverInfo.lastSend, value: t.serverInfo.noneYet }
      : problem
        ? { label: t.serverInfo.lastSend, value: t.serverInfo.sendFailed(at, problem), alert: true }
        : { label: t.serverInfo.lastSend, value: t.serverInfo.sendOk(at) },
  ];
}

// groups builds the card. A group with no source - kernel without PSI, server
// outside Linux, installation without an object detector - disappears instead
// of showing up empty. `previous` is the earlier reading, for the process CPU.
export function groups(info: Server, previous: Server | null): CardGroup[] {
  const limit = info.memory?.limitBytes;
  const out: CardGroup[] = [{ title: t.serverInfo.machine, items: machine(info.machine) }];
  // A server older than this field doesn't send the process.
  if (info.process) {
    out.push({
      title: t.serverInfo.process,
      items: processInfo(info.process, info.machine.cores, limit, previous?.process),
    });
  }
  if (info.memory) {
    out.push({
      title: t.serverInfo.memory,
      items: memory(info.memory, !!info.process?.memoryBytes),
    });
  }
  if (info.pressure) {
    const items = pressure(info.pressure);
    if (items.length) out.push({ title: t.serverInfo.pressure, items });
  }
  out.push({ title: t.serverInfo.storage, items: storage(info.storage) });
  out.push({ title: 'go2rtc', items: go2rtc(info.go2rtc) });
  if (info.detector) out.push({ title: t.serverInfo.detector, items: detector(info.detector) });
  if (info.smtp) out.push({ title: t.serverInfo.email, items: smtp(info.smtp) });
  // One group per notifier: the server's email, above, is not the alert
  // notifier.
  for (const m of info.alerts ?? []) {
    out.push({
      title: t.serverInfo.alerts(alertNotifier(m.name)),
      items: middle(m, info.collectedAt?.offsetSeconds ?? 0),
    });
  }
  return out;
}

// collectedAt says when the server took the reading, on ITS clock and timezone,
// like the "horário do servidor" in the top strip: converted to the reader's
// timezone, it would hide a server with the wrong timezone. A server older than
// this field sends nothing.
//
// The spaces inside the date and the timezone are non-breaking: when it doesn't
// fit on one line, on the phone, the break falls between the time and the
// timezone, and not in the middle of one.
export function collectedAt(c: Server['collectedAt']) {
  if (!c) return '';
  const readAt = Date.parse(c.at);
  if (isNaN(readAt)) return '';
  const wholeNumber = (s: string) => s.replaceAll(' ', ' ');
  return `${wholeNumber(t.serverInfo.collectedAt(timezoneClock(readAt, c.offsetSeconds)))} ${wholeNumber(c.zone ?? c.abbreviation)}`;
}

// logLine formats like docker logs would show, with the reader's local time.
export function logLine(l: LogLine) {
  const hour = new Date(l.at).toLocaleString(language, {
    dateStyle: 'short',
    timeStyle: 'medium',
    hourCycle: 'h23',
  });
  return `${hour} ${l.level} ${l.text}`;
}
