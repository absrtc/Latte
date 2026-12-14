import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { AnimatePresence, motion } from "motion/react";
import { LuCheck, LuLoaderCircle, LuMinus, LuX } from "react-icons/lu";
import { onLatte, rdpSetup, restartPC, type RdpStatus, type RdpStep } from "../../lib/latte";
import { surface } from "../core/button";
import Choices from "../core/choices";
import { inputClass } from "./remote-desktop";
import PasswordInput from "../core/password-input";

const stepNames: [string, string][] = [
  ["windows", "Checking Windows"],
  ["vcredist", "Visual C++ runtime"],
  ["termwrap", "TermWrap"],
  ["rdp", "Turning on Remote Desktop"],
  ["savedlogin", "Letting Windows use the saved password"],
  ["account", "Macro account"],
  ["logon", "Allowing it to sign in over Remote Desktop"],
  ["hook", "Starting Latte in the session at sign-in"],
];

const tips: Record<string, string> = {
  windows: "TermWrap only works on 64-bit Windows.",
  vcredist: "Check your internet connection and try again. You can also install the Visual C++ Redistributable (x64) from Microsoft yourself.",
  termwrap: "If Windows Security removed the files, allow TermWrap in Protection history, then run setup again.",
  rdp: "Try again. If it keeps failing, turn on Remote Desktop in Settings > System > Remote Desktop.",
  savedlogin: "Try again. Without this, Remote Desktop asks for the password every time.",
  account: "Pick another name, or use an account you already have.",
  logon: "Follow the steps above, then run setup again.",
  hook: "Try again. Without this, open your private server in the session yourself.",
};

type Stage = "form" | "running" | "done" | "failed";

export default function SetupWizard({ open, status, onClose }: { open: boolean; status: RdpStatus; onClose: () => void }) {
  const [stage, setStage] = useState<Stage>("form");
  const [mode, setMode] = useState<"new" | "existing">("new");
  const [account, setAccount] = useState("LatteMacro");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [steps, setSteps] = useState<Record<string, RdpStep>>({});
  const [error, setError] = useState<{ text: string; step?: string; declined?: boolean } | null>(null);
  const [reboot, setReboot] = useState(false);

  useEffect(() => {
    if (open) {
      setStage("form");
      setSteps({});
      setError(null);
    }
  }, [open]);

  useEffect(
    () =>
      onLatte((e) => {
        if (e.kind !== "rdp") return;
        if (e.event === "step") setSteps((s) => ({ ...s, [e.step.step]: e.step }));
        if (e.event === "setupDone") {
          setReboot(e.reboot);
          setStage("done");
        }
        if (e.event === "setupFailed") {
          setError({ text: e.error, step: e.step, declined: e.declined });
          setStage("failed");
        }
      }),
    [],
  );

  const problem =
    !account.trim()
      ? "Enter an account name."
      : mode === "new" && !password
        ? "The account needs a password."
        : mode === "new" && password !== confirm
          ? "The passwords don't match."
          : null;

  const start = async () => {
    setSteps({});
    setError(null);
    try {
      await rdpSetup({ mode, account: account.trim(), password });
      setStage("running");
    } catch (e) {
      setError({ text: String(e) });
      setStage("failed");
    }
  };

  const button = `${surface} flex h-9 flex-1 cursor-pointer flex-row items-center justify-center gap-2 transition-colors disabled:cursor-default disabled:opacity-40`;

  return createPortal(
    <AnimatePresence>
      {open && (
        <motion.div
          className="fixed inset-0 z-40 grid place-items-center bg-black/60 p-3"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.15 }}
          onPointerDown={(e) => e.target === e.currentTarget && stage !== "running" && onClose()}
        >
          <motion.div
            role="dialog"
            className={`${surface} flex max-h-full w-full max-w-lg flex-col gap-2.5 overflow-y-auto border-white/10 bg-zinc-800 p-3 text-white`}
            initial={{ y: 12, scale: 0.96 }}
            animate={{ y: 0, scale: 1 }}
            exit={{ y: 12, scale: 0.96 }}
            transition={{ type: "spring", stiffness: 500, damping: 32 }}
          >
            <span className="text-lg">Set up Remote Desktop</span>

            {stage === "form" && (
              <>
                <Choices
                  stretch
                  values={["new", "existing"] as const}
                  labels={{ new: "New account", existing: "Existing account" }}
                  value={mode}
                  onChange={setMode}
                />
                <motion.div layout className="grid grid-cols-2 gap-2" transition={{ type: "spring", stiffness: 500, damping: 40 }}>
                  <motion.label layout="position" className="col-span-2 flex flex-col gap-1 text-sm text-white/60">
                    <span className="grid">
                      <AnimatePresence mode="wait" initial={false}>
                        <motion.span
                          key={mode}
                          className="col-start-1 row-start-1"
                          initial={{ opacity: 0, y: 3 }}
                          animate={{ opacity: 1, y: 0 }}
                          exit={{ opacity: 0, y: -3 }}
                          transition={{ duration: 0.12 }}
                        >
                          {mode === "new" ? "Name for the macro's account" : "Account name or Microsoft account email"}
                        </motion.span>
                      </AnimatePresence>
                    </span>
                    <input className={inputClass + " text-base text-white"} value={account} spellCheck={false} maxLength={mode === "new" ? 20 : 256} onChange={(e) => setAccount(e.target.value)} />
                  </motion.label>
                  <motion.label
                    layout
                    transition={{ type: "spring", stiffness: 500, damping: 40 }}
                    className={`flex flex-col gap-1 text-sm text-white/60 ${mode === "existing" ? "col-span-2" : ""}`}
                  >
                    Password
                    <PasswordInput value={password} onChange={setPassword} />
                  </motion.label>
                  <AnimatePresence initial={false} mode="popLayout">
                    {mode === "new" && (
                      <motion.label
                        key="confirm"
                        className="flex flex-col gap-1 text-sm text-white/60"
                        initial={{ opacity: 0, x: 12 }}
                        animate={{ opacity: 1, x: 0 }}
                        exit={{ opacity: 0, x: 12 }}
                        transition={{ duration: 0.15 }}
                      >
                        Confirm password
                        <PasswordInput value={confirm} onChange={setConfirm} />
                      </motion.label>
                    )}
                  </AnimatePresence>
                </motion.div>
                <ul className="list-disc pl-4 text-sm text-white/60">
                  <li>
                    {status.wrapper === "rdpwrap" ? "Keeps your RDP Wrapper" : "Installs TermWrap v0.7 so the account runs next to yours"}, turns on
                    Remote Desktop and {mode === "new" ? "makes the account" : "lets the account use it"}.
                  </li>
                  <li>Saves the password in Windows Credential Manager and opens your private server when the account signs in.</li>
                  <li>Windows asks for admin once. You may need to restart after.</li>
                </ul>
                {problem && password && <span className="text-sm text-amber-300">{problem}</span>}
                <div className="flex flex-row gap-2">
                  <button className={`${button} border-white/10 bg-white/[0.07] hover:bg-white/[0.12]`} onClick={onClose}>
                    Cancel
                  </button>
                  <button className={`${button} border-sky-300/30 bg-sky-600 hover:bg-sky-500`} disabled={!!problem} onClick={start}>
                    Set up
                  </button>
                </div>
              </>
            )}

            {stage !== "form" && (
              <div className="flex flex-col gap-1.5">
                {stepNames.map(([id, name]) => (
                  <StepRow key={id} name={id === "termwrap" && status.wrapper === "rdpwrap" ? "RDP Wrapper (keeping yours)" : name} step={steps[id]} />
                ))}
              </div>
            )}

            {stage === "running" && (
              <span className="text-sm text-white/60">
                Press <b>Yes</b> when Windows asks for admin. Keep Latte open until this finishes.
              </span>
            )}

            {stage === "done" && (
              <>
                <span className="text-sm text-emerald-200">
                  {reboot
                    ? "Done! Restart your PC to finish, then press Connect."
                    : "All set! Press Connect to open the macro account."}
                </span>
                {steps.folder?.state === "failed" && <span className="text-sm text-amber-300">{steps.folder.detail}</span>}
                <div className="flex flex-row gap-2">
                  <button className={`${button} border-white/10 bg-white/[0.07] hover:bg-white/[0.12]`} onClick={onClose}>
                    {reboot ? "Later" : "Close"}
                  </button>
                  {reboot && (
                    <button className={`${button} border-sky-300/30 bg-sky-600 hover:bg-sky-500`} onClick={() => restartPC()}>
                      Restart now
                    </button>
                  )}
                </div>
              </>
            )}

            {stage === "failed" && error && (
              <>
                <div className={`${surface} flex flex-col gap-1 border-red-400/30 bg-red-500/10 p-2.5 text-sm`}>
                  <span className="text-red-200">{error.declined ? "The admin prompt was declined, so nothing changed." : error.text}</span>
                  {!error.declined && error.step && tips[error.step] && <span className="text-white/70">{tips[error.step]}</span>}
                </div>
                <div className="flex flex-row gap-2">
                  <button className={`${button} border-white/10 bg-white/[0.07] hover:bg-white/[0.12]`} onClick={onClose}>
                    Close
                  </button>
                  <button className={`${button} border-sky-300/30 bg-sky-600 hover:bg-sky-500`} onClick={() => setStage("form")}>
                    Try again
                  </button>
                </div>
              </>
            )}
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>,
    document.body,
  );
}

function StepRow({ name, step }: { name: string; step?: RdpStep }) {
  const state = step?.state;
  const icon =
    state === "running" ? (
      <LuLoaderCircle className="animate-spin text-sky-300" />
    ) : state === "done" ? (
      <LuCheck className="text-emerald-400" />
    ) : state === "skipped" ? (
      <LuMinus className="text-white/40" />
    ) : state === "failed" ? (
      <LuX className="text-red-400" />
    ) : (
      <span className="size-1.5 rounded-full bg-white/20" />
    );
  return (
    <div className="flex flex-row items-center gap-2.5 text-sm">
      <span className="grid size-4 place-items-center">{icon}</span>
      <span className={state ? "text-white" : "text-white/40"}>{name}</span>
      {state === "skipped" && <span className="text-white/40">already done</span>}
    </div>
  );
}
