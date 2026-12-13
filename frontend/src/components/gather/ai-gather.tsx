import { useState } from "react";
import { motion } from "motion/react";
import Dialog from "../core/dialog";
import warning from "../../assets/icons/warning.webp";
import { LuChevronRight } from "react-icons/lu";
import { tokenIcon, tokenOrder } from "../../lib/tokens";
import type { Field } from "../../lib/latte";
import { surface } from "../core/button";
import Help from "../core/help";
import Switch from "../core/switch";

export default function AIGather({ value, set, onTokens }: { value: Field; set: (patch: Partial<Field>) => void; onTokens: () => void }) {
  const order = tokenOrder(value.aiTokens);
  const [soon, setSoon] = useState(false);
  const on = !!value.aiGather;
  const toggles: [keyof Field, string, string][] = [
    ["aiPreciseMarks", "Target Precise Marks", "Walk onto Precise Marks as they appear."],
    ["aiKeepPrecision", "Keep Precision up", "Refresh Precision stacks before they run out."],
    ["aiBubbles", "Target bubbles", "Line up with bubbles so the Tide Popper pops them."],
    ["aiDupedTokens", "Collect duped tokens", "Grab tokens duplicated by Pop Star and similar."],
  ];

  return (
    <div className={`${surface} mt-2 flex flex-col gap-2 border-white/10 bg-white/[0.03] p-2`}>
      <div className="flex flex-row items-center gap-2 px-1">
        <span className="flex-1">AI Gather</span>
        <span className="rounded-full bg-amber-400/15 px-2 py-0.5 text-xs text-amber-300">Coming soon</span>
        <Help text="Latte's own model steers the gather towards tokens, marks and bubbles instead of running a pattern. Settings are saved now and used once it's ready." />
        <Switch on={on} onChange={(aiGather) => (aiGather ? setSoon(true) : set({ aiGather }))} />
      </div>
      <div className={`grid grid-cols-[1fr_14rem] gap-3 px-1 ${on ? "" : "pointer-events-none opacity-40"}`}>
        <div className="flex flex-col gap-1.5">
          {toggles.map(([key, label, help]) => (
            <div key={key} className="flex flex-row items-center gap-1.5">
              <span className="flex-1 text-white/80">{label}</span>
              <Help text={help} />
              <Switch on={!!value[key]} onChange={(v) => set({ [key]: v })} />
            </div>
          ))}
        </div>
        <div className="flex flex-col gap-1">
          <span className="flex flex-row items-center gap-1.5 text-white/80">
            Token priority <Help text="Which tokens AI Gather goes for first." />
          </span>
          <motion.button
            whileTap={{ scale: 0.98 }}
            onClick={onTokens}
            className={`${surface} flex h-10 cursor-pointer flex-row items-center gap-1 border-white/10 bg-white/[0.07] px-2 hover:bg-white/[0.12]`}
          >
            {order.slice(0, 6).map((t) => (
              <img key={t} src={tokenIcon(t)} alt="" className="size-6" draggable={false} />
            ))}
            <LuChevronRight className="ml-auto text-white/50" />
          </motion.button>
        </div>
      </div>
      <Dialog open={soon} icon={warning} title="Not implemented yet!" yes="Ok" onYes={() => setSoon(false)} onNo={() => setSoon(false)}>
        AI Gather isn't in Latte yet. It's being worked on, so check back soon!
      </Dialog>
    </div>
  );
}
