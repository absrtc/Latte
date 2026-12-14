import { useEffect, useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { FaDiscord } from "react-icons/fa";
import { LuSend } from "react-icons/lu";
import { onLatte, testWebhook, type Options } from "../../lib/latte";
import { useSaveOptions, useSettings } from "../../lib/latte/settings";
import { surface } from "../core/button";
import Help from "../core/help";
import PasswordInput from "../core/password-input";
import Switch from "../core/switch";

const box = `${surface} flex flex-col gap-3 border-white/10 bg-white/[0.03] p-3`;

const isWebhook = (link: string) => /^https:\/\/(ptb\.|canary\.)?discord(app)?\.com\/api\/webhooks\/\S+$/.test(link.trim());

const toggles: [keyof Options, string, string][] = [
  ["reportStartStop", "Start and stop", "A message when the macro starts, and when it stops with the reason (you stopped it, Roblox lost focus, or it gave up after errors)."],
  ["reportProblems", "Problems", "Straight away when something goes wrong, with a screenshot: a disconnect and rejoin, a failed trip, the sprinkler not placed, the hive not found."],
  ["reportHourly", "Hourly summary", "Every hour: honey made and honey per hour, trips, time in each field, with a screenshot."],
];

export default function Reports() {
  const settings = useSettings();
  const save = useSaveOptions();
  const [link, setLink] = useState<string | null>(null);
  const [test, setTest] = useState<{ state: "idle" | "sending" | "ok" | "failed"; error?: string }>({ state: "idle" });

  useEffect(
    () =>
      onLatte((e) => {
        if (e.kind === "webhook") setTest(e.ok ? { state: "ok" } : { state: "failed", error: e.error });
      }),
    [],
  );

  if (!settings.data) return null;
  const o = settings.data.options;
  const set = (patch: Partial<Options>) => save.mutate({ ...o, ...patch });
  const value = link ?? o.discordWebhook;
  const valid = value.trim() === "" || isWebhook(value);

  return (
    <div className="flex h-full flex-col gap-2 overflow-y-auto p-2">
      <div className={box}>
        <div className="flex flex-row items-center gap-2">
          <FaDiscord className="text-xl text-[#5865f2]" />
          <span className="flex-1">Discord webhook</span>
          <Help text="In your Discord server: Server Settings, Integrations, Webhooks, New Webhook, then Copy Webhook URL and paste it here. Keep it private: anyone with the link can post in that channel." />
        </div>
        <div className="flex flex-row gap-2">
          <div className="flex min-w-0 flex-1 flex-col">
            <PasswordInput
              value={value}
              placeholder="https://discord.com/api/webhooks/..."
              onChange={(v) => {
                setLink(v);
                setTest({ state: "idle" });
                if (v.trim() === "" || isWebhook(v)) set({ discordWebhook: v.trim() });
              }}
            />
          </div>
          <motion.button
            whileTap={{ scale: 0.97 }}
            disabled={!value.trim() || !valid || test.state === "sending"}
            onClick={() => {
              setTest({ state: "sending" });
              testWebhook(value.trim()).catch((err) => setTest({ state: "failed", error: String(err) }));
            }}
            className={`${surface} flex h-8 shrink-0 cursor-pointer flex-row items-center gap-1.5 whitespace-nowrap border-sky-300/30 bg-sky-600 px-3 text-sm transition-colors hover:bg-sky-500 disabled:cursor-default disabled:opacity-40`}
          >
            <LuSend /> {test.state === "sending" ? "Sending..." : "Send test"}
          </motion.button>
        </div>
        <AnimatePresence initial={false}>
          {(!valid || test.state === "ok" || test.state === "failed") && (
            <motion.p
              key={!valid ? "bad" : test.state}
              initial={{ opacity: 0, height: 0 }}
              animate={{ opacity: 1, height: "auto" }}
              exit={{ opacity: 0, height: 0 }}
              className={`overflow-hidden text-sm ${!valid || test.state === "failed" ? "text-red-400" : "text-green-300"}`}
            >
              {!valid
                ? "That isn't a Discord webhook link. It should start with https://discord.com/api/webhooks/"
                : test.state === "ok"
                  ? "Sent! Check the channel."
                  : `Couldn't send: ${test.error}`}
            </motion.p>
          )}
        </AnimatePresence>
      </div>

      <div className={`${box} ${o.discordWebhook ? "" : "pointer-events-none opacity-40"}`}>
        {toggles.map(([key, label, help]) => (
          <div key={key} className="flex flex-row items-center gap-1.5">
            <span className="flex-1">{label}</span>
            <Help text={help} />
            <Switch on={!!o[key]} onChange={(v) => set({ [key]: v })} />
          </div>
        ))}
      </div>
      <p className="px-1 text-sm text-white/50">
        Reports come from whichever Latte runs the macro, including the one in Remote Desktop. Session stats are also in the Stats tab.
      </p>
      {save.error && <p className="px-1 text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
    </div>
  );
}
