export type Box = { cls: string; duped: boolean; x: number; y: number; w: number; h: number };
export type Labels = { done: boolean; boxes: Box[] };
export type StudioImage = { path: string; boxes: number; done: boolean };
export type StudioClass = { id: string; icon: string };
export type Summary = { images: number; done: number; boxes: number; classes: Record<string, number> };
export type Setup = { python: string; ultralytics: string; gpu: boolean; error: string; model: string; running: boolean; card: string; done: number; epochs: number };
export type TrainOptions = { epochs: number; size: number; scratch: boolean };

export type StudioEvent =
  | { kind: "studio"; event: "log"; line: string }
  | { kind: "studio"; event: "setup"; setup: Setup }
  | { kind: "studio"; event: "finished"; job: string; ok: boolean; error: string; message?: string };

type Fn<A extends unknown[], R> = (...args: A) => Promise<R>;

declare global {
  interface Window {
    __latteStudio?: boolean;
    goStudioImages?: Fn<[], StudioImage[] | null>;
    goStudioLoad?: Fn<[string], string>;
    goStudioLabels?: Fn<[string], Labels>;
    goStudioSave?: Fn<[string, Labels], void>;
    goStudioClasses?: Fn<[], StudioClass[]>;
    goStudioAddClass?: Fn<[string, string], void>;
    goStudioSummary?: Fn<[], Summary>;
    goStudioExport?: Fn<[], void>;
    goStudioCheck?: Fn<[], void>;
    goStudioInstall?: Fn<[], void>;
    goStudioTrain?: Fn<[TrainOptions], void>;
    goStudioStop?: Fn<[], void>;
    goStudioInstallGPU?: Fn<[], void>;
    goStudioResume?: Fn<[], void>;
  }
}

const need =
  <A extends unknown[], R>(f: Fn<A, R> | undefined): Fn<A, R> =>
  (...args: A) =>
    f ? f(...args) : Promise.reject(new Error("Open this in Latte AI Studio"));

export const studio = {
  images: () => need(window.goStudioImages)().then((v) => v ?? []),
  load: (p: string) => need(window.goStudioLoad)(p),
  labels: (p: string) => need(window.goStudioLabels)(p),
  save: (p: string, l: Labels) => need(window.goStudioSave)(p, l),
  classes: () => need(window.goStudioClasses)(),
  addClass: (id: string, icon: string) => need(window.goStudioAddClass)(id, icon),
  summary: () => need(window.goStudioSummary)(),
  exportData: () => need(window.goStudioExport)(),
  check: () => need(window.goStudioCheck)(),
  install: () => need(window.goStudioInstall)(),
  train: (o: TrainOptions) => need(window.goStudioTrain)(o),
  stop: () => need(window.goStudioStop)(),
  installGPU: () => need(window.goStudioInstallGPU)(),
  resume: () => need(window.goStudioResume)(),
};

export function onStudio(handler: (e: StudioEvent) => void) {
  const listener = (e: Event) => {
    const d = (e as CustomEvent).detail;
    if (d?.kind === "studio") handler(d as StudioEvent);
  };
  window.addEventListener("latte", listener);
  return () => window.removeEventListener("latte", listener);
}
