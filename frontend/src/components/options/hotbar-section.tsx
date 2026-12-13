import type { HotbarSlot, HotbarUse, Options } from "../../lib/latte";
import { surface } from "../core/button";
import Help from "../core/help";
import Select from "../core/select";
import Stepper from "../core/stepper";

const items = [
  "", "Glitter", "Coconut", "Oil", "Enzymes", "Red Extract", "Blue Extract", "Tropical Drink", "Super Smoothie",
  "Purple Potion", "Jelly Beans", "Stinger", "Field Dice", "Smooth Dice", "Loaded Dice", "Snowflake", "Magic Bean",
  "Cloud Vial", "Box-O-Frogs", "Micro-Converter", "Honeysuckle", "Whirligig", "Marshmallow Bee", "Atomic Treat",
  "Bitterberry", "Neonberry", "Moon Charm", "Gumdrops", "Treat", "Blueberry", "Strawberry", "Pineapple",
  "Sunflower Seed", "Ant Pass", "Glue", "Honey Dipper", "Other",
];
const itemLabels: Record<string, string> = { "": "No item" };

const uses: HotbarUse[] = ["off", "always", "gathering", "start", "hive"];
const useLabels: Record<HotbarUse, string> = {
  off: "Off",
  always: "Always",
  gathering: "While gathering",
  start: "On reaching the field",
  hive: "At the hive",
};

export default function HotbarSection({ o, set }: { o: Options; set: (patch: Partial<Options>) => void }) {
  const setSlot = (slot: number, patch: Partial<HotbarSlot>) =>
    set({ hotbar: o.hotbar.map((h) => (h.slot === slot ? { ...h, ...patch } : h)) });
  const sprinklerSlot = o.sprinkler !== "none" ? o.sprinklerSlot : 0;

  return (
    <div className={`${surface} mt-2 flex flex-col gap-1.5 border-white/10 bg-white/[0.03] p-2`}>
        <span className="px-1">Hotbar</span>
        <div className="flex flex-row items-center gap-2 px-1 text-sm text-white/50">
          <span className="w-8">Slot</span>
          <span className="flex-1">Item</span>
          <span className="flex w-48 flex-row items-center gap-1.5">
            Use it
            <Help text="Always: whenever Latte can, in the field or at the hive. While gathering: between pattern runs. On reaching the field: once a trip, after the sprinkler. At the hive: while converting." />
          </span>
          <span className="w-36">At most every</span>
        </div>
        {o.hotbar.map((h) => {
          const sprinkler = h.slot === sprinklerSlot;
          const off = sprinkler || h.use === "off";
          return (
            <div key={h.slot} className="flex flex-row items-center gap-2">
              <span
                className={`grid size-8 shrink-0 place-items-center rounded-md border text-sm tabular-nums ${
                  off ? "border-white/10 text-white/50" : "border-sky-300/30 bg-sky-600"
                }`}
              >
                {h.slot}
              </span>
              <div className={`min-w-0 flex-1 ${sprinkler ? "pointer-events-none opacity-40" : ""}`}>
                <Select
                  className="w-full"
                  value={sprinkler ? "Sprinkler" : items.includes(h.name) ? h.name : "Other"}
                  options={sprinkler ? ["Sprinkler"] : items}
                  labels={itemLabels}
                  onChange={(name) => setSlot(h.slot, { name, use: name === "" ? "off" : h.use })}
                />
              </div>
              <div className={`w-48 ${sprinkler ? "pointer-events-none opacity-40" : ""}`}>
                <Select
                  className="w-full"
                  value={sprinkler ? "off" : h.use}
                  options={uses}
                  labels={useLabels}
                  onChange={(use) => setSlot(h.slot, { use: use as HotbarUse })}
                />
              </div>
              <div className={`flex w-36 flex-row items-center gap-1.5 ${off ? "pointer-events-none opacity-40" : ""}`}>
                <div className="flex-1">
                  <Stepper editable value={h.every} min={1} max={1440} onChange={(every) => setSlot(h.slot, { every })} />
                </div>
                <span className="text-sm text-white/50">min</span>
              </div>
            </div>
          );
        })}
    </div>
  );
}
