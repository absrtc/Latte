import { create } from "zustand";
import { onLatte, type Progress, type State } from ".";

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
