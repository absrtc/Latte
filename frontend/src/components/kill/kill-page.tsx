import { useState } from "react";
import { motion } from "motion/react";
import { LuBug, LuCrown } from "react-icons/lu";
import type { Options } from "../../lib/latte";
import { useSaveOptions, useSettings } from "../../lib/latte/settings";
import { surface } from "../core/button";
import Dialog from "../core/dialog";
import Help from "../core/help";
import Stepper from "../core/stepper";
import Switch from "../core/switch";
import warning from "../../assets/icons/warning.webp";

const stickers = import.meta.glob<string>("../../assets/kill/*.webp", { eager: true, import: "default" });
const sticker = (id: string) => stickers[`../../assets/kill/${id}.webp`];

type Mob = { id: string; name: string; where: string; every: string };

const bugs: Mob[] = [
  { id: "ladybugs", name: "Ladybugs", where: "Strawberry, Mushroom, Clover", every: "5m" },
  { id: "rhino_beetles", name: "Rhino Beetles", where: "Blue Flower, Clover, Bamboo, Pineapple", every: "5m" },
  { id: "spider", name: "Spider", where: "Spider", every: "30m" },
  { id: "mantis", name: "Mantis", where: "Pineapple, Pine Tree", every: "20m" },
  { id: "scorpions", name: "Scorpions", where: "Rose", every: "20m" },
  { id: "werewolf", name: "Werewolf", where: "Pumpkin", every: "1h" },
];

const bosses: Mob[] = [
  { id: "king_beetle", name: "King Beetle", where: "King Beetle's Lair", every: "24h" },
  { id: "tunnel_bear", name: "Tunnel Bear", where: "Tunnel", every: "48h" },
  { id: "stump_snail", name: "Stump Snail", where: "Stump", every: "96h" },
  { id: "commando_chick", name: "Commando Chick", where: "Commando", every: "30m" },
  { id: "coconut_crab", name: "Coconut Crab", where: "Coconut", every: "36h" },
  { id: "vicious_bee", name: "Vicious Bee", where: "At night", every: "night" },
];

export default function KillPage() {
  const settings = useSettings();
  const save = useSaveOptions();
  const [soon, setSoon] = useState(false);

  if (settings.isPending) return null;
  if (settings.error) return <p className="p-3 text-red-400">{String(settings.error)}</p>;
  const o = settings.data.options;
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });
  const kill = o.kill ?? {};

  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      <div className={`${surface} flex shrink-0 flex-row items-center gap-4 border-white/10 bg-white/[0.07] px-3 py-1.5`}>
        <span className="flex flex-row items-center gap-1.5">
          Loot after kills <Help text="Walk over the field after a kill to pick up what the bugs dropped." />
        </span>
        <Switch on={o.killLoot} onChange={(killLoot) => set({ killLoot })} />
        <span className="ml-auto flex flex-row items-center gap-1.5">
          Respawn reduction <Help text="Your Monster Respawn Time bonus from stickers, amulets and the like. Bug runs come back that much sooner." />
        </span>
        <div className="w-28">
          <Stepper editable value={o.respawnCut ?? 0} min={0} max={50} format={(v) => `${v}%`} onChange={(respawnCut) => set({ respawnCut })} />
        </div>
      </div>

      <Section title="Bug runs" icon={<LuBug />}>
        {bugs.map((b) => (
          <Tile key={b.id} mob={b} icon={<LuBug />} on={!!kill[b.id]} onChange={(on) => set({ kill: { ...kill, [b.id]: on } })} />
        ))}
      </Section>

      <Section title="Bosses" icon={<LuCrown />}>
        {bosses.map((b) => (
          <Tile key={b.id} mob={b} icon={<LuCrown />} on={false} disabled onChange={() => setSoon(true)} />
        ))}
      </Section>

      {save.error && <p className="text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
      <Dialog open={soon} icon={warning} title="Coming soon!" yes="Ok" onYes={() => setSoon(false)} onNo={() => setSoon(false)}>
        Bosses aren't in Latte yet. Bug runs work now; bosses and Vicious Bee are next.
      </Dialog>
    </div>
  );
}

function Section({ title, icon, children }: { title: string; icon: React.ReactNode; children: React.ReactNode }) {
  return (
    <section className="flex flex-col gap-1.5">
      <h3 className="flex flex-row items-center gap-1.5 px-1 text-sm text-white/50">
        {icon}
        {title}
      </h3>
      <div className="grid grid-cols-3 gap-1.5">{children}</div>
    </section>
  );
}

function Tile({
  mob,
  icon,
  on,
  onChange,
  disabled = false,
}: {
  mob: Mob;
  icon: React.ReactNode;
  on: boolean;
  onChange: (on: boolean) => void;
  disabled?: boolean;
}) {
  const art = sticker(mob.id);
  return (
    <motion.div
      whileTap={{ scale: 0.98 }}
      onClick={() => onChange(!on)}
      title={mob.where}
      className={`${surface} flex h-11 cursor-pointer flex-row items-center gap-2 px-2 ${
        on ? "border-red-400/40 bg-red-500/15" : "border-white/10 bg-white/[0.05] hover:bg-white/[0.09]"
      } ${disabled ? "opacity-45" : ""}`}
    >
      <span className="grid size-8 shrink-0 place-items-center text-lg text-white/60">
        {art ? <img src={art} alt="" className="size-8" draggable={false} /> : icon}
      </span>
      <span className="flex min-w-0 flex-1 flex-col leading-tight">
        <span className="truncate text-sm">{mob.name}</span>
        <span className="text-xs text-white/40">{mob.every === "night" ? "at night" : `every ${mob.every}`}</span>
      </span>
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
