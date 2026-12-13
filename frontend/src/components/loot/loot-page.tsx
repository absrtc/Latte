import hourglass from "../../assets/loot/hourglass.webp";
import type { Options } from "../../lib/latte";
import { useSaveOptions, useSettings } from "../../lib/latte/settings";
import { surface } from "../core/button";
import Switch from "../core/switch";

export default function LootPage() {
  const settings = useSettings();
  const save = useSaveOptions();

  if (settings.isPending) return null;
  if (settings.error) return <p className="p-3 text-red-400">{String(settings.error)}</p>;
  const o = settings.data.options;
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });

  return (
    <div className="flex h-full flex-col gap-1.5 overflow-y-auto p-2">
      <div className={`${surface} border-white/10 bg-white/[0.07] px-3 py-2`}>
        <div className="flex flex-row items-center gap-3">
          <img src={hourglass} alt="" className="size-10" draggable={false} />
          <div className="flex flex-1 flex-col">
            <span>Collect Wealth Clock</span>
            <span className="text-sm text-white/60">Once an hour, between trips, by your movement method</span>
          </div>
          <Switch on={o.wealthClock} onChange={(wealthClock) => set({ wealthClock })} />
        </div>

      </div>

      {save.error && <p className="text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
    </div>
  );
}
