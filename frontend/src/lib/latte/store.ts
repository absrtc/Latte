import { create } from "zustand";
import { onLatte, remoteStatus, type Progress, type RemoteStatus, type State } from ".";

const maxLines = 500;

type MacroStore = {
  state: State;
  log: string[];
  progress: Progress | null;
  progressAt: number;
};

export const useMacro = create<MacroStore>(() => ({ state: "Stopped", log: [], progress: null, progressAt: 0 }));

const unsubscribe = onLatte((e) => {
  switch (e.kind) {
    case "state":
      useMacro.setState(e.state === "Stopped" ? { state: e.state, progress: null } : { state: e.state });
      break;
    case "log":
      useMacro.setState((s) => ({ log: [...s.log, e.line].slice(-maxLines) }));
      break;
    case "progress":
      useMacro.setState({ progress: e.progress, progressAt: Date.now() });
  }
});

import.meta.hot?.dispose(unsubscribe);

type RemoteStore = { status: RemoteStatus; progress: Progress | null; progressAt: number };

export const useRemote = create<RemoteStore>(() => ({
  status: { available: false, connected: false, user: "", session: 0, state: "Stopped" },
  progress: null,
  progressAt: 0,
}));

remoteStatus().then((status) => useRemote.setState({ status }));

const unsubscribeRemote = onLatte((e) => {
  if (e.kind !== "remote") return;
  if ("status" in e) useRemote.setState(e.status.state === "Stopped" ? { status: e.status, progress: null } : { status: e.status });
  else useRemote.setState({ progress: e.progress, progressAt: Date.now() });
});

import.meta.hot?.dispose(unsubscribeRemote);

export type View = { state: State; progress: Progress | null; progressAt: number; remote: boolean };

export function useView(): View {
  const state = useMacro((s) => s.state);
  const progress = useMacro((s) => s.progress);
  const progressAt = useMacro((s) => s.progressAt);
  const linked = useRemote((s) => s.status.connected);
  const remoteState = useRemote((s) => s.status.state);
  const remoteProgress = useRemote((s) => s.progress);
  const remoteAt = useRemote((s) => s.progressAt);
  if (state === "Stopped" && linked) return { state: remoteState, progress: remoteState === "Stopped" ? null : remoteProgress, progressAt: remoteAt, remote: true };
  return { state, progress, progressAt, remote: false };
}
