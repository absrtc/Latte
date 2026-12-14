import { useRef, useState, type ReactNode } from "react";
import { AnimatePresence, motion } from "motion/react";
import {
  LuArrowDown,
  LuArrowDownLeft,
  LuArrowDownRight,
  LuArrowLeft,
  LuArrowRight,
  LuArrowUp,
  LuArrowUpLeft,
  LuArrowUpRight,
  LuChevronDown,
  LuChevronLeft,
  LuChevronUp,
  LuCircle,
  LuInfinity,
  LuRotateCcw,
  LuRotateCw,
  LuTrash2,
  LuTriangleAlert,
} from "react-icons/lu";
import type { Field, Start } from "../../lib/latte";
import { fieldInfo, missingRoute, patternPresets } from "../../lib/fields";
import Button, { surface } from "../core/button";
import Help from "../core/help";
import Select from "../core/select";
import Stepper from "../core/stepper";
import RollingNumber from "../core/rolling-number";
import Tooltip from "../core/tooltip";
import FieldPicker from "./field-picker";
import AIGather from "./ai-gather";
import TokenPriority from "./token-priority";
import Switch from "../core/switch";
import Dialog from "../core/dialog";
import warning from "../../assets/icons/warning.webp";
import { useSettings } from "../../lib/latte/settings";

type Props = {
  value: Field;
  patterns: string[];
  paths: string[];
  onChange: (f: Field) => void;
  onRemove: () => void;
  onBack: () => void;
};

const box = `${surface} border-white/10 bg-white/[0.07]`;

const title = (id: string) => id.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());

export default function FieldPage({ value, patterns, paths, onChange, onRemove, onBack }: Props) {
  const [picking, setPicking] = useState(false);
  const lock = value.aiGather ? undefined : patternPresets[value.pattern];
  const shown = { ...value, ...lock };
  const [tokens, setTokens] = useState(false);
  const [noSupreme, setNoSupreme] = useState(false);
  const supreme = useSettings().data?.options.sprinkler === "supreme";
  const set = (patch: Partial<Field>) => onChange({ ...value, ...patch });
  const info = fieldInfo(value.field);
  const missing = missingRoute(value.field, paths);

  if (tokens) return <TokenPriority value={value.aiTokens} onChange={(aiTokens) => set({ aiTokens })} onBack={() => setTokens(false)} />;

  return (
    <motion.div
      className="h-full overflow-y-auto p-2"
      initial={{ opacity: 0, x: 16 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: 16 }}
      transition={{ duration: 0.15, ease: "easeOut" }}
    >
      <div className={`${surface} flex flex-col gap-3 border-white/10 bg-white/[0.03] p-2`}>
      <div className="flex flex-row items-center gap-1.5">
        <button
          onClick={onBack}
          className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-white/10 text-lg text-white/80 transition-colors hover:bg-white/10"
        >
          <LuChevronLeft />
        </button>
        <Minutes value={value.minutes} onChange={(minutes) => set({ minutes })} />
        <div className={`flex-1 ${value.aiGather ? "pointer-events-none opacity-40" : ""}`}>
          <Select
            className="w-full"
            value={value.aiGather ? "ai" : value.pattern}
            options={value.aiGather ? ["ai"] : patterns}
            labels={{ ...Object.fromEntries(patterns.map((p) => [p, title(p)])), ai: "AI Gather" }}
            onChange={(pattern) =>
              set({
                pattern,
                ...(patternPresets[value.pattern]?.shiftLock && !patternPresets[pattern]?.shiftLock ? { shiftLock: false } : {}),
                ...patternPresets[pattern],
              })
            }
          />
        </div>
        <button
          onClick={() => setPicking(true)}
          title="Change field"
          className={`${box} flex h-8 w-44 cursor-pointer flex-row items-center gap-2 px-2 transition-colors hover:bg-white/[0.12]`}
        >
          {missing && (
            <Tooltip text={missing}>
              <LuTriangleAlert className="text-amber-400" />
            </Tooltip>
          )}
          <span className="flex-1 truncate text-left">{info.name}</span>
          {info.stamp && <img src={info.stamp} alt="" className="size-6" draggable={false} />}
          <LuChevronDown className="text-white/50" />
        </button>
        <div className="w-40 shrink-0">
          <Button center onClick={onRemove}>
            <LuTrash2 /> Remove field
          </Button>
        </div>
      </div>

      <div className="grid grid-cols-[1fr_1fr_auto] gap-4 px-1">
        <div className="flex flex-col gap-2">
          <Backpack value={value.backpack} onChange={(backpack) => set({ backpack })} />
          <Label text="Invert" help="Mirror the pattern: F/B swaps forward and back, L/R swaps left and right." />
          <div className="grid grid-cols-2 gap-1.5">
            <Toggle on={value.invertFB} onClick={() => set({ invertFB: !value.invertFB })}>
              F/B
            </Toggle>
            <Toggle on={value.invertLR} onClick={() => set({ invertLR: !value.invertLR })}>
              L/R
            </Toggle>
          </div>
          <div className="grid grid-cols-[1fr_6.5rem] items-center gap-2">
            <Label text="Camera" help="Turn the camera this many steps before gathering, which turns the whole pattern. It turns back before going home." />
            <Locked on={!!lock}>
            <Stepper
              value={shown.rotate}
              min={-4}
              max={4}
              disabled={!!lock}
              onChange={(rotate) => set({ rotate })}
              format={(v) =>
                v === 0 ? (
                  "None"
                ) : (
                  <span className="flex flex-row items-center justify-center gap-1">
                    {v < 0 ? <LuRotateCcw /> : <LuRotateCw />} {Math.abs(v)}
                  </span>
                )
              }
            />
            </Locked>
          </div>
        </div>

        <div className="grid grid-cols-[1fr_6.5rem] content-start items-center gap-x-2 gap-y-1.5">
          <Label text="Length" help="How big the pattern is, in tiles. Zigzag and snake: how long each sweep is. Squares, spiral, diamond and star: how wide the whole shape is." />
          <Stepper value={value.length} min={1} max={30} onChange={(length) => set({ length })} />
          <Label text="Width" help="How many passes it makes. Zigzag and snake: how many sweeps. Squares and diamond: how many rings. Spiral: how many turns. Star: twice the laps." />
          <Stepper value={value.width} min={1} max={10} onChange={(width) => set({ width })} />
          <Label text="Distance" help="How far towards the start position to walk before gathering, 1-10, scaled to the field's size like Natro's distance. Walked back before going home." />
          <Locked on={!!lock}>
            <Stepper
              value={shown.distance}
              min={0}
              max={10}
              disabled={!!lock || shown.start === "center"}
              onChange={(distance) => set({ distance })}
            />
          </Locked>
          <Label text="Shift Lock" help="Turn on shift lock while gathering. Turn on Shift Lock Switch in Roblox's settings first, and leave it off before starting. Kettle needs it." />
          <div className="flex justify-end">
            <Tooltip text="This pattern requires Shift Lock" enabled={!!lock}>
              <Switch on={!!shown.shiftLock} locked={!!lock} onChange={(shiftLock) => set({ shiftLock })} />
            </Tooltip>
          </div>
          <Label text="Drift Check" help="After each pattern loop, finds your Supreme Saturator on screen and walks back to it if you've drifted, like Natro's Field Drift Compensation. Only works with the Supreme Saturator." />
          <div className="flex justify-end">
            <Tooltip text="This pattern requires Drift Check" enabled={!!lock}>
              <Switch
                on={!!shown.driftCheck && supreme}
                locked={!!lock}
                onChange={(driftCheck) => (driftCheck && !supreme ? setNoSupreme(true) : set({ driftCheck }))}
              />
            </Tooltip>
          </div>
        </div>

        <div className="flex flex-col gap-1.5">
          <Label text="Start" help="Where in the field to gather, from where the route into the field ends. Up is forward." />
          <Locked on={!!lock} block>
            <div className={lock ? "pointer-events-none opacity-50" : ""}>
              <StartPad value={shown.start} onChange={(start) => set({ start, distance: start !== "center" && !value.distance ? 5 : value.distance })} />
            </div>
          </Locked>
        </div>
      </div>

      </div>

      <AIGather value={value} set={set} onTokens={() => setTokens(true)} />

      <Dialog open={noSupreme} icon={warning} title="Needs the Supreme Saturator" yes="Ok" onYes={() => setNoSupreme(false)} onNo={() => setNoSupreme(false)}>
        Drift Check finds your Supreme Saturator on screen to walk back to it, so it only works with that sprinkler. Pick Supreme Saturator under Options, Game, Sprinkler first.
      </Dialog>

      <AnimatePresence>
        {picking && (
          <FieldPicker
            selected={value.field}
            paths={paths}
            onPick={(field) => {
              set({ field });
              setPicking(false);
            }}
            onClose={() => setPicking(false)}
          />
        )}
      </AnimatePresence>
    </motion.div>
  );
}

function Locked({ on, block = false, children }: { on: boolean; block?: boolean; children: ReactNode }) {
  return (
    <Tooltip text="This pattern requires this setting" enabled={on} className={block ? "flex" : "grid w-full"}>
      {children}
    </Tooltip>
  );
}

function Label({ text, help }: { text: string; help: string }) {
  return (
    <span className="flex flex-row items-center gap-1.5 text-white/80">
      {text} <Help text={help} />
    </span>
  );
}

function Toggle({ on, onClick, children }: { on: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button
      onClick={onClick}
      className={`${surface} h-8 cursor-pointer transition-colors ${
        on ? "border-sky-300/30 bg-sky-600" : "border-white/10 bg-white/[0.07] hover:bg-white/[0.12]"
      }`}
    >
      {children}
    </button>
  );
}

const swap = {
  initial: { opacity: 0, scale: 0.6 },
  animate: { opacity: 1, scale: 1 },
  exit: { opacity: 0, scale: 0.6 },
  transition: { duration: 0.15 },
};

function Minutes({ value, onChange }: { value: number; onChange: (v: number) => void }) {
  const forever = value === 0;
  const [lastTime, setLastTime] = useState(forever ? 20 : value);
  const setTime = (n: number) => {
    setLastTime(n);
    onChange(n);
  };
  const nudge = (by: number) => setTime(Math.min(999, Math.max(1, (value || lastTime) + by)));
  const arrow =
    "grid h-full w-5 cursor-pointer place-items-center text-white/60 transition-colors hover:text-white";

  return (
    <div
      className={`${box} flex h-8 w-40 shrink-0 flex-row items-center gap-1 pl-2 pr-0.5`}
      onWheel={(e) => !forever && nudge(e.deltaY < 0 ? 1 : -1)}
    >
      <AnimatePresence mode="popLayout" initial={false}>
      {forever ? (
        <motion.span key="inf" className="flex flex-1 justify-center" {...swap}>
          <LuInfinity className="text-2xl text-white/80" />
        </motion.span>
      ) : (
        <motion.span key="min" {...swap} className="flex h-full min-w-0 flex-1">
          <RollingNumber value={value} editable min={1} max={999} onChange={setTime} align="left" />
        </motion.span>
      )}
      </AnimatePresence>
      {!forever && (
        <>
          <span className="text-sm text-white/50">min</span>
          <span className="flex h-full flex-row">
            <motion.button whileTap={{ y: -1.5, scale: 0.8 }} className={arrow} onClick={() => nudge(1)}>
              <LuChevronUp />
            </motion.button>
            <motion.button whileTap={{ y: 1.5, scale: 0.8 }} className={arrow} onClick={() => nudge(-1)}>
              <LuChevronDown />
            </motion.button>
          </span>
        </>
      )}
      <Tooltip text={forever ? "Gathering here for good. Click to set a time." : "Stay here for good"}>
        <motion.button
          onClick={() => onChange(forever ? lastTime : 0)}
          whileTap={{ scale: 0.85 }}
          className={`grid h-6 w-8 cursor-pointer place-items-center rounded text-xl transition-colors duration-200 ${
            forever ? "bg-sky-600 text-white" : "text-white/60 hover:bg-white/10"
          }`}
        >
          <motion.span
            className="grid place-items-center"
            animate={{ rotate: forever ? 180 : 0 }}
            transition={{ type: "spring", stiffness: 400, damping: 22 }}
          >
            <LuInfinity />
          </motion.span>
        </motion.button>
      </Tooltip>
    </div>
  );
}

function Backpack({ value, onChange }: { value: number; onChange: (v: number) => void }) {
  const bar = useRef<HTMLDivElement>(null);
  const pick = (clientX: number) => {
    const r = bar.current!.getBoundingClientRect();
    const v = Math.round((((clientX - r.left) / r.width) * 100) / 5) * 5;
    onChange(Math.min(100, Math.max(10, v)));
  };

  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-row items-center justify-between">
        <Label text="Max Backpack" help="Head home once the bag is this full." />
        <span className="tabular-nums">{value}%</span>
      </div>
      <div
        ref={bar}
        className={`${box} relative h-5 cursor-pointer touch-none overflow-hidden`}
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId);
          pick(e.clientX);
        }}
        onPointerMove={(e) => e.buttons === 1 && pick(e.clientX)}
      >
        <motion.div
          className="absolute inset-y-0 left-0 bg-sky-600"
          initial={false}
          animate={{ width: `${value}%` }}
          transition={{ type: "spring", stiffness: 600, damping: 40 }}
        >
          <span className="absolute inset-y-0 right-0 w-0.5 bg-white" />
        </motion.div>
      </div>
    </div>
  );
}

const pad: [Start, ReactNode][] = [
  ["nw", <LuArrowUpLeft />],
  ["n", <LuArrowUp />],
  ["ne", <LuArrowUpRight />],
  ["w", <LuArrowLeft />],
  ["center", <LuCircle />],
  ["e", <LuArrowRight />],
  ["sw", <LuArrowDownLeft />],
  ["s", <LuArrowDown />],
  ["se", <LuArrowDownRight />],
];

function StartPad({ value, onChange }: { value: Start; onChange: (s: Start) => void }) {
  return (
    <div className="grid grid-cols-3 gap-1">
      {pad.map(([start, icon]) => (
        <button
          key={start}
          onClick={() => onChange(start)}
          className={`${surface} grid size-8 cursor-pointer place-items-center transition-colors ${
            start === value ? "border-sky-300/30 bg-sky-600" : "border-white/10 bg-white/[0.07] hover:bg-white/[0.12]"
          }`}
        >
          {icon}
        </button>
      ))}
    </div>
  );
}
