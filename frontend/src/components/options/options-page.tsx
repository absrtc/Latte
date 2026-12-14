import { useEffect, useRef, useState, type ReactNode } from "react";
import cannon from "../../assets/icons/cannon.webp";
import snail from "../../assets/icons/snail.webp";
import hive from "../../assets/icons/hive.webp";
import cloud from "../../assets/icons/cloud.webp";
import balloon from "../../assets/icons/balloon.webp";
import atom from "../../assets/icons/atom.webp";
import warning from "../../assets/icons/warning.webp";
import Dialog from "../core/dialog";
import { AnimatePresence, motion } from "motion/react";
import { onLatte, type Balloon, type Options, type Sprinkler } from "../../lib/latte";
import Switch from "../core/switch";
import TextInput from "../core/text-input";
import HotbarSection from "./hotbar-section";
import { useReloadSettings, useSaveOptions, useSettings } from "../../lib/latte/settings";
import { LuBell, LuGamepad2, LuLayers, LuMonitor, LuRefreshCw, LuScrollText } from "react-icons/lu";
import RemoteDesktop from "./remote-desktop";
import Reports from "./reports";
import Log from "../log";
import OverlayOptions from "./overlay-options";
import { useMacro } from "../../lib/latte/store";
import { surface } from "../core/button";
import Help from "../core/help";
import Select from "../core/select";
import Stepper from "../core/stepper";
import Choices from "../core/choices";

const sprinklers: Record<Sprinkler, string> = {
  none: "None",
  basic: "Basic Sprinkler",
  silver: "Silver Soakers",
  golden: "Golden Gushers",
  diamond: "Diamond Drenchers",
  supreme: "Supreme Saturator",
};
const slotLabels = Object.fromEntries([1, 2, 3, 4, 5, 6, 7].map((n) => [String(n), `Slot ${n}`]));
const sprinklerCount: Record<Sprinkler, number> = { none: 0, basic: 1, silver: 2, golden: 3, diamond: 4, supreme: 1 };

const sections = [
  { id: "game", label: "Game", icon: LuGamepad2 },
  { id: "rdp", label: "Remote Desktop", icon: LuMonitor },
  { id: "overlay", label: "Overlay", icon: LuLayers },
  { id: "reports", label: "Reports", icon: LuBell },
  { id: "log", label: "Log", icon: LuScrollText },
] as const;

export default function OptionsPage() {
  const [section, setSection] = useState<(typeof sections)[number]["id"]>("game");
  return (
    <div className="flex h-full flex-row">
      <nav className="flex w-48 shrink-0 flex-col gap-1 border-r border-white/10 p-2">
        {sections.map(({ id, label, icon: Icon }) => (
          <button
            key={id}
            onClick={() => setSection(id)}
            className={`relative flex h-9 cursor-pointer flex-row items-center gap-1.5 whitespace-nowrap rounded-md px-2 text-left transition-colors ${
              section === id ? "text-white" : "text-white/60 hover:text-white"
            }`}
          >
            {section === id && (
              <motion.span
                layoutId="options-section"
                className="absolute inset-0 rounded-md border border-white/10 bg-white/[0.08]"
                transition={{ type: "spring", stiffness: 500, damping: 40 }}
              />
            )}
            <Icon className="relative shrink-0" />
            <span className="relative">{label}</span>
          </button>
        ))}
      </nav>
      <div className="relative min-w-0 flex-1 overflow-hidden">
        <AnimatePresence mode="wait" initial={false}>
          <motion.div
            key={section}
            className="h-full"
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0, y: -8 }}
            transition={{ duration: 0.14, ease: "easeOut" }}
          >
            {section === "game" ? <GameOptions /> : section === "rdp" ? <RemoteDesktop /> : section === "reports" ? <Reports /> : section === "overlay" ? <OverlayOptions /> : <Log />}
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  );
}

function GameOptions() {
  const settings = useSettings();
  const save = useSaveOptions();
  const reload = useReloadSettings();
  const [spin, setSpin] = useState(0);
  const [reloaded, setReloaded] = useState(false);
  const reloadTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const running = useMacro((s) => s.state !== "Stopped");
  const [askWalk, setAskWalk] = useState(false);
  useEffect(() => onLatte((e) => e.kind === "overlay" && reload()), [reload]);

  if (settings.isPending) return null;
  if (settings.error) return <p className="p-3 text-red-400">{String(settings.error)}</p>;
  const o = settings.data.options;
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });
  const count = sprinklerCount[o.sprinkler];

  return (
    <div className="h-full overflow-y-auto p-2">
      <div className={`${surface} flex flex-col gap-3 border-white/10 bg-white/[0.03] p-3`}>
        <Row label="Hive slot" icon={hive} help="The hive you claim, 1-6. Facing the hives, slot 1 is furthest right. If it's taken after a rejoin, Latte uses the one it gets until it restarts.">
          <Select
            className="w-28"
            value={String(o.hiveSlot)}
            options={["1", "2", "3", "4", "5", "6"]}
            labels={slotLabels}
            onChange={(v) => set({ hiveSlot: Number(v) })}
          />
        </Row>
        <Row label="Bees" icon={hive} help="How many bees are in your hive. Routes go around the 25 and 35 bee gates and skip the yellow cannon when you have too few.">
          <div className="w-28">
            <Stepper editable value={o.hiveBees} min={1} max={50} onChange={(hiveBees) => set({ hiveBees })} />
          </div>
        </Row>
        <Row label="Convert wait (sec)" icon={hive} help="How long to stay at the hive after your bag is empty, so the last honey your bees are carrying goes in.">
          <div className="w-28">
            <Stepper editable value={o.convertWait} min={0} max={120} onChange={(convertWait) => set({ convertWait })} />
          </div>
        </Row>
        <Row label="Balloon" icon={balloon} help="Whether to also wait for your hive balloon to convert after the bag. The hive keeps making honey from the balloon until it's empty, up to 10 minutes. Like Natro's Convert Balloon.">
          <div className="flex flex-row items-center gap-2">
            <AnimatePresence initial={false}>
              {o.balloon === "every" && (
                <motion.div
                  className="flex flex-row items-center gap-2"
                  initial={{ opacity: 0, x: 8 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: 8 }}
                  transition={{ duration: 0.15 }}
                >
                  <div className="w-24">
                    <Stepper editable value={o.balloonEvery} min={1} max={600} onChange={(balloonEvery) => set({ balloonEvery })} />
                  </div>
                  <span className="text-sm text-white/60">min</span>
                </motion.div>
              )}
            </AnimatePresence>
            <Select
              className="w-40"
              value={o.balloon}
              options={["never", "every", "always"]}
              labels={{ never: "Never", every: "Every...", always: "Every trip" }}
              onChange={(v) => set({ balloon: v as Balloon })}
            />
          </div>
        </Row>
      </div>

      <div className={`${surface} mt-2 flex flex-col gap-3 border-white/10 bg-white/[0.03] p-3`}>
        <Row label="Sprinkler" icon={cloud} help="Your sprinkler. Latte puts it down when it reaches the field, before the pattern starts.">
          <Select
            className="w-44"
            value={o.sprinkler}
            options={Object.keys(sprinklers)}
            labels={sprinklers}
            onChange={(v) => set({ sprinkler: v as Sprinkler })}
          />
        </Row>
        <Row label="Sprinkler Hotbar Slot" icon={atom} help="Which hotbar slot the sprinkler is in, the number key Latte presses to place it.">
          <div className={count === 0 ? "pointer-events-none opacity-40" : ""}>
            <Select
              className="w-28"
              value={String(o.sprinklerSlot)}
              options={["1", "2", "3", "4", "5", "6", "7"]}
              labels={slotLabels}
              onChange={(v) => set({ sprinklerSlot: Number(v) })}
            />
          </div>
        </Row>
        {count > 1 && (
          <p className="text-sm text-white/60">
            Places {count === 2 ? "both" : `all ${count}`} around the gathering spot, a few steps apart, then walks back to the middle.
          </p>
        )}
      </div>

      <div className={`${surface} mt-2 flex flex-col gap-3 border-white/10 bg-white/[0.03] p-3`}>
        <Row label="Move speed" icon={snail} help="Your Movement Speed stat with no haste or other temporary buffs. Gifted Hasty Bees and Hasty Guards are already in it. Latte adds haste on top as it sees it.">
          <div className="w-28">
            <Stepper editable value={o.moveSpeed} min={10} max={100} onChange={(moveSpeed) => set({ moveSpeed })} />
          </div>
        </Row>
        <Row label="Movement method" icon={atom} help="How Latte gets to fields and collectables: the Red Cannon, or walking if it isn't unlocked yet.">
          <Choices
            stretch
            values={["cannon", "walk"] as const}
            labels={{
              cannon: (
                <>
                  <img src={cannon} alt="" className="-my-1 size-6" draggable={false} /> Cannon
                </>
              ),
              walk: (
                <>
                  <img src={snail} alt="" className="-my-1 size-6" draggable={false} /> Walk
                </>
              ),
            }}
            value={o.moveMethod}
            onChange={(moveMethod) => (moveMethod === "walk" ? setAskWalk(true) : set({ moveMethod }))}
          />
        </Row>
      </div>

      <div className={`${surface} mt-2 flex flex-col gap-3 border-white/10 bg-white/[0.03] p-3`}>
        <Row label="Config" icon={atom} help="Reload latte.yml, after editing it by hand or copying in settings.">
          <motion.button
            onClick={() => {
              setSpin((n) => n + 1);
              reload();
              setReloaded(true);
              clearTimeout(reloadTimer.current);
              reloadTimer.current = setTimeout(() => setReloaded(false), 2000);
            }}
            whileTap={{ scale: 0.95 }}
            className={`${surface} flex h-8 cursor-pointer flex-row items-center justify-center gap-1.5 whitespace-nowrap border-white/10 bg-white/[0.07] px-2.5 text-sm hover:bg-white/[0.12]`}
          >
            <motion.span animate={{ rotate: spin * 360 }} transition={{ duration: 0.5 }} className="grid place-items-center">
              <LuRefreshCw />
            </motion.span>
            <span className="grid">
              <span className="invisible col-start-1 row-start-1">Reload config</span>
              <AnimatePresence mode="wait" initial={false}>
                <motion.span
                  key={reloaded ? "done" : "idle"}
                  className="col-start-1 row-start-1 text-center"
                  initial={{ opacity: 0, y: 4 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -4 }}
                  transition={{ duration: 0.12 }}
                >
                  {reloaded ? "Reloaded!" : "Reload config"}
                </motion.span>
              </AnimatePresence>
            </span>
          </motion.button>
        </Row>
        <Row
          label="AI screenshots"
          icon={atom}
          help="Saves what Roblox shows every few seconds while the macro runs, into the ai_shots folder. These train Latte's AI Gather and Vic Hop, so leave it on while you macro. A JPG is about 200 KB."
        >
          <div className="flex flex-row items-center gap-2">
            <AnimatePresence initial={false}>
              {o.aiShots && (
                <motion.div
                  className="flex flex-row items-center gap-2"
                  initial={{ opacity: 0, x: 8 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: 8 }}
                  transition={{ duration: 0.15 }}
                >
                  <span className="text-sm text-white/60">every</span>
                  <div className="w-24">
                    <Stepper editable value={o.aiShotEvery} min={1} max={60} onChange={(aiShotEvery) => set({ aiShotEvery })} />
                  </div>
                  <span className="text-sm text-white/60">sec</span>
                </motion.div>
              )}
            </AnimatePresence>
            <Switch on={o.aiShots} onChange={(aiShots) => set({ aiShots })} />
          </div>
        </Row>
      </div>

      <div className={`${surface} mt-2 flex flex-col gap-2 border-white/10 bg-white/[0.03] p-3`}>
        <Row label="Private server" icon={hive} help="Paste your private server link (from the server's settings in Roblox). After a disconnect Latte rejoins it, then the fallback, then a public server.">
          <TextInput className="w-80" value={o.privateServer} placeholder="https://www.roblox.com/share?code=..." onChange={(privateServer) => set({ privateServer })} />
        </Row>
        <Row label="Fallback server" icon={hive} help="Another private server to try if the first one won't let you in.">
          <TextInput className="w-80" value={o.fallbackServer} placeholder="optional" onChange={(fallbackServer) => set({ fallbackServer })} />
        </Row>
        <Row label="Never join public servers" icon={atom} help="On: Latte only ever rejoins your private servers, retrying them if they're full. Off: it tries a public server when they fail.">
          <Switch on={o.privateOnly} onChange={(privateOnly) => set({ privateOnly })} />
        </Row>
      </div>

      <HotbarSection o={o} set={set} />

      {save.error && <p className="mt-2 text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
      {running && <p className="mt-2 text-sm text-white/60">Changes apply the next time you press Start.</p>}

      <Dialog
        open={askWalk}
        icon={warning}
        title="Warning!"
        yes="Ok, Continue"
        no="No, Go Back"
        onYes={() => {
          set({ moveMethod: "walk" });
          setAskWalk(false);
        }}
        onNo={() => setAskWalk(false)}
      >
        The walking patterns made were created in a very early stage of this macro and are very inefficient, only use
        these if you absolutely have need to.
      </Dialog>
    </div>
  );
}

function Row({ label, icon, help, children }: { label: string; icon: string; help: string; children: ReactNode }) {
  return (
    <div className="flex flex-row items-center justify-between gap-6">
      <span className="flex flex-row items-center gap-1.5 whitespace-nowrap text-white/80">
        <img src={icon} alt="" className="-my-1 mr-0.5 size-6" draggable={false} />
        {label} <Help text={help} />
      </span>
      {children}
    </div>
  );
}
