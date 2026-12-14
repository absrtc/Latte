import { create } from "zustand";
import { lastStats, onLatte, remoteStatus, type Progress, type RemoteStatus, type State, type Stats } from ".";

const maxLines = 500;

type MacroStore = {
  state: State;
  log: string[];
  progress: Progress | null;
  progressAt: number;
  stats: Stats | null;
};

export const useMacro = create<MacroStore>(() => ({ state: "Stopped", log: [], progress: null, progressAt: 0, stats: null }));

lastStats().then((stats) => stats && !useMacro.getState().stats && useMacro.setState({ stats }));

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
      break;
    case "stats":
      useMacro.setState({ stats: e.stats });
  }
});

import.meta.hot?.dispose(unsubscribe);

type RemoteStore = { status: RemoteStatus; progress: Progress | null; progressAt: number; stats: Stats | null };

export const useRemote = create<RemoteStore>(() => ({
  status: { available: false, connected: false, user: "", session: 0, state: "Stopped" },
  progress: null,
  progressAt: 0,
  stats: null,
}));

remoteStatus().then((status) => useRemote.setState({ status }));

const unsubscribeRemote = onLatte((e) => {
  if (e.kind !== "remote") return;
  if ("status" in e) useRemote.setState(e.status.state === "Stopped" ? { status: e.status, progress: null } : { status: e.status });
  else if ("stats" in e) useRemote.setState({ stats: e.stats });
  else useRemote.setState({ progress: e.progress, progressAt: Date.now() });
});

import.meta.hot?.dispose(unsubscribeRemote);

export type View = { state: State; progress: Progress | null; progressAt: number; remote: boolean; stats: Stats | null };

export function useView(): View {
  const state = useMacro((s) => s.state);
  const progress = useMacro((s) => s.progress);
  const progressAt = useMacro((s) => s.progressAt);
  const linked = useRemote((s) => s.status.connected);
  const remoteState = useRemote((s) => s.status.state);
  const remoteProgress = useRemote((s) => s.progress);
  const remoteAt = useRemote((s) => s.progressAt);
  const stats = useMacro((s) => s.stats);
  const remoteStats = useRemote((s) => s.stats);
  if (state === "Stopped" && linked)
    return { state: remoteState, progress: remoteState === "Stopped" ? null : remoteProgress, progressAt: remoteAt, remote: true, stats: remoteStats };
  return { state, progress, progressAt, remote: false, stats };
}
