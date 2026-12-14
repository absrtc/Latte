const icons = import.meta.glob<string>("../assets/tokens/*.webp", { eager: true, import: "default" });

export const tokenIcon = (id: string) => icons[`../assets/tokens/${id}.webp`];

const names: Record<string, string> = {
  bomb_plus: "Bomb+",
  red_bomb_plus: "Red Bomb+",
  blue_bomb_plus: "Blue Bomb+",
  honey: "Honey Token",
  map_corruption: "Map Corruption",
  target_practice: "Target Practice",
};

export const tokenName = (id: string) =>
  names[id] ?? id.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());

export const defaultTokens = [
  "token_link", "inspire", "mark_surge", "target_practice", "triangulate", "baby_love", "melody", "focus",
  "glitch", "map_corruption", "mind_hack", "pollen_haze", "inferno", "flame_fuel", "rage", "haste",
  "bomb_plus", "red_bomb_plus", "blue_bomb_plus", "red_bomb_sync", "blue_bomb_sync", "red_pulse", "blue_pulse", "red_boost", "blue_boost", "white_boost",
  "beamstorm", "tornado", "rain_cloud", "gumdrop_barrage", "fuzz_bombs", "summon_frog", "inflate_balloon",
  "glob", "scratch", "impale", "puppy_love", "tabby_love", "fetch", "smile", "surprise_party", "honey_mark",
  "pollen_mark", "bomb", "red_bomb", "blue_bomb", "honey", "beesmas_cheer", "festive_blessing", "festive_gift",
  "festive_mark", "snowglobe_shake", "treat", "blueberry", "strawberry", "pineapple", "sunflower_seed",
];

export const tokenOrder = (saved?: string[] | null) => {
  const known = (saved ?? []).filter((t) => defaultTokens.includes(t));
  return [...known, ...defaultTokens.filter((t) => !known.includes(t))];
};
