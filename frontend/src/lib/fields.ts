import type { Field } from "./latte";

const stamps = import.meta.glob<string>("../assets/stamps/*.webp", { eager: true, import: "default" });

export type FieldInfo = { id: string; name: string; zone: string; stamp: string };

const zones: [string, string[]][] = [
  ["Starter", ["sunflower", "dandelion", "mushroom", "blue_flower", "clover"]],
  ["5 Bee", ["strawberry", "spider", "bamboo"]],
  ["10 Bee", ["pineapple", "stump"]],
  ["15 Bee", ["cactus", "pumpkin", "pine_tree", "rose"]],
  ["25 Bee", ["mountain_top"]],
  ["35 Bee", ["coconut", "pepper"]],
];

export const fieldName = (id: string) =>
  id
    .split("_")
    .map((w) => w[0].toUpperCase() + w.slice(1))
    .join(" ");

export const fields: FieldInfo[] = zones.flatMap(([zone, ids]) =>
  ids.map((id) => ({ id, zone, name: fieldName(id), stamp: stamps[`../assets/stamps/${id}.webp`] })),
);

export const fieldInfo = (id: string): FieldInfo =>
  fields.find((f) => f.id === id) ?? { id, zone: "Other", name: fieldName(id), stamp: "" };

export const zoneNames = zones.map(([zone]) => zone);

export function missingRoute(id: string, paths: string[]): string | null {
  const there = paths.includes(`hive_to_${id}`);
  const back = paths.includes(`${id}_to_hive`);
  if (there && back) return null;
  const need = [!there && `hive_to_${id}`, !back && `${id}_to_hive`].filter(Boolean).join(" and ");
  return `No route recorded yet: record ${need} with latte-tools.`;
}

export const newField = (id: string, pattern: string): Field => ({
  field: id,
  pattern,
  minutes: 0,
  backpack: 95,
  length: 8,
  width: 4,
  start: "center",
  distance: 0,
  invertFB: false,
  invertLR: false,
  rotate: 0,
  shiftLock: false,
  driftCheck: true,
});

export const patternPresets: Record<string, Partial<Field>> = {
  kettle: { start: "nw", distance: 7, rotate: 4, shiftLock: true },
  tide_shift: { start: "nw", distance: 7, rotate: -4, shiftLock: true },
  pine_drift: { start: "nw", distance: 7, rotate: 4, shiftLock: true },
  pine_skirt: { start: "nw", distance: 7, rotate: 0, shiftLock: false },
  star_berry: { start: "n", distance: 1, rotate: 0, shiftLock: false },
  smart_atk: { start: "nw", distance: 5, rotate: -2, shiftLock: false },
  hot_fox: { start: "ne", distance: 7, rotate: -4, shiftLock: false },
  bambootique: { start: "s", distance: 5, rotate: 4, shiftLock: true },
  tropical_bear: { start: "center", distance: 0, rotate: -2, shiftLock: true },
  pump_the_best: { start: "ne", distance: 10, rotate: 4, shiftLock: false },
  spiky_seagull: { start: "nw", distance: 8, rotate: 2, shiftLock: true },
  super_clustr: { start: "ne", distance: 1, rotate: -4, shiftLock: false },
};

for (const p of Object.values(patternPresets)) Object.assign(p, { invertFB: false, invertLR: false });

export const patternDefaults: Record<string, Partial<Field>> = {
  tide_shift: { width: 5 },
  pine_skirt: { length: 12 },
  star_berry: { length: 12, width: 6 },
  smart_atk: { driftCheck: true },
  hot_fox: { width: 1 },
  bambootique: { width: 3 },
  tropical_bear: { width: 1 },
  pump_the_best: { width: 1 },
  spiky_seagull: { width: 1 },
  super_clustr: { width: 3 },
};

export const patternInfo: Record<string, { field: string; by: string; note?: string }> = {
  kettle: { field: "pine_tree", by: "Dully176" },
  tide_shift: { field: "pine_tree", by: "Miku" },
  pine_drift: { field: "pine_tree", by: "PineDrift Redux, fixed by Dully176" },
  pine_skirt: { field: "pine_tree", by: "PineSkirt" },
  star_berry: { field: "strawberry", by: "StarBerryX2" },
  hot_fox: { field: "pepper", by: "Lorddrak" },
  bambootique: { field: "bamboo", by: "Bambootique" },
  tropical_bear: { field: "coconut", by: "Lorddrak" },
  pump_the_best: { field: "pumpkin", by: "PumpTheBest", note: "Made for guiding alts." },
  spiky_seagull: { field: "pineapple", by: "Lorddrak" },
  super_clustr: { field: "cactus", by: "snowy" },
  smart_atk: {
    field: "mountain_top",
    by: "golden_sock",
    note: "For attack alts: walks onto Precise marks to keep Precision at x10 with at least 10 Precise Bees. Precision takes 3-7 minutes to build, so send the alt about 10 minutes before Mondo. Needs a 1920x1080 window, graphics level 1, steady FPS and at least 4 haste sources (5-6+ is better). Use oil, and pop a stinger before Mondo spawns. Not tested much by its author either.",
  },
};
