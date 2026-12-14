import { useState, type ReactNode } from "react";
import { AnimatePresence, motion } from "motion/react";
import { FaPause, FaPlay, FaStop } from "react-icons/fa";
import { LuChartColumn, LuFlower, LuGift, LuMonitor, LuSettings, LuSprout, LuSwords } from "react-icons/lu";
import { useView } from "../lib/latte/store";
import { useControls } from "../lib/latte/controls";
import Button, { surface } from "./core/button";
import FieldList from "./gather/field-list";
import TitleBar from "./title-bar";
import check from "../assets/icons/check.webp";
import Tooltip from "./core/tooltip";
import OptionsPage from "./options/options-page";
import LootPage from "./loot/loot-page";
import KillPage from "./kill/kill-page";
import StatsPage from "./stats/stats-page";

import "../styles/main.css";

const notStarted = "You cannot use this until the macro has started!";

const tabs: { name: string; icon: ReactNode }[] = [
  { name: "Gather", icon: <LuSprout /> },
  { name: "Collect", icon: <LuGift /> },
  { name: "Kill", icon: <LuSwords /> },
  { name: "Planters", icon: <LuFlower /> },
  { name: "Stats", icon: <LuChartColumn /> },
  { name: "Options", icon: <LuSettings /> },
];

export default function App() {
  const { state, progress, remote } = useView();
  const controls = useControls();
  const [tab, setTab] = useState("Gather");

  const stopped = state === "Stopped";
  const running = state === "Running";
  const starting = controls.start.isPending;
  const status = starting ? "Starting" : stopped ? "Ready" : running ? (progress?.status ?? "Running") : state;

  return (
    <div className="flex h-full flex-col overflow-hidden border border-white/10 bg-zinc-800 text-white">
      <TitleBar>
        {tabs.map((t) => (
          <button
            key={t.name}
            onClick={() => setTab(t.name)}
            className={`relative flex cursor-pointer flex-row items-center gap-2 px-3 py-1 transition-colors ${
              tab === t.name ? "text-white" : "text-white/60 hover:text-white"
            }`}
          >
            {tab === t.name && (
              <motion.span
                layoutId="tab"
                className="absolute inset-0 rounded-md border border-white/10 bg-white/[0.07] shadow-[inset_0_1px_0_rgba(255,255,255,0.07)]"
                transition={{ type: "spring", stiffness: 500, damping: 38 }}
              />
            )}
            <span className="relative flex flex-row items-center gap-2">
              {t.icon} {t.name}
            </span>
          </button>
        ))}
      </TitleBar>

      <div className="relative min-h-0 flex-1 overflow-hidden">
        <AnimatePresence mode="wait" initial={false}>
          <motion.div
            key={tab}
            className="h-full"
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -8 }}
            transition={{ duration: 0.15, ease: "easeOut" }}
          >
            {
              {
                Gather: <FieldList />,
                Collect: <LootPage />,
                Kill: <KillPage />,
                Planters: <div className="h-full" />,
                Stats: <StatsPage />,
                Options: <OptionsPage />,
              }[tab]
            }
          </motion.div>
        </AnimatePresence>
      </div>

      <div className="flex flex-col gap-1.5 border-t border-white/10 p-2">
        <div className={`${surface} flex flex-row items-center justify-between border-white/10 bg-white/[0.07] px-3 py-1`}>
          <span className="flex flex-row items-center gap-2">
            Macro Status
            <AnimatePresence initial={false}>
              {remote && (
                <motion.span
                  className="flex"
                  initial={{ opacity: 0, scale: 0.8 }}
                  animate={{ opacity: 1, scale: 1 }}
                  exit={{ opacity: 0, scale: 0.8 }}
                  transition={{ duration: 0.15 }}
                >
                  <Tooltip text="Remote Desktop">
                    <span className="grid place-items-center text-sky-300">
                      <LuMonitor />
                    </span>
                  </Tooltip>
                </motion.span>
              )}
            </AnimatePresence>
          </span>
          <span className="flex flex-row items-center gap-1.5">
            <AnimatePresence initial={false}>
              {status === "Gathering Complete" && (
                <motion.img
                  src={check}
                  alt=""
                  draggable={false}
                  className="-my-1 size-6"
                  initial={{ scale: 0, rotate: -30 }}
                  animate={{ scale: 1, rotate: 0 }}
                  exit={{ scale: 0 }}
                  transition={{ type: "spring", stiffness: 500, damping: 18 }}
                />
              )}
            </AnimatePresence>
            {status}
          </span>
        </div>
        <div className="grid grid-cols-2 gap-1.5">
          <Button
            variant={running ? "normal" : "primary"}
            onClick={() => (stopped ? controls.start.mutate() : controls.togglePause.mutate())}
            disabled={starting}
            hotkey="F1"
          >
            {running ? <><FaPause /> Pause</> : <><FaPlay /> {starting ? "Starting" : "Start"}</>}
          </Button>
          <Button onClick={() => controls.stop.mutate()} disabled={stopped} disabledReason={notStarted} hotkey="F2">
            <FaStop /> Stop
          </Button>
        </div>
      </div>
    </div>
  );
}

