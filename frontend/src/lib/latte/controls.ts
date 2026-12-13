import { useMutation } from "@tanstack/react-query";
import { start, stop, togglePause } from ".";

export function useControls() {
  return {
    start: useMutation({ mutationFn: start }),
    togglePause: useMutation({ mutationFn: togglePause }),
    stop: useMutation({ mutationFn: stop }),
  };
}
