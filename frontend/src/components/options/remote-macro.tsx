import { AnimatePresence, motion } from "motion/react";
import { FaPause, FaPlay, FaStop } from "react-icons/fa";
import { LuBot } from "react-icons/lu";
import { remotePause, remoteStart, remoteStop } from "../../lib/latte";
import { useRemote } from "../../lib/latte/store";
import { surface } from "../core/button";
import Help from "../core/help";

export default function RemoteMacro({ onError }: { onError: (text: string) => void }) {
  const { status, progress } = useRemote();
  const { connected, state } = status;
  const running = state !== "Stopped";
  const fail = (e: unknown) => onError(String(e));
  const button = `${surface} flex h-9 flex-1 cursor-pointer flex-row items-center justify-center gap-2 transition-colors disabled:cursor-default disabled:opacity-40`;

  return (
    <div className={`${surface} flex flex-col gap-2.5 border-white/10 bg-white/[0.03] p-3`}>
      <div className="flex flex-row items-center gap-1.5">
        <LuBot className="text-white/70" /> <span>Macro in the session</span>
        <Help text="Latte starts on its own in the Remote Desktop session when the macro account signs in, and takes orders from here. It uses the settings on this PC each time you press Start. Its log shows in the Log tab marked [Remote]." />
      </div>

      <AnimatePresence initial={false}>
        {(!connected || (running && progress?.status)) && (
          <motion.p
            key={connected ? "progress" : "hint"}
            className="overflow-hidden text-sm text-white/60"
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
            exit={{ opacity: 0, height: 0 }}
            transition={{ duration: 0.15 }}
          >
            {connected
              ? progress?.status
              : "Latte starts in the session when the macro account signs in. If it's already signed in, end the session and connect again."}
          </motion.p>
        )}
      </AnimatePresence>

      <div className="flex flex-row gap-2">
        <motion.button
          whileTap={{ scale: 0.97 }}
          disabled={!connected}
          onClick={() => (running ? remotePause() : remoteStart()).catch(fail)}
          className={`${button} border-sky-300/30 bg-sky-600 hover:bg-sky-500`}
        >
          {state === "Running" ? <FaPause /> : <FaPlay />}
          {state === "Running" ? "Pause" : state === "Paused" ? "Resume" : "Start"}
        </motion.button>
        <motion.button
          whileTap={{ scale: 0.97 }}
          disabled={!connected || !running}
          onClick={() => remoteStop().catch(fail)}
          className={`${button} border-white/10 bg-white/[0.07] hover:bg-white/[0.12]`}
        >
          <FaStop /> Stop
        </motion.button>
      </div>
    </div>
  );
}
