import { useState, type ReactNode } from "react";
import Dialog from "../core/dialog";
import warning from "../../assets/icons/warning.webp";
import { LuGift } from "react-icons/lu";
import snowflake from "../../assets/icons/snowflake.webp";
import { motion } from "motion/react";
import hourglass from "../../assets/loot/hourglass.webp";
import type { Options } from "../../lib/latte";
import { useSaveOptions, useSettings } from "../../lib/latte/settings";
import { surface } from "../core/button";
import Switch from "../core/switch";
import Tooltip from "../core/tooltip";

const stickers = import.meta.glob<string>("../../assets/loot/*.webp", { eager: true, import: "default" });
const sticker = (id: string) => stickers[`../../assets/loot/${id}.webp`];

type Item = { id: string; name: string; every: string };

const sections: { title: string; icon?: ReactNode; disabled?: boolean; items: Item[] }[] = [
  {
    title: "Dispensers",
    items: [
      { id: "honey_dispenser", name: "Honey", every: "1h" },
      { id: "treat_dispenser", name: "Treat", every: "1h" },
      { id: "blueberry_dispenser", name: "Blueberry", every: "4h" },
      { id: "strawberry_dispenser", name: "Strawberry", every: "4h" },
      { id: "coconut_dispenser", name: "Coconut", every: "4h" },
      { id: "royal_jelly_dispenser", name: "Royal Jelly", every: "22h" },
      { id: "glue_dispenser", name: "Glue", every: "22h" },
    ],
  },
  {
    title: "Passes & more",
    items: [
      { id: "ant_pass", name: "Ant Pass", every: "2h" },
      { id: "robo_pass", name: "Robo Pass", every: "22h" },
      { id: "honeystorm", name: "Honeystorm", every: "4h" },
    ],
  },
  {
    title: "Beesmas",
    disabled: true,
    icon: <img src={snowflake} alt="" className="size-4" draggable={false} />,
    items: [
      { id: "wreath", name: "Honey Wreath", every: "30m" },
      { id: "stockings", name: "Stockings", every: "1h" },
      { id: "feast", name: "Beesmas Feast", every: "1.5h" },
      { id: "gingerbread", name: "Gingerbread", every: "2h" },
      { id: "snow_machine", name: "Snow Machine", every: "2h" },
      { id: "rbp_delevel", name: "Robo De-level", every: "3h" },
      { id: "candles", name: "Candles", every: "4h" },
      { id: "samovar", name: "Samovar", every: "6h" },
      { id: "lid_art", name: "Lid Art", every: "8h" },
      { id: "gummy_beacon", name: "Gummy Beacon", every: "8h" },
    ],
  },
];

export default function LootPage() {
  const settings = useSettings();
  const save = useSaveOptions();
  const [locked, setLocked] = useState(false);

  if (settings.isPending) return null;
  if (settings.error) return <p className="p-3 text-red-400">{String(settings.error)}</p>;
  const o = settings.data.options;
  const { paths } = settings.data;
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });

  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      <div className={`${surface} flex shrink-0 flex-row items-center gap-3 border-white/10 bg-white/[0.07] px-3 py-1.5`}>
        <img src={hourglass} alt="" className="size-10" draggable={false} />
        <div className="flex flex-1 flex-col">
          <span>Wealth Clock</span>
          <span className="text-sm text-white/60">Once an hour, between trips, by your movement method</span>
        </div>
        <Switch on={o.wealthClock} onChange={(wealthClock) => set({ wealthClock })} />
      </div>

      {sections.map((sec) => (
        <section key={sec.title} className="flex flex-col gap-1.5">
          <h3 className="flex flex-row items-center gap-1.5 px-1 text-sm text-white/50">
            {sec.icon}
            {sec.title}
          </h3>
          <div className="grid grid-cols-3 gap-1.5">
            {sec.items.map((c) => (
              <Tile
                key={c.id}
                item={c}
                fallback={sec.icon ? <img src={snowflake} alt="" className="size-7" draggable={false} /> : <LuGift className="size-5 text-white/60" />}
                routed={paths.includes("to_" + c.id)}
                on={!sec.disabled && !!o.loot[c.id]}
                onChange={(on) => (sec.disabled ? setLocked(true) : set({ loot: { ...o.loot, [c.id]: on } }))}
                disabled={sec.disabled}
              />
            ))}
          </div>
        </section>
      ))}
      {save.error && <p className="text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
      <Dialog open={locked} icon={warning} title="This is disabled!" yes="Ok" onYes={() => setLocked(false)} onNo={() => setLocked(false)}>
        Beesmas isn't currently active as of now. Check back when Beesmas is in Bee Swarm Simulator!
      </Dialog>
    </div>
  );
}

function Tile({
  item,
  fallback,
  routed,
  on,
  onChange,
  disabled = false,
}: {
  item: Item;
  fallback: ReactNode;
  routed: boolean;
  on: boolean;
  onChange: (on: boolean) => void;
  disabled?: boolean;
}) {
  const art = sticker(item.id);
  return (
    <motion.div
      whileTap={{ scale: 0.98 }}
      onClick={() => onChange(!on)}
      className={`${surface} flex h-11 cursor-pointer flex-row items-center gap-2 px-2 ${
        on ? "border-sky-400/40 bg-sky-500/15" : "border-white/10 bg-white/[0.05] hover:bg-white/[0.09]"
      } ${disabled ? "opacity-45 grayscale-[60%]" : ""}`}
    >
      <span className="grid size-8 shrink-0 place-items-center">
        {art ? <img src={art} alt="" className="size-8" draggable={false} /> : fallback}
      </span>
      <span className="flex min-w-0 flex-1 flex-col leading-tight">
        <span className="truncate text-sm">{item.name}</span>
        <span className="text-xs text-white/40">every {item.every}</span>
      </span>
      {!routed && !disabled && (
        <Tooltip text={`No route yet: to_${item.id}`}>
          <span className="size-2 rounded-full bg-amber-400" />
        </Tooltip>
      )}
      <span
        onClickCapture={(e) => {
          if (!disabled) return;
          e.stopPropagation();
          onChange(true);
        }}
        onClick={(e) => e.stopPropagation()}
      >
        <Switch on={on} onChange={onChange} />
      </span>
    </motion.div>
  );
}
