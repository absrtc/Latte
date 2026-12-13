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
});

export const needsShiftLock = new Set(["kettle"]);

export const patternPresets: Record<string, Partial<Field>> = {
  kettle: { start: "nw", distance: 7, rotate: 4, shiftLock: true },
};
