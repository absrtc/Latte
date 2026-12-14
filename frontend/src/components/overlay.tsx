import { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { AnimatePresence, motion } from "motion/react";
import { useQueryClient } from "@tanstack/react-query";
import { FaPause, FaPlay, FaStop } from "react-icons/fa";
import { LuChevronDown, LuExternalLink, LuInfinity, LuMonitor, LuTriangleAlert } from "react-icons/lu";
import { onLatte, overlayCollapse, overlayDrop, overlayMove, openLatte, type Stats } from "../lib/latte";
import { useControls } from "../lib/latte/controls";
import { useSettings } from "../lib/latte/settings";
import { useView } from "../lib/latte/store";
import { fieldInfo, fieldName } from "../lib/fields";
import { clock } from "./gather/field-card";
import Ring from "./core/ring";
import { short } from "./stats/stats-page";
import logo from "../assets/icons/latte.webp";
import honeyIcon from "../assets/tabs/collect.webp";
import snail from "../assets/icons/snail.webp";
import hourglass from "../assets/loot/hourglass.webp";

const lootIcons = import.meta.glob<string>("../assets/loot/*.webp", { eager: true, import: "default" });
const lootIcon = (id: string) => (id === "clock" ? hourglass : lootIcons[`../assets/loot/${id}.webp`]);
const img = (src: string) => <img src={src} alt="" className="size-4 shrink-0 object-contain" draggable={false} />;

export type Panel = "status" | "stats" | "collect";

const title = (id: string) => id.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());

function useNow(fast: boolean) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), fast ? 500 : 15000);
    return () => clearInterval(id);
  }, [fast]);
  return now;
}

const Collapse = createContext<{ collapsed: boolean; toggle: () => void }>({ collapsed: false, toggle: () => {} });

export default function Overlay({ panel }: { panel: Panel }) {
  const client = useQueryClient();
  const [collapsed, setCollapsed] = useState(false);
  useEffect(() => {
    const off = onLatte((e) => {
      if (e.kind === "overlaySettings") client.setQueryData(["settings"], e.settings);
      if (e.kind === "overlayCollapsed") setCollapsed(!!e.panels[panel]);
    });
    window.goOverlayReady?.();
    return off;
  }, [client, panel]);
  const toggle = () => {
    overlayCollapse(!collapsed);
    setCollapsed(!collapsed);
  };

  return (
    <Collapse.Provider value={{ collapsed, toggle }}>
      <Frame>
        {panel === "status" && <StatusPanel />}
        {panel === "stats" && <StatsPanel />}
        {panel === "collect" && <CollectPanel />}
      </Frame>
    </Collapse.Provider>
  );
}

function Body({ children }: { children: ReactNode }) {
  const { collapsed } = useContext(Collapse);
  return (
    <AnimatePresence initial={false}>
      {!collapsed && (
        <motion.div
          className="flex min-h-0 flex-1 flex-col gap-2"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.12 }}
        >
          {children}
        </motion.div>
      )}
    </AnimatePresence>
  );
}

function Frame({ children }: { children: ReactNode }) {
  const drag = useRef<{ x: number; y: number } | null>(null);
  return (
    <div
      className="flex h-full select-none flex-col gap-2 overflow-hidden border border-white/15 bg-zinc-800 p-2.5 text-white"
      onPointerDown={(e) => {
        if ((e.target as HTMLElement).closest("button")) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        drag.current = { x: e.screenX, y: e.screenY };
      }}
      onPointerMove={(e) => {
        const d = drag.current;
        if (!d) return;
        const dx = e.screenX - d.x;
        const dy = e.screenY - d.y;
        if (dx || dy) {
          drag.current = { x: e.screenX, y: e.screenY };
          overlayMove(dx, dy);
        }
      }}
      onPointerUp={() => {
        if (drag.current) overlayDrop();
        drag.current = null;
      }}
    >
      {children}
    </div>
  );
}

function Header({ text, open = false }: { text: string; open?: boolean }) {
  const { remote } = useView();
  return (
    <div className="flex flex-row items-center gap-2">
      <img src={logo} alt="" className="size-6" draggable={false} />
      <span className="min-w-0 flex-1 truncate text-sm">{text}</span>
      {remote && <LuMonitor className="shrink-0 text-sky-300" title="Remote Desktop" />}
      {open && (
        <IconButton title="Open Latte" onClick={() => openLatte()}>
          <LuExternalLink />
        </IconButton>
      )}
      <CollapseButton />
    </div>
  );
}

function StatusPanel() {
  const view = useView();
  const settings = useSettings();
  const controls = useControls();
  const running = view.state !== "Stopped";
  const ticking = view.state === "Running" && !!view.progress?.gathering;
  const now = useNow(ticking);

  const fields = settings.data?.fields ?? [];
  const field = fields[view.progress?.index ?? 0];
  const info = field ? fieldInfo(field.field) : null;
  const spent = view.progress ? view.progress.spent + (ticking ? Math.max(0, now - view.progressAt) / 1000 : 0) : 0;
  const total = (field?.minutes ?? 0) * 60;
  const bag = view.progress?.bag ?? -1;
  const ring = !running ? 0 : total > 0 ? spent / total : bag >= 0 ? bag : ticking ? "spin" : 0;
  const status = running ? (view.progress?.status ?? view.state) : "Ready";

  return (
    <>
      <Header text={status} open />
      <Body>
      <div className="flex min-h-0 flex-1 flex-row items-center gap-2.5 rounded-md bg-white/[0.06] px-2">
        <Ring value={ring} active={running} size={28} />
        {info?.stamp && <img src={info.stamp} alt="" className="size-7" draggable={false} />}
        <span className="flex min-w-0 flex-1 flex-col leading-tight">
          <span className="truncate text-sm">{info?.name ?? "No field"}</span>
          <span className="truncate text-xs text-white/50">{field ? title(field.pattern) : "Add one in Latte"}</span>
        </span>
        <span className="shrink-0 text-sm text-white/70">
          {total > 0 ? clock(running ? total - spent : total) : bag >= 0 && running ? `${Math.round(bag * 100)}%` : <LuInfinity />}
        </span>
      </div>
      <div className="grid grid-cols-2 gap-1.5">
        <button
          onClick={() => (running ? controls.togglePause.mutate() : controls.start.mutate())}
          className="flex h-7 cursor-pointer flex-row items-center justify-center gap-1.5 rounded-md border border-sky-300/30 bg-sky-600 text-sm transition-colors hover:bg-sky-500"
        >
          {view.state === "Running" ? <FaPause /> : <FaPlay />}
          {view.state === "Running" ? "Pause" : view.state === "Paused" ? "Resume" : "Start"}
        </button>
        <button
          disabled={!running}
          onClick={() => controls.stop.mutate()}
          className="flex h-7 cursor-pointer flex-row items-center justify-center gap-1.5 rounded-md border border-white/10 bg-white/[0.07] text-sm transition-colors hover:bg-white/[0.12] disabled:cursor-default disabled:opacity-40"
        >
          <FaStop /> Stop
        </button>
      </div>
      </Body>
    </>
  );
}

function hourly(s: Stats) {
  const h = (Date.parse(s.honeyAt) - Date.parse(s.honeyFrom)) / 3.6e6;
  return s.honeyStart > 0 && h >= 1 / 60 ? (s.honey - s.honeyStart) / h : 0;
}

function StatsPanel() {
  const { stats } = useView();
  const ph = stats ? hourly(stats) : 0;
  const problems = stats ? (stats.events ?? []).filter((e) => e.problem).length : 0;
  return (
    <>
      <Header text="Stats" />
      <Body>
      <div className="grid min-h-0 flex-1 grid-cols-2 gap-1.5">
        <Mini icon={img(honeyIcon)} label="Honey per hour" value={ph > 0 ? short(ph) : "—"} />
        <Mini icon={img(honeyIcon)} label="Honey made" value={stats && stats.honey > 0 ? short(stats.honey - stats.honeyStart) : "—"} />
        <Mini icon={img(snail)} label="Trips" value={stats ? `${stats.trips}${stats.failed ? ` (${stats.failed} failed)` : ""}` : "—"} />
        <Mini icon={<LuTriangleAlert className="shrink-0 text-amber-400" />} label="Problems" value={stats ? String(problems) : "—"} warn={problems > 0} />
      </div>
      </Body>
    </>
  );
}

function CollectPanel() {
  const { stats } = useView();
  const settings = useSettings();
  const now = useNow(false);
  const options = settings.data?.options;
  const due = stats?.due ?? {};
  const items: [string, number][] = [...(options?.wealthClock ? ["clock"] : []), ...Object.entries(options?.loot ?? {}).filter(([, on]) => on).map(([id]) => id)].map((id) => [
    id,
    Date.parse(due[id === "clock" ? "clock" : `loot_${id}`] ?? "") || 0,
  ]);
  items.sort((a, b) => a[1] - b[1]);
  return (
    <>
      <Header text="Collect" />
      <Body>
      <div className="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto rounded-md bg-white/[0.06] px-2 py-1.5">
        {items.length === 0 ? (
          <span className="m-auto text-center text-xs text-white/40">Nothing to collect is turned on.</span>
        ) : (
          items.map(([id, at]) => (
            <div key={id} className="flex flex-row items-center gap-2 py-0.5 text-sm">
              {lootIcon(id) ? img(lootIcon(id)) : <span className="size-4 shrink-0" />}
              <span className="flex-1 truncate text-white/80">{id === "clock" ? "Wealth Clock" : fieldName(id)}</span>
              <span className={at <= now ? "text-green-300" : "text-white/50"}>{at <= now ? "Ready" : `in ${until(at - now)}`}</span>
            </div>
          ))
        )}
      </div>
      </Body>
    </>
  );
}

function Mini({ icon, label, value, warn = false }: { icon: ReactNode; label: string; value: ReactNode; warn?: boolean }) {
  return (
    <div className="flex flex-col justify-center rounded-md bg-white/[0.06] px-2.5">
      <span className="flex flex-row items-center gap-1 truncate text-[11px] text-white/50">
        {icon} {label}
      </span>
      <span className={`truncate text-base ${warn ? "text-amber-300" : ""}`}>{value}</span>
    </div>
  );
}

function CollapseButton() {
  const { collapsed, toggle } = useContext(Collapse);
  return (
    <IconButton title={collapsed ? "Expand" : "Collapse"} onClick={toggle}>
      <motion.span className="grid place-items-center" animate={{ rotate: collapsed ? 0 : 180 }} transition={{ duration: 0.2 }}>
        <LuChevronDown />
      </motion.span>
    </IconButton>
  );
}

function IconButton({ title, onClick, children }: { title: string; onClick: () => void; children: ReactNode }) {
  return (
    <button
      title={title}
      onClick={onClick}
      className="grid size-6 shrink-0 cursor-pointer place-items-center rounded-md text-white/60 transition-colors hover:bg-white/10 hover:text-white"
    >
      {children}
    </button>
  );
}

function until(ms: number) {
  const m = Math.ceil(ms / 60000);
  return m >= 60 ? `${Math.floor(m / 60)}h ${m % 60}m` : `${m}m`;
}
