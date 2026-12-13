export type State = "Stopped" | "Running" | "Paused";

export type Start = "center" | "n" | "ne" | "e" | "se" | "s" | "sw" | "w" | "nw";

export type Field = {
  field: string;
  pattern: string;
  minutes: number;
  backpack: number;
  length: number;
  width: number;
  start: Start;
  distance: number;
  invertFB: boolean;
  invertLR: boolean;
  rotate: number;
};

export type Sprinkler = "none" | "basic" | "silver" | "golden" | "diamond" | "supreme";

export type Options = {
  hiveSlot: number;
  moveSpeed: number;
  moveMethod: "cannon" | "walk";
  wealthClock: boolean;
  sprinkler: Sprinkler;
  sprinklerSlot: number;
};

export type Settings = {
  options: Options;
  fields: Field[];
  patterns: string[];
  paths: string[];
};

export type Progress = {
  status: string;
  index: number;
  spent: number;
  gathering: boolean;
};

export type LatteEvent =
  | { kind: "state"; state: State }
  | { kind: "log"; line: string }
  | { kind: "progress"; progress: Progress };

type Bound<A extends unknown[] = [], R = void> = (...args: A) => Promise<R>;

declare global {
  interface Window {
    goStart?: Bound;
    goPause?: Bound;
    goStop?: Bound;
    goSettings?: Bound<[], Settings>;
    goSaveFields?: Bound<[Field[]]>;
    goSaveOptions?: Bound<[Options]>;
    goDrag?: Bound;
    goMinimize?: Bound;
    goClose?: Bound;
    goTopmost?: Bound<[boolean]>;
  }
}

const call = (fn?: Bound) => (fn ? fn() : Promise.resolve());

export const start = () => call(window.goStart);
export const togglePause = () => call(window.goPause);
export const stop = () => call(window.goStop);

let browserSettings: Settings = {
  options: { hiveSlot: 1, moveSpeed: 28, moveMethod: "walk", wealthClock: true, sprinkler: "none", sprinklerSlot: 1 },
  fields: [
    {
      field: "sunflower",
      pattern: "zigzag",
      minutes: 0,
      backpack: 95,
      length: 8,
      width: 4,
      start: "center",
      distance: 0,
      invertFB: false,
      invertLR: false,
      rotate: 0,
    },
  ],
  patterns: ["zigzag"],
  paths: ["hive_to_sunflower", "sunflower_to_hive"],
};

export const getSettings = (): Promise<Settings> =>
  window.goSettings ? window.goSettings() : Promise.resolve(browserSettings);

export const saveFields = async (fields: Field[]) => {
  if (window.goSaveFields) return window.goSaveFields(fields);
  browserSettings = { ...browserSettings, fields };
};

export const saveOptions = async (options: Options) => {
  if (window.goSaveOptions) return window.goSaveOptions(options);
  browserSettings = { ...browserSettings, options };
};

export const dragWindow = () => call(window.goDrag);
export const minimizeWindow = () => call(window.goMinimize);
export const closeWindow = () => (window.goClose ? window.goClose() : Promise.resolve(window.close()));
export const setTopmost = (on: boolean) => (window.goTopmost ? window.goTopmost(on) : Promise.resolve());

export function onLatte(handler: (e: LatteEvent) => void): () => void {
  const listener = (e: Event) => handler((e as CustomEvent<LatteEvent>).detail);
  window.addEventListener("latte", listener);
  return () => window.removeEventListener("latte", listener);
}
