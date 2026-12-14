import { useState } from "react";
import { motion } from "motion/react";
import { LuChartColumn, LuGift, LuLayoutDashboard, LuRotateCcw } from "react-icons/lu";
import type { Options } from "../../lib/latte";
import { useSaveOptions, useSettings } from "../../lib/latte/settings";
import { surface } from "../core/button";
import Help from "../core/help";
import Switch from "../core/switch";

const box = `${surface} flex flex-col gap-3 border-white/10 bg-white/[0.03] p-3`;

const panels = [
  { id: "status", label: "Status", icon: LuLayoutDashboard, help: "The field, pattern and bag or time left, with Start, Pause and Stop." },
  { id: "stats", label: "Stats", icon: LuChartColumn, help: "Honey per hour, honey made, trips and problems this session." },
  { id: "collect", label: "Collect", icon: LuGift, help: "Every collectable you turned on and when it's ready next. Taller, so the list fits." },
];

export default function OverlayOptions() {
  const settings = useSettings();
  const save = useSaveOptions();
  const [reset, setReset] = useState(false);
  if (!settings.data) return null;
  const o = settings.data.options;
  const on = o.overlayPanels ?? [];
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });

  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      <div className={box}>
        <div className="flex flex-row items-center gap-1.5">
          <span className="flex-1">Show the overlay</span>
          <Help text="Small windows that sit on top of the Roblox window, or the Remote Desktop window when the macro runs there. They hide when that window is minimised and never take focus from Roblox, so clicking them doesn't stop the macro." />
          <Switch on={o.overlay} onChange={(overlay) => set({ overlay })} />
        </div>
      </div>

      <div className={`${box} ${o.overlay ? "" : "pointer-events-none opacity-40"}`}>
        <span className="text-sm text-white/60">Windows</span>
        {panels.map(({ id, label, icon: Icon, help }) => (
          <div key={id} className="flex flex-row items-center gap-2">
            <Icon className="shrink-0 text-white/70" />
            <span className="flex-1">{label}</span>
            <Help text={help} />
            <Switch on={on.includes(id)} onChange={(v) => set({ overlayPanels: v ? [...on, id] : on.filter((p) => p !== id) })} />
          </div>
        ))}
        <div className="flex flex-row items-center justify-between border-t border-white/10 pt-3 text-sm text-white/60">
          Each window can be dragged on its own and remembers where you put it.
          <motion.button
            whileTap={{ scale: 0.96 }}
            onClick={() => {
              window.goResetOverlay?.();
              setReset(true);
              setTimeout(() => setReset(false), 2000);
            }}
            className={`${surface} flex h-8 shrink-0 cursor-pointer flex-row items-center gap-1.5 whitespace-nowrap border-white/10 bg-white/[0.07] px-2.5 text-sm text-white hover:bg-white/[0.12]`}
          >
            <LuRotateCcw /> {reset ? "Reset!" : "Reset positions"}
          </motion.button>
        </div>
      </div>
      {save.error && <p className="px-1 text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
    </div>
  );
}
