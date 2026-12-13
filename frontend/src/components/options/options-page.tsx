import { useState, type ReactNode } from "react";
import cannon from "../../assets/icons/cannon.webp";
import snail from "../../assets/icons/snail.webp";
import hive from "../../assets/icons/hive.webp";
import cloud from "../../assets/icons/cloud.webp";
import atom from "../../assets/icons/atom.webp";
import warning from "../../assets/icons/warning.webp";
import Dialog from "../core/dialog";
import type { Options, Sprinkler } from "../../lib/latte";
import { useSaveOptions, useSettings } from "../../lib/latte/settings";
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

export default function OptionsPage() {
  const settings = useSettings();
  const save = useSaveOptions();
  const running = useMacro((s) => s.state !== "Stopped");
  const [askWalk, setAskWalk] = useState(false);

  if (settings.isPending) return null;
  if (settings.error) return <p className="p-3 text-red-400">{String(settings.error)}</p>;
  const o = settings.data.options;
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });
  const count = sprinklerCount[o.sprinkler];

  return (
    <div className="h-full overflow-y-auto p-2">
      <div className={`${surface} grid grid-cols-2 gap-x-6 gap-y-3 border-white/10 bg-white/[0.03] p-3`}>
        <div className="flex flex-col gap-3">
          <Row label="Hive slot" icon={hive} help="The hive you claim, 1-6. Facing the hives, slot 1 is furthest right. If it's taken after a rejoin, Latte uses the one it gets until it restarts.">
            <Select
              className="w-28"
              value={String(o.hiveSlot)}
              options={["1", "2", "3", "4", "5", "6"]}
              labels={slotLabels}
              onChange={(v) => set({ hiveSlot: Number(v) })}
            />
          </Row>
          <Row label="Move speed" icon={snail} help="Your Movement Speed stat with no haste or other temporary buffs. Gifted Hasty Bees and Hasty Guards are already in it. Latte adds haste on top as it sees it.">
            <div className="w-28">
              <Stepper editable value={o.moveSpeed} min={10} max={100} onChange={(moveSpeed) => set({ moveSpeed })} />
            </div>
          </Row>
        </div>

        <div className="flex flex-col gap-3">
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
        <div className="col-span-2 border-t border-white/10 pt-3">
            <Row label="Movement method" icon={atom} help="How Latte travels when there's a choice, like to the Wealth Clock: the Red Cannon, or walking if it isn't unlocked yet.">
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
      </div>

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
