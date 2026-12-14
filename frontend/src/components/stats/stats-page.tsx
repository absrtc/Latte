import { useEffect, useState, type ReactNode } from "react";
import { LuTriangleAlert } from "react-icons/lu";
import { sessions, type SessionRecord, type Stats } from "../../lib/latte";
import { fields } from "../../lib/fields";
import { useView } from "../../lib/latte/store";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import Select from "../core/select";
import { surface } from "../core/button";
import { BarChart, LineChart, type Bar } from "./charts";
import balloon from "../../assets/icons/balloon.webp";

const box = `${surface} border-white/10 bg-white/[0.03]`;

export function short(v: number) {
  for (const [div, suffix] of [
    [1e15, "Qa"],
    [1e12, "T"],
    [1e9, "B"],
    [1e6, "M"],
    [1e3, "K"],
  ] as const)
    if (v >= div) return `${(v / div).toFixed(2)}${suffix}`;
  return String(Math.round(v));
}

function span(ms: number) {
  const m = Math.max(0, Math.floor(ms / 60000));
  return m >= 60 ? `${Math.floor(m / 60)}h ${m % 60}m` : `${m}m`;
}

export function perHour(s: Stats) {
  const h = (Date.parse(s.honeyAt) - Date.parse(s.honeyFrom)) / 3.6e6 - (s.paused ?? 0) / 3600;
  return s.honeyStart > 0 && h >= 1 / 60 ? (s.honey - s.honeyStart) / h : 0;
}

export default function StatsPage() {
  const view = useView();
  const running = view.state !== "Stopped";
  const client = useQueryClient();
  const past = useQuery({ queryKey: ["sessions"], queryFn: sessions });
  const [pick, setPick] = useState("current");
  useEffect(() => {
    if (!running) client.invalidateQueries({ queryKey: ["sessions"] });
  }, [running, client]);

  const list = [...(past.data ?? [])].reverse();
  const options = ["current", ...(list.length ? ["compare"] : []), ...list.map((_, i) => String(i))];
  const labels: Record<string, string> = { current: running ? "This session" : "Last session", compare: "Compare sessions" };
  list.forEach((s, i) => (labels[String(i)] = `${dateLabel(s.started)} · ${span(Date.parse(s.ended) - Date.parse(s.started) - (s.paused ?? 0) * 1000)}${s.remote ? " · Remote" : ""}`));
  const header = (
    <div className="flex flex-row items-center gap-2">
      <Select className="w-72" value={options.includes(pick) ? pick : "current"} options={options} labels={labels} onChange={setPick} />
      {past.data && <span className="text-xs text-white/40">{past.data.length} saved sessions</span>}
    </div>
  );

  if (pick === "compare" && list.length) return <Compare header={header} list={list} />;
  const chosen = pick !== "current" ? list[Number(pick)] : undefined;
  if (chosen) return <StatsView header={header} stats={chosen} running={false} remote={chosen.remote} ended={Date.parse(chosen.ended)} />;
  return <StatsView header={header} stats={view.stats} running={running} remote={view.remote} />;
}

function dateLabel(iso: string) {
  return new Date(iso).toLocaleString([], { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" });
}

function Compare({ header, list }: { header: ReactNode; list: SessionRecord[] }) {
  const active = (s: SessionRecord) => Math.max(0, Date.parse(s.ended) - Date.parse(s.started) - (s.paused ?? 0) * 1000);
  const withHoney = list.filter((s) => s.honey > 0 && perHour(s) > 0);
  const made = withHoney.reduce((n, s) => n + (s.honey - s.honeyStart), 0);
  const hours = withHoney.reduce((n, s) => n + (Date.parse(s.honeyAt) - Date.parse(s.honeyFrom)) / 3.6e6 - (s.paused ?? 0) / 3600, 0);
  const ran = list.reduce((n, s) => n + active(s), 0);
  const bars: Bar[] = [...withHoney]
    .slice(0, 20)
    .reverse()
    .map((s, i) => ({
      key: String(i) + s.started,
      value: perHour(s),
      label: new Date(s.started).toLocaleDateString([], { month: "numeric", day: "numeric" }),
      tip: `${short(perHour(s))}/hr on ${dateLabel(s.started)} (${span(active(s))})`,
    }));
  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      {header}
      <div className="grid grid-cols-4 gap-2">
        <Tile label="Average per hour" value={hours > 0 ? short(made / hours) : "—"} hint="only while running" />
        <Tile label="Honey made" value={made > 0 ? short(made) : "—"} />
        <Tile label="Time running" value={span(ran)} hint={`${list.length} sessions`} />
        <Tile label="Trips" value={String(list.reduce((n, s) => n + s.trips, 0))} hint={`${list.reduce((n, s) => n + s.failed, 0)} failed`} />
      </div>
      <Panel title="Honey per hour by session">
        {bars.length === 0 ? <Empty>No sessions with honey readings yet.</Empty> : <BarChart bars={bars} format={short} height={150} />}
      </Panel>
      <Panel title="Sessions">
        <div className="flex flex-col gap-1 text-sm">
          {list.map((s, i) => (
            <div key={i} className="flex flex-row items-center gap-3">
              <span className="w-40 text-white/70">{dateLabel(s.started)}</span>
              <span className="w-20 text-white/50">{span(active(s))}</span>
              <span className="w-24">{perHour(s) > 0 ? `${short(perHour(s))}/hr` : "—"}</span>
              <span className="flex-1 text-white/50">
                {s.trips} trips{s.failed ? `, ${s.failed} failed` : ""}
              </span>
              {s.remote && <span className="text-xs text-sky-300">Remote</span>}
            </div>
          ))}
        </div>
      </Panel>
    </div>
  );
}

function StatsView({ header, stats, running, remote, ended }: { header: ReactNode; stats: Stats | null; running: boolean; remote: boolean; ended?: number }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    if (!running) return;
    const id = setInterval(() => setNow(Date.now()), 10000);
    return () => clearInterval(id);
  }, [running]);

  if (!stats)
    return (
      <div className="flex h-full flex-col p-2">
        {header}
      <div className="grid flex-1 place-items-center p-6 text-center text-white/50">
        <span className="flex flex-col items-center gap-2">
          <img src={balloon} alt="" className="size-10 opacity-60" draggable={false} />
          Press Start and this session's honey, trips and problems show up here.
        </span>
      </div>
      </div>
    );

  const events = stats.events ?? [];
  const started = Date.parse(stats.started);
  const last = Math.max(Date.parse(stats.honeyAt) || 0, ...events.map((e) => Date.parse(e.at)));
  const until = running ? now : (ended ?? Math.max(last, started));
  const ran = until - started - (stats.paused ?? 0) * 1000;
  const ph = perHour(stats);
  const fieldTimes = Object.entries(stats.fields ?? {}).sort((a, b) => b[1] - a[1]);
  const problems = events.filter((e) => e.problem);
  const history = (stats.history ?? []).map((h) => ({ t: Date.parse(h.at), v: h.honey }));

  const step = ran > 12 * 3.6e6 ? 3.6e6 : ran > 3 * 3.6e6 ? 30 * 60000 : 15 * 60000;
  const count = Math.max(1, Math.ceil(ran / step));
  const made = new Array(count).fill(0);
  history.forEach((p, i) => {
    if (i === 0) return;
    const b = Math.min(count - 1, Math.max(0, Math.floor((p.t - started) / step)));
    made[b] += p.v - history[i - 1].v;
  });
  const fails = new Array(count).fill(0);
  problems.forEach((e) => {
    const b = Math.min(count - 1, Math.max(0, Math.floor((Date.parse(e.at) - started) / step)));
    fails[b]++;
  });
  const bucketLabel = (i: number) => clock(started + i * step);
  const rateBars: Bar[] = made.map((m, i) => ({
    key: String(i),
    value: (m * 3.6e6) / step,
    label: i % Math.ceil(count / 6) === 0 ? bucketLabel(i) : "",
    tip: `${short((m * 3.6e6) / step)}/hr from ${bucketLabel(i)} to ${bucketLabel(i + 1)}`,
  }));
  const fieldBars: Bar[] = fieldTimes.map(([name, secs]) => {
    const info = fields.find((f) => f.name === name);
    return {
      key: name,
      value: secs / 60,
      label: info?.stamp ? <img src={info.stamp} alt={name} className="size-5" draggable={false} /> : name,
      tip: `${name}: ${span(secs * 1000)}`,
    };
  });
  const problemBars: Bar[] = fails.map((n, i) => ({
    key: String(i),
    value: n,
    label: i % Math.ceil(count / 6) === 0 ? bucketLabel(i) : "",
    tip: `${n} problem${n === 1 ? "" : "s"} from ${bucketLabel(i)} to ${bucketLabel(i + 1)}`,
  }));

  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      {header}
      <div className="grid grid-cols-4 gap-2">
        <Tile label="Honey per hour" value={ph > 0 ? short(ph) : "—"} hint={ph > 0 ? undefined : "after the first convert"} />
        <Tile label="Honey made" value={stats.honey > 0 ? short(stats.honey - stats.honeyStart) : "—"} hint={stats.honey > 0 ? `${short(stats.honey)} total` : undefined} />
        <Tile label={running ? "Running for" : "Ran for"} value={span(ran)} hint={remote ? "Remote Desktop" : undefined} />
        <Tile
          label="Trips"
          value={String(stats.trips)}
          hint={`${stats.failed} failed${stats.rejoins ? `, ${stats.rejoins} rejoin${stats.rejoins === 1 ? "" : "s"}` : ""}`}
          warn={stats.failed > 0}
        />
      </div>

      <Panel title="Honey">
        {history.length < 2 ? (
          <Empty>The graph starts after the first convert.</Empty>
        ) : (
          <LineChart points={history} format={short} time={clock} height={130} />
        )}
      </Panel>

      <div className="grid grid-cols-2 gap-2">
        <Panel title="Honey per hour">
          {history.length < 2 ? <Empty>Needs two converts.</Empty> : <BarChart bars={rateBars} format={short} height={120} />}
        </Panel>
        <Panel title="Gathering time (minutes)">
          {fieldBars.length === 0 ? <Empty>Nothing gathered yet.</Empty> : <BarChart bars={fieldBars} format={(v) => String(Math.round(v))} height={120} />}
        </Panel>
      </div>

      <Panel title="Problems">
        {problems.length === 0 ? (
          <Empty>None so far.</Empty>
        ) : (
          <div className="flex flex-col gap-2">
            <BarChart bars={problemBars} format={(v) => String(Math.round(v))} height={90} color="#f59e0b" />
            {[...problems].reverse().map((e, i) => (
              <div key={i} className="flex flex-row items-start gap-2 text-sm">
                <LuTriangleAlert className="mt-0.5 shrink-0 text-amber-400" />
                <span className="flex-1 text-white/80">{e.text}</span>
                <span className="shrink-0 text-white/40">{clock(Date.parse(e.at))}</span>
              </div>
            ))}
          </div>
        )}
      </Panel>
    </div>
  );
}

function clock(t: number) {
  return new Date(t).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
}

function Empty({ children }: { children: ReactNode }) {
  return <span className="py-6 text-center text-sm text-white/40">{children}</span>;
}

function Tile({ label, value, hint, warn = false }: { label: string; value: string; hint?: string; warn?: boolean }) {
  return (
    <div className={`${box} flex flex-col px-3 py-2`}>
      <span className="text-xs text-white/50">{label}</span>
      <span className="text-xl">{value}</span>
      <span className={`h-4 truncate text-xs ${warn ? "text-amber-300" : "text-white/40"}`}>{hint}</span>
    </div>
  );
}

function Panel({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className={`${box} flex shrink-0 flex-col gap-2 p-3`}>
      <span className="text-sm text-white/70">{title}</span>
      {children}
    </div>
  );
}
