import { useEffect, useRef, useState } from "react";
import { LuCpu, LuDownload, LuPackage, LuPlay, LuRefreshCw, LuSquare, LuStepForward } from "react-icons/lu";
import { onStudio, studio, type Setup, type Summary } from "../../lib/studio";
import { surface } from "../core/button";
import Stepper from "../core/stepper";
import Switch from "../core/switch";

const card = `${surface} flex flex-col gap-2 border-white/10 bg-white/[0.03] p-3`;
const name = (id: string) => id.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());

export default function TrainView() {
  const [summary, setSummary] = useState<Summary | null>(null);
  const [setup, setSetup] = useState<Setup | null>(null);
  const [log, setLog] = useState<string[]>([]);
  const [busy, setBusy] = useState<string | null>(null);
  const [note, setNote] = useState<{ ok: boolean; text: string } | null>(null);
  const [epochs, setEpochs] = useState(100);
  const [size, setSize] = useState(960);
  const [scratch, setScratch] = useState(false);
  const logRef = useRef<HTMLPreElement>(null);

  useEffect(() => {
    studio.summary().then(setSummary);
    studio.check();
    return onStudio((e) => {
      if (e.event === "log") setLog((l) => [...l, e.line].slice(-400));
      if (e.event === "setup") setSetup(e.setup);
      if (e.event === "finished") {
        setBusy(null);
        setNote({ ok: e.ok, text: e.ok ? (e.message ?? (e.job === "train" ? "Training finished." : e.job === "install" ? "Installed." : "Done.")) : e.error });
        studio.check();
        studio.summary().then(setSummary);
      }
    });
  }, []);

  useEffect(() => {
    logRef.current?.scrollTo({ top: logRef.current.scrollHeight });
  }, [log]);

  const run = (job: string, f: () => Promise<void>) => {
    setBusy(job);
    setNote(null);
    f().catch((err) => {
      setBusy(null);
      setNote({ ok: false, text: String(err) });
    });
  };

  const classCounts = Object.entries(summary?.classes ?? {}).sort((a, b) => b[1] - a[1]);
  const ready = !!setup?.ultralytics;

  return (
    <div className="grid h-full min-h-0 grid-cols-[360px_1fr] gap-2 p-2">
      <div className="flex min-h-0 flex-col gap-2 overflow-y-auto">
        <div className={card}>
          <span className="text-sm text-white/70">Dataset</span>
          <div className="grid grid-cols-3 gap-2">
            <Stat label="Screenshots" value={summary?.images ?? 0} />
            <Stat label="Done" value={summary?.done ?? 0} />
            <Stat label="Boxes" value={summary?.boxes ?? 0} />
          </div>
          <div className="flex max-h-40 flex-col gap-0.5 overflow-y-auto text-xs">
            {classCounts.length === 0 && <span className="text-white/40">No boxes yet. Label some screenshots first.</span>}
            {classCounts.map(([c, n]) => (
              <div key={c} className="flex flex-row justify-between">
                <span className="text-white/70">{name(c)}</span>
                <span className="text-white/50">{n}</span>
              </div>
            ))}
          </div>
          <Action icon={<LuDownload />} disabled={!!busy} onClick={() => run("export", studio.exportData)}>
            Export dataset
          </Action>
        </div>

        <div className={card}>
          <div className="flex flex-row items-center justify-between">
            <span className="text-sm text-white/70">Trainer</span>
            <button onClick={() => studio.check()} className="cursor-pointer text-white/50 hover:text-white" title="Check again">
              <LuRefreshCw />
            </button>
          </div>
          <Line label="Python" value={setup?.python || (setup?.error ? "Not found" : "Checking...")} />
          <Line label="Ultralytics" value={setup ? setup.ultralytics || "Not installed" : "Checking..."} />
          <Line label="Graphics card" value={setup?.ultralytics ? (setup.gpu ? `${setup.card || "Yes"} (fast)` : `Not used (slow)${setup.card ? `: ${setup.card} found` : ""}`) : "—"} />
          <Line label="Latest model" value={setup?.model || "None yet"} />
          {setup?.error && <span className="text-xs text-red-400">{setup.error}</span>}
          {setup && !setup.ultralytics && !setup.error && (
            <Action icon={<LuPackage />} disabled={!!busy} onClick={() => run("install", studio.install)}>
              Install Ultralytics
            </Action>
          )}
          {setup?.ultralytics && !setup.gpu && setup.card && (
            <>
              <Action icon={<LuCpu />} disabled={!!busy} onClick={() => run("gpu", studio.installGPU)}>
                Use graphics card
              </Action>
              <span className="text-xs text-white/40">Installs the NVIDIA build of PyTorch (a few GB). Stop training first; you can resume after.</span>
            </>
          )}
        </div>

        <div className={`${card} ${ready ? "" : "pointer-events-none opacity-40"}`}>
          <span className="text-sm text-white/70">Train</span>
          <div className="flex flex-row items-center justify-between text-sm">
            Epochs
            <div className="w-28">
              <Stepper editable value={epochs} min={1} max={2000} onChange={setEpochs} />
            </div>
          </div>
          <div className="flex flex-row items-center justify-between text-sm">
            Image size (px)
            <div className="w-28">
              <Stepper editable value={size} min={320} max={1920} onChange={setSize} />
            </div>
          </div>
          <div className="flex flex-row items-center justify-between gap-2 text-sm">
            <span>
              From scratch
              <span className="block text-xs text-white/40">Off starts from Ultralytics' general-purpose detector, which learns much faster from a few hundred screenshots.</span>
            </span>
            <Switch on={scratch} onChange={setScratch} />
          </div>
          {setup && setup.done > 0 && setup.done < setup.epochs && busy !== "train" && (
            <Action icon={<LuStepForward />} disabled={!!busy} onClick={() => run("train", studio.resume)}>
              Resume (epoch {setup.done} of {setup.epochs})
            </Action>
          )}
          {busy === "train" || busy === "install" || busy === "gpu" ? (
            <Action icon={<LuSquare />} onClick={() => studio.stop()}>
              Stop
            </Action>
          ) : (
            <Action primary icon={<LuPlay />} disabled={!!busy} onClick={() => run("train", () => studio.train({ epochs, size, scratch }))}>
              Train
            </Action>
          )}
        </div>
        {note && <span className={`px-1 text-sm ${note.ok ? "text-green-300" : "text-red-400"}`}>{note.text}</span>}
      </div>

      <div className={`${card} min-h-0`}>
        <span className="text-sm text-white/70">Log</span>
        <pre ref={logRef} className="min-h-0 flex-1 overflow-auto whitespace-pre-wrap text-xs leading-5 text-white/75">
          {log.length ? log.join("\n") : <span className="text-white/40">Install and training output shows up here.</span>}
        </pre>
      </div>
    </div>
  );
}

function Stat({ label, value }: { label: string; value: number }) {
  return (
    <div className="flex flex-col rounded-md bg-white/[0.05] px-2 py-1.5">
      <span className="text-[11px] text-white/50">{label}</span>
      <span className="text-lg">{value}</span>
    </div>
  );
}

function Line({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-row justify-between text-sm">
      <span className="text-white/60">{label}</span>
      <span className="truncate pl-2">{value}</span>
    </div>
  );
}

function Action({ children, icon, onClick, disabled = false, primary = false }: { children: React.ReactNode; icon: React.ReactNode; onClick: () => void; disabled?: boolean; primary?: boolean }) {
  return (
    <button
      disabled={disabled}
      onClick={onClick}
      className={`${surface} flex h-9 cursor-pointer flex-row items-center justify-center gap-2 text-sm transition-colors disabled:cursor-default disabled:opacity-40 ${
        primary ? "border-sky-300/30 bg-sky-600 hover:bg-sky-500" : "border-white/10 bg-white/[0.07] hover:bg-white/[0.12]"
      }`}
    >
      {icon} {children}
    </button>
  );
}
