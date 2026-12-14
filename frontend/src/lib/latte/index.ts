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
  shiftLock: boolean;
  driftCheck?: boolean;
  aiGather?: boolean;
  aiPreciseMarks?: boolean;
  aiKeepPrecision?: boolean;
  aiBubbles?: boolean;
  aiDupedTokens?: boolean;
  aiTokens?: string[] | null;
};

export type Sprinkler = "none" | "basic" | "silver" | "golden" | "diamond" | "supreme";

export type Balloon = "never" | "every" | "always";

export type Options = {
  hiveSlot: number;
  moveSpeed: number;
  moveMethod: "cannon" | "walk";
  hiveBees: number;
  wealthClock: boolean;
  convertWait: number;
  balloon: Balloon;
  balloonEvery: number;
  discordWebhook: string;
  overlay: boolean;
  overlayPanels: string[] | null;
  reportHourly: boolean;
  reportProblems: boolean;
  reportStartStop: boolean;
  sprinkler: Sprinkler;
  sprinklerSlot: number;
  aiShots: boolean;
  aiShotEvery: number;
  hotbar: HotbarSlot[];
  privateServer: string;
  fallbackServer: string;
  privateOnly: boolean;
  loot: Record<string, boolean>;
  kill: Record<string, boolean>;
  killLoot: boolean;
  respawnCut: number;
  rdpAccount: string;
};

export type HotbarUse = "off" | "always" | "gathering" | "start" | "hive";

export type HotbarSlot = { slot: number; name: string; use: HotbarUse; every: number };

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
  bag?: number;
};

export type StatsEvent = { at: string; problem: boolean; text: string };

export type Stats = {
  started: string;
  honeyStart: number;
  honeyFrom: string;
  honey: number;
  honeyAt: string;
  trips: number;
  failed: number;
  rejoins: number;
  fields: Record<string, number>;
  status: string;
  events: StatsEvent[] | null;
  history: { at: string; honey: number }[] | null;
  due?: Record<string, string> | null;
  paused?: number;
};

export type SessionRecord = Stats & { ended: string; remote: boolean };

export type LatteEvent =
  | { kind: "state"; state: State }
  | { kind: "log"; line: string }
  | { kind: "progress"; progress: Progress }
  | { kind: "stats"; stats: Stats }
  | { kind: "webhook"; ok: boolean; error: string }
  | { kind: "overlay"; on: boolean }
  | { kind: "overlaySettings"; settings: Settings }
  | { kind: "overlayCollapsed"; panels: Record<string, boolean> }
  | RdpEvent;

export type RdpStatus = {
  remote: boolean;
  home: boolean;
  wrapper: "termwrap" | "rdpwrap" | "none" | "other";
  enabled: boolean;
  rebootNeeded: boolean;
  account: string;
  accountExists: boolean;
  saved: boolean;
  hook: boolean;
  session: "none" | "active" | "disconnected";
  me: string;
  window: boolean;
  busy: boolean;
};

export type RdpStep = { step: string; state: "running" | "done" | "skipped" | "failed" | "reboot"; detail: string };

export type RdpRequest = { mode: "new" | "existing"; account: string; password: string };

export type RdpEvent =
  | { kind: "rdp"; event: "step"; step: RdpStep }
  | { kind: "remote"; status: RemoteStatus }
  | { kind: "remote"; progress: Progress }
  | { kind: "remote"; stats: Stats }
  | { kind: "rdp"; event: "connected" | "closed" | "ended" | "removed" }
  | { kind: "rdp"; event: "failed"; reason: "closed" | "timeout" }
  | { kind: "rdp"; event: "setupDone"; reboot: boolean }
  | { kind: "rdp"; event: "setupFailed" | "endFailed" | "removeFailed"; error: string; declined: boolean; step?: string };

export type RemoteStatus = { available: boolean; connected: boolean; user: string; session: number; state: State };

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
    goRdpStatus?: Bound<[], RdpStatus>;
    goRdpConnect?: Bound<[string, string]>;
    goRdpEnd?: Bound;
    goRdpSetup?: Bound<[RdpRequest]>;
    goRdpRemove?: Bound;
    goRestart?: Bound;
    goRemoteStatus?: Bound<[], RemoteStatus>;
    goRemoteStart?: Bound;
    goRemotePause?: Bound;
    goRemoteStop?: Bound;
    goTestWebhook?: Bound<[string]>;
    goLastStats?: Bound<[], Stats | null>;
    goSessions?: Bound<[], SessionRecord[] | null>;
    goOverlayMove?: Bound<[number, number]>;
    goOverlayDrop?: Bound;
    goOverlayCollapse?: Bound<[boolean]>;
    goOpenLatte?: Bound;
    goOverlayReady?: Bound;
    __latteOverlay?: "status" | "stats" | "collect";
    __latteStudio?: boolean;
    goResetOverlay?: Bound;
  }
}

const call = (fn?: Bound) => (fn ? fn() : Promise.resolve());

export const start = () => call(window.goStart);
export const togglePause = () => call(window.goPause);
export const stop = () => call(window.goStop);

let browserSettings: Settings = {
  options: { hiveSlot: 1, moveSpeed: 28, moveMethod: "walk", hiveBees: 50, wealthClock: true, convertWait: 20, balloon: "always", balloonEvery: 30, discordWebhook: "", overlay: false, overlayPanels: ["status"], reportHourly: true, reportProblems: true, reportStartStop: true, sprinkler: "none", sprinklerSlot: 1, aiShots: false, aiShotEvery: 5, hotbar: [1, 2, 3, 4, 5, 6, 7].map((slot) => ({ slot, name: "", use: "off" as HotbarUse, every: 10 })), privateServer: "", fallbackServer: "", privateOnly: false, loot: {}, kill: {}, killLoot: true, respawnCut: 0, rdpAccount: "" },
  fields: [
    {
      field: "sunflower",
      pattern: "snake",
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
    },
  ],
  patterns: ["diamond", "kettle", "pine_drift", "pine_skirt", "smart_atk", "snake", "star_berry", "stationary", "tide_shift"],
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

const browserRdp: RdpStatus = {
  remote: false, home: false, wrapper: "none", enabled: false, rebootNeeded: false, account: "", accountExists: false,
  saved: false, hook: false, session: "none", me: "you", window: false, busy: false,
};

export const rdpStatus = () => (window.goRdpStatus ? window.goRdpStatus() : Promise.resolve(browserRdp));
export const rdpConnect = (account: string, password: string) =>
  window.goRdpConnect ? window.goRdpConnect(account, password) : Promise.resolve();
export const rdpEnd = () => call(window.goRdpEnd);
export const rdpSetup = (req: RdpRequest) => (window.goRdpSetup ? window.goRdpSetup(req) : Promise.resolve());
export const rdpRemove = () => call(window.goRdpRemove);
export const restartPC = () => call(window.goRestart);

export const remoteStatus = (): Promise<RemoteStatus> =>
  window.goRemoteStatus ? window.goRemoteStatus() : Promise.resolve({ available: false, connected: false, user: "", session: 0, state: "Stopped" });
export const remoteStart = () => call(window.goRemoteStart);
export const remotePause = () => call(window.goRemotePause);
export const remoteStop = () => call(window.goRemoteStop);
export const overlayMove = (dx: number, dy: number) => (window.goOverlayMove ? window.goOverlayMove(dx, dy) : Promise.resolve());
export const sessions = (): Promise<SessionRecord[]> => (window.goSessions ? window.goSessions().then((v) => v ?? []) : Promise.resolve([]));
export const lastStats = (): Promise<Stats | null> => (window.goLastStats ? window.goLastStats() : Promise.resolve(null));
export const overlayDrop = () => call(window.goOverlayDrop);
export const overlayCollapse = (on: boolean) => (window.goOverlayCollapse ? window.goOverlayCollapse(on) : Promise.resolve());
export const openLatte = () => call(window.goOpenLatte);
export const testWebhook = (link: string) =>
  window.goTestWebhook ? window.goTestWebhook(link) : Promise.reject(new Error("Only works in the Latte app"));

export function onLatte(handler: (e: LatteEvent) => void): () => void {
  const listener = (e: Event) => handler((e as CustomEvent<LatteEvent>).detail);
  window.addEventListener("latte", listener);
  return () => window.removeEventListener("latte", listener);
}
