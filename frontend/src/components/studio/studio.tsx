import { useState } from "react";
import { motion } from "motion/react";
import logo from "../../assets/icons/latte.webp";
import LabelView from "./label-view";
import TrainView from "./train-view";

export default function Studio() {
  const [tab, setTab] = useState<"label" | "train">("label");
  return (
    <div className="flex h-full flex-col overflow-hidden bg-zinc-800 text-white">
      <div className="flex h-12 shrink-0 flex-row items-center gap-2 border-b border-white/10 px-3">
        <img src={logo} alt="" className="size-8" draggable={false} />
        <span className="mr-3 text-lg">Latte AI Studio</span>
        {(["label", "train"] as const).map((t) => (
          <button key={t} onClick={() => setTab(t)} className={`relative cursor-pointer px-3 py-1 capitalize ${tab === t ? "text-white" : "text-white/60 hover:text-white"}`}>
            {tab === t && <motion.span layoutId="studio-tab" className="absolute inset-0 rounded-md border border-white/10 bg-white/[0.07]" transition={{ type: "spring", stiffness: 500, damping: 38 }} />}
            <span className="relative">{t}</span>
          </button>
        ))}
      </div>
      <div className="min-h-0 flex-1">{tab === "label" ? <LabelView /> : <TrainView />}</div>
    </div>
  );
}
