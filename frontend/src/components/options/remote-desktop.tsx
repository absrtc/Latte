import { useEffect, useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { motion } from "motion/react";
import { LuMonitor, LuPlug, LuPower, LuWrench, LuTrash2 } from "react-icons/lu";
import { onLatte, rdpConnect, rdpEnd, rdpRemove, rdpStatus, restartPC } from "../../lib/latte";
import { surface } from "../core/button";
import Dialog from "../core/dialog";
import Help from "../core/help";
import SetupWizard from "./rdp-setup";
import PasswordInput from "../core/password-input";
import RemoteMacro from "./remote-macro";
import warning from "../../assets/icons/warning.webp";
import check from "../../assets/icons/check.webp";

export const inputClass = `${surface} h-8 min-w-0 border-white/10 bg-white/[0.07] px-2 outline-none transition-colors placeholder:text-white/30 focus:border-sky-400/50 disabled:opacity-40`;

type Notice = { title: string; text: ReactNode; icon: string; action?: { label: string; run: () => void } };

export default function RemoteDesktop() {
  const client = useQueryClient();
  const status = useQuery({ queryKey: ["rdp"], queryFn: rdpStatus, refetchInterval: 2000 });
  const [account, setAccount] = useState<string | null>(null);
  const [password, setPassword] = useState("");
  const [notice, setNotice] = useState<Notice | null>(null);
  const [setup, setSetup] = useState(false);
  const [confirmEnd, setConfirmEnd] = useState(false);
  const [confirmRemove, setConfirmRemove] = useState(false);
  const [pending, setPending] = useState(false);

  const s = status.data;
  const shownAccount = account ?? s?.account.replace(/^MicrosoftAccount\\/, "") ?? "";
  const refresh = () => {
    client.invalidateQueries({ queryKey: ["rdp"] });
    client.invalidateQueries({ queryKey: ["settings"] });
  };

  const connect = async () => {
    if (s && (s.wrapper === "none" || !s.enabled)) {
      setNotice({
        icon: warning,
        title: "Set up Remote Desktop first",
        text: "Remote Desktop isn't ready on this PC yet. Run the setup once and Latte will get it working.",
        action: { label: "Set up", run: () => setSetup(true) },
      });
      return;
    }
    try {
      setPending(true);
      await rdpConnect(shownAccount, password);
      setPassword("");
      refresh();
    } catch (e) {
      setPending(false);
      setNotice({ icon: warning, title: "Couldn't connect", text: String(e) });
    }
  };

  useEffect(
    () =>
      onLatte((e) => {
        if (e.kind !== "rdp") return;
        refresh();
        switch (e.event) {
          case "connected":
            setPending(false);
            setNotice({
              icon: check,
              title: "Connected!",
              text: (
                <>
                  <b>Minimise</b> the Remote Desktop window, don't close it. Closing it keeps the account signed in, but Roblox
                  stops drawing and the macro can't see the game. Latte opens your private server in the session when it signs
                  in. First time in this account? Install Roblox there and sign in once.
                </>
              ),
            });
            break;
          case "failed":
            setPending(false);
            setNotice({
              icon: warning,
              title: e.reason === "closed" ? "Remote Desktop closed before signing in" : "The session didn't start",
              text: (
                <ul className="list-disc pl-4">
                  {s?.rebootNeeded && <li>Setup changed Windows: restart your PC first.</li>}
                  <li>Check the password: type it again and press Connect.</li>
                  <li>
                    If Windows said the account <b>isn't authorized for remote login</b>, run Set up again with this account. It
                    now grants that permission.
                  </li>
                  <li>If Remote Desktop showed another error, run Set up again to fix what's missing.</li>
                  {e.reason === "timeout" && <li>Look at the Remote Desktop window: it may be waiting on a question.</li>}
                </ul>
              ),
            });
            break;
          case "closed":
            setNotice({
              icon: warning,
              title: "Remote Desktop window closed",
              text: "The macro account is still signed in, but Roblox stops drawing until you open it again. Minimise the window instead of closing it.",
              action: { label: "Reopen", run: () => rdpConnect(shownAccount, "").catch((err) => setNotice({ icon: warning, title: "Couldn't connect", text: String(err) })) },
            });
            break;
          case "ended":
            setNotice({ icon: check, title: "Session ended", text: "The macro account is signed out." });
            break;
          case "endFailed":
            setNotice({
              icon: warning,
              title: "Couldn't end the session",
              text: e.declined ? "Signing another account out needs admin. Press Yes when Windows asks." : e.error,
            });
            break;
          case "removed":
            setNotice({
              icon: check,
              title: "TermWrap removed",
              text: "Windows is back to its own Remote Desktop. Restart to finish.",
              action: { label: "Restart now", run: () => restartPC() },
            });
            break;
          case "removeFailed":
            setNotice({ icon: warning, title: "Couldn't remove TermWrap", text: e.declined ? "It needs admin. Press Yes when Windows asks." : e.error });
            break;
        }
      }),
    [s?.rebootNeeded, shownAccount],
  );

  if (!s) return null;

  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      {s.remote && (
        <div className={`${surface} border-amber-400/30 bg-amber-400/10 p-3 text-sm text-amber-100`}>
          You're inside a Remote Desktop session. Open Latte on your main account to connect and manage sessions.
        </div>
      )}

      <div className={`${surface} flex flex-col gap-2.5 border-white/10 bg-white/[0.03] p-3`}>
        <div className="flex flex-row items-center gap-1.5">
          <LuMonitor className="text-white/70" /> <span>Connect</span>
          <Help text="Opens the macro account in Remote Desktop at 1920x1080 on this PC, so the macro runs there while you use your own account. The password is kept in Windows Credential Manager, not in latte.yml." />
        </div>
        <div className="grid grid-cols-2 gap-2">
          <label className="flex flex-col gap-1 text-sm text-white/60">
            Account
            <input
              className={inputClass + " text-base text-white"}
              value={shownAccount}
              spellCheck={false}
              placeholder="Windows account name or email"
              onChange={(e) => setAccount(e.target.value)}
            />
          </label>
          <label className="flex flex-col gap-1 text-sm text-white/60">
            Password
            <PasswordInput
              value={password}
              placeholder={s.saved ? "Saved in Windows" : "Account password"}
              onChange={setPassword}
              onKeyDown={(e) => e.key === "Enter" && connect()}
            />
          </label>
        </div>
        <div className="flex flex-row gap-2">
          <motion.button
            whileTap={{ scale: 0.97 }}
            disabled={pending || s.busy || s.remote || !shownAccount}
            onClick={connect}
            className={`${surface} flex h-9 flex-1 cursor-pointer flex-row items-center justify-center gap-2 border-sky-300/30 bg-sky-600 hover:bg-sky-500 disabled:cursor-default disabled:opacity-40`}
          >
            <LuPlug /> {pending ? "Connecting…" : s.session === "none" ? "Connect" : "Reconnect"}
          </motion.button>
          <motion.button
            whileTap={{ scale: 0.97 }}
            disabled={s.session === "none" || s.busy || s.remote}
            onClick={() => setConfirmEnd(true)}
            className={`${surface} flex h-9 flex-1 cursor-pointer flex-row items-center justify-center gap-2 border-red-400/30 bg-red-500/15 text-red-200 hover:bg-red-500/25 disabled:cursor-default disabled:opacity-40`}
          >
            <LuPower /> End session
          </motion.button>
        </div>
      </div>

      <RemoteMacro onError={(text) => setNotice({ icon: warning, title: "Couldn't reach the session", text })} />

      <div className={`${surface} flex flex-row items-center gap-3 border-white/10 bg-white/[0.03] p-3`}>
        <div className="flex flex-1 flex-col">
          <span className="flex flex-row items-center gap-1.5">
            <LuWrench className="text-white/70" /> Setup
          </span>
          <span className="text-sm text-white/60">
            {s.wrapper === "none"
              ? "Installs TermWrap, turns on Remote Desktop and makes an account for the macro."
              : s.hook
                ? "Ready. Run it again to fix anything that's missing."
                : "Run it once more so Latte starts in the session when the account signs in."}
          </span>
        </div>
        {s.wrapper === "termwrap" && (
          <button
            disabled={s.busy || s.remote}
            onClick={() => setConfirmRemove(true)}
            className="flex cursor-pointer flex-row items-center gap-1.5 px-1 text-sm text-white/50 hover:text-red-300 disabled:opacity-40"
          >
            <LuTrash2 /> Remove TermWrap
          </button>
        )}
        <motion.button
          whileTap={{ scale: 0.97 }}
          disabled={s.busy || s.remote}
          onClick={() => setSetup(true)}
          className={`${surface} h-9 cursor-pointer border-white/10 bg-white/[0.07] px-3 hover:bg-white/[0.12] disabled:cursor-default disabled:opacity-40`}
        >
          Set up
        </motion.button>
      </div>

      {s.rebootNeeded && (
        <div className={`${surface} flex flex-row items-center gap-3 border-amber-400/30 bg-amber-400/10 p-3`}>
          <span className="flex-1 text-sm text-amber-100">Setup changed Windows' Remote Desktop. Restart your PC before connecting.</span>
          <button onClick={() => restartPC()} className={`${surface} h-8 cursor-pointer border-amber-300/30 bg-amber-500/20 px-3 text-sm hover:bg-amber-500/30`}>
            Restart now
          </button>
        </div>
      )}

      <SetupWizard open={setup} status={s} onClose={() => { setSetup(false); refresh(); }} />

      <Dialog
        open={confirmEnd}
        icon={warning}
        title="End the session?"
        yes="End session"
        no="Cancel"
        onYes={() => {
          setConfirmEnd(false);
          rdpEnd().catch((e) => setNotice({ icon: warning, title: "Couldn't end the session", text: String(e) }));
        }}
        onNo={() => setConfirmEnd(false)}
      >
        This signs the macro account out and closes Roblox in it. Windows will ask for admin.
      </Dialog>

      <Dialog
        open={confirmRemove}
        icon={warning}
        title="Remove TermWrap?"
        yes="Remove"
        no="Cancel"
        onYes={() => {
          setConfirmRemove(false);
          rdpRemove().catch((e) => setNotice({ icon: warning, title: "Couldn't remove TermWrap", text: String(e) }));
        }}
        onNo={() => setConfirmRemove(false)}
      >
        Windows goes back to one Remote Desktop session at a time, so the macro account can't run next to yours. The macro
        account itself stays. Needs admin and a restart.
      </Dialog>

      <Dialog
        open={!!notice}
        icon={notice?.icon ?? warning}
        title={notice?.title ?? ""}
        yes={notice?.action?.label ?? "Ok"}
        no={notice?.action ? "Close" : undefined}
        onYes={() => {
          notice?.action?.run();
          setNotice(null);
        }}
        onNo={() => setNotice(null)}
      >
        {notice?.text}
      </Dialog>
    </div>
  );
}
